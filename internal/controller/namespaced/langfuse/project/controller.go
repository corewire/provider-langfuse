// Package project reconciles Langfuse projects through the web app's session API.
package project

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/crossplane/crossplane-runtime/v2/pkg/event"
	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/ratelimiter"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpresource "github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	tjcontroller "github.com/crossplane/upjet/v2/pkg/controller"
	"github.com/pkg/errors"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/corewire/provider-langfuse/apis/namespaced/langfuse/v1alpha1"
	"github.com/corewire/provider-langfuse/internal/clients"
	"github.com/corewire/provider-langfuse/internal/clients/langfuseui"
)

const credentialsKey = "credentials"

// api is the part of langfuseui.Client the controller uses.
type api interface {
	FindProject(ctx context.Context, orgID, name string) (*langfuseui.Project, error)
	CreateProject(ctx context.Context, orgID, name string) (*langfuseui.Project, error)
	CreateAPIKey(ctx context.Context, projectID string) (*langfuseui.APIKey, error)
}

type connector struct {
	kube client.Client
	// newAPI logs in and returns a client; replaced in tests.
	newAPI func(ctx context.Context, host, email, password string) (api, error)
}

func login(ctx context.Context, host, email, password string) (api, error) {
	c, err := langfuseui.New(host, email, password)
	if err != nil {
		return nil, err
	}
	if err := c.Login(ctx); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *connector) Connect(ctx context.Context, mg *v1alpha1.Project) (managed.TypedExternalClient[*v1alpha1.Project], error) {
	creds, err := clients.Credentials(ctx, c.kube, mg)
	if err != nil {
		return nil, err
	}
	host, email, password := creds["host"], creds["user_email"], creds["user_password"]
	if host == "" || email == "" || password == "" {
		return nil, errors.New("provider config credentials need host, user_email and user_password")
	}
	a, err := c.newAPI(ctx, host, email, password)
	if err != nil {
		return nil, err
	}
	return &external{kube: c.kube, api: a, host: host}, nil
}

type external struct {
	kube client.Client
	api  api
	host string
}

func (e *external) Observe(ctx context.Context, mg *v1alpha1.Project) (managed.ExternalObservation, error) {
	p, err := e.api.FindProject(ctx, mg.Spec.ForProvider.OrgID, mg.Spec.ForProvider.Name)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	if p == nil {
		return managed.ExternalObservation{ResourceExists: false}, nil
	}
	mg.Status.AtProvider.ID = p.ID

	obs := managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}
	if ref := mg.GetWriteConnectionSecretToReference(); ref != nil {
		missing, err := e.secretMissing(ctx, mg.GetNamespace(), ref.Name)
		if err != nil {
			return managed.ExternalObservation{}, err
		}
		if missing {
			details, err := e.newKeyPair(ctx, p.ID)
			if err != nil {
				return managed.ExternalObservation{}, err
			}
			obs.ConnectionDetails = details
		}
	}
	return obs, nil
}

func (e *external) secretMissing(ctx context.Context, ns, name string) (bool, error) {
	s := &corev1.Secret{}
	err := e.kube.Get(ctx, types.NamespacedName{Namespace: ns, Name: name}, s)
	if apierrors.IsNotFound(err) {
		return true, nil
	}
	if err != nil {
		return false, errors.Wrap(err, "cannot get connection secret")
	}
	return len(s.Data[credentialsKey]) == 0, nil
}

func (e *external) newKeyPair(ctx context.Context, projectID string) (managed.ConnectionDetails, error) {
	k, err := e.api.CreateAPIKey(ctx, projectID)
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(map[string]string{
		"host":               e.host,
		"project_public_key": k.PublicKey,
		"project_secret_key": k.SecretKey,
	})
	if err != nil {
		return nil, err
	}
	return managed.ConnectionDetails{credentialsKey: data}, nil
}

func (e *external) Create(ctx context.Context, mg *v1alpha1.Project) (managed.ExternalCreation, error) {
	p, err := e.api.CreateProject(ctx, mg.Spec.ForProvider.OrgID, mg.Spec.ForProvider.Name)
	if err != nil {
		return managed.ExternalCreation{}, err
	}
	meta.SetExternalName(mg, p.ID)
	mg.Status.AtProvider.ID = p.ID
	details, err := e.newKeyPair(ctx, p.ID)
	if err != nil {
		return managed.ExternalCreation{}, fmt.Errorf("project %s created, key pair failed (the next observe retries it): %w", p.ID, err)
	}
	return managed.ExternalCreation{ConnectionDetails: details}, nil
}

// Update has nothing to change: name and orgId are immutable.
func (e *external) Update(context.Context, *v1alpha1.Project) (managed.ExternalUpdate, error) {
	return managed.ExternalUpdate{}, nil
}

// Delete never calls Langfuse: the project, its keys and its traces outlive the resource.
func (e *external) Delete(context.Context, *v1alpha1.Project) (managed.ExternalDelete, error) {
	return managed.ExternalDelete{}, nil
}

func (e *external) Disconnect(context.Context) error { return nil }

// Setup adds a controller that reconciles Project managed resources.
func Setup(mgr ctrl.Manager, o tjcontroller.Options) error {
	name := managed.ControllerName(v1alpha1.Project_GroupVersionKind.String())
	r := managed.NewReconciler(mgr, xpresource.ManagedKind(v1alpha1.Project_GroupVersionKind),
		managed.WithTypedExternalConnector[*v1alpha1.Project](&connector{kube: mgr.GetClient(), newAPI: login}),
		managed.WithLogger(o.Logger.WithValues("controller", name)),
		managed.WithRecorder(event.NewAPIRecorder(mgr.GetEventRecorderFor(name))), //nolint:staticcheck // suppress until crossplane-runtime offers the new recorder api
		managed.WithTimeout(3*time.Minute),
		managed.WithPollInterval(o.PollInterval),
		managed.WithManagementPolicies(),
	)
	return ctrl.NewControllerManagedBy(mgr).
		Named(name).
		For(&v1alpha1.Project{}).
		WithOptions(o.ForControllerRuntime()).
		Complete(ratelimiter.NewReconciler(name, r, o.GlobalRateLimiter))
}

// SetupGated adds the controller once its CRD is active.
func SetupGated(mgr ctrl.Manager, o tjcontroller.Options) error {
	o.Options.Gate.Register(func() {
		if err := Setup(mgr, o); err != nil {
			mgr.GetLogger().Error(err, "unable to setup reconciler", "gvk", v1alpha1.Project_GroupVersionKind.String())
		}
	}, v1alpha1.Project_GroupVersionKind)
	return nil
}
