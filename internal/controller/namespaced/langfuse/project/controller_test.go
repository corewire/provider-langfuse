package project

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/corewire/provider-langfuse/apis/namespaced/langfuse/v1alpha1"
	"github.com/corewire/provider-langfuse/internal/clients/langfuseui"
)

type fakeAPI struct {
	projects     map[string]string // name -> id
	projectsMade int
	keysMade     int
	findErr      error
}

func (f *fakeAPI) FindProject(_ context.Context, _, name string) (*langfuseui.Project, error) {
	if f.findErr != nil {
		return nil, f.findErr
	}
	if id, ok := f.projects[name]; ok {
		return &langfuseui.Project{ID: id, Name: name}, nil
	}
	return nil, nil
}

func (f *fakeAPI) CreateProject(_ context.Context, _, name string) (*langfuseui.Project, error) {
	f.projectsMade++
	f.projects[name] = "pid"
	return &langfuseui.Project{ID: "pid", Name: name}, nil
}

func (f *fakeAPI) CreateAPIKey(context.Context, string) (*langfuseui.APIKey, error) {
	f.keysMade++
	return &langfuseui.APIKey{PublicKey: "pk", SecretKey: "sk"}, nil
}

func newProject() *v1alpha1.Project {
	p := &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Name: "p", Namespace: "ns"}}
	p.Spec.ForProvider = v1alpha1.ProjectParameters{Name: "app-comp", OrgID: "o"}
	p.SetWriteConnectionSecretToReference(&xpv2.LocalSecretReference{Name: "langfuse-app-comp"})
	return p
}

func ext(t *testing.T, a *fakeAPI, objs ...runtime.Object) *external {
	s := runtime.NewScheme()
	_ = corev1.AddToScheme(s)
	kube := fake.NewClientBuilder().WithScheme(s).WithRuntimeObjects(objs...).Build()
	return &external{kube: kube, api: a, host: "https://lf"}
}

func TestObserveMissingProject(t *testing.T) {
	e := ext(t, &fakeAPI{projects: map[string]string{}})
	obs, err := e.Observe(context.Background(), newProject())
	if err != nil || obs.ResourceExists {
		t.Fatalf("want not found, got %+v %v", obs, err)
	}
}

func TestObserveExistingWithSecretMakesNoKey(t *testing.T) {
	a := &fakeAPI{projects: map[string]string{"app-comp": "pid"}}
	sec := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "langfuse-app-comp", Namespace: "ns"}, Data: map[string][]byte{credentialsKey: []byte("{}"), otlpHeadersKey: []byte("x")}}
	e := ext(t, a, sec)
	obs, err := e.Observe(context.Background(), newProject())
	if err != nil || !obs.ResourceExists || !obs.ResourceUpToDate || len(obs.ConnectionDetails) != 0 || a.keysMade != 0 {
		t.Fatalf("got %+v keys=%d err=%v", obs, a.keysMade, err)
	}
}

func TestObserveBackfillsOTLPHeaderWithoutNewKey(t *testing.T) {
	a := &fakeAPI{projects: map[string]string{"app-comp": "pid"}}
	creds := []byte(`{"host":"https://lf","project_public_key":"pk","project_secret_key":"sk"}`)
	sec := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "langfuse-app-comp", Namespace: "ns"}, Data: map[string][]byte{credentialsKey: creds}}
	e := ext(t, a, sec)
	obs, err := e.Observe(context.Background(), newProject())
	if err != nil || a.keysMade != 0 {
		t.Fatalf("keys=%d err=%v", a.keysMade, err)
	}
	if got, want := string(obs.ConnectionDetails[otlpHeadersKey]), "Authorization=Basic%20cGs6c2s="; got != want {
		t.Fatalf("header %q, want %q", got, want)
	}
}

func TestObserveLostSecretRepublishes(t *testing.T) {
	a := &fakeAPI{projects: map[string]string{"app-comp": "pid"}}
	e := ext(t, a)
	mg := newProject()
	obs, err := e.Observe(context.Background(), mg)
	if err != nil || a.keysMade != 1 || a.projectsMade != 0 {
		t.Fatalf("keys=%d projects=%d err=%v", a.keysMade, a.projectsMade, err)
	}
	var got map[string]string
	if err := json.Unmarshal(obs.ConnectionDetails[credentialsKey], &got); err != nil {
		t.Fatal(err)
	}
	if got["host"] != "https://lf" || got["project_public_key"] != "pk" || got["project_secret_key"] != "sk" {
		t.Fatalf("details %v", got)
	}
	if mg.Status.AtProvider.ID != "pid" {
		t.Fatal("id not observed")
	}
	if got, want := string(obs.ConnectionDetails[otlpHeadersKey]), "Authorization=Basic%20cGs6c2s="; got != want {
		t.Fatalf("header %q, want %q", got, want)
	}
}

func TestCreateSetsExternalNameAndPublishes(t *testing.T) {
	a := &fakeAPI{projects: map[string]string{}}
	e := ext(t, a)
	mg := newProject()
	c, err := e.Create(context.Background(), mg)
	if err != nil || a.projectsMade != 1 || a.keysMade != 1 || len(c.ConnectionDetails[credentialsKey]) == 0 {
		t.Fatalf("%+v %v", c, err)
	}
	if meta.GetExternalName(mg) != "pid" {
		t.Fatal("external name not set")
	}
}

func TestDeleteAndUpdateAreNoops(t *testing.T) {
	a := &fakeAPI{projects: map[string]string{"app-comp": "pid"}}
	e := ext(t, a)
	if _, err := e.Delete(context.Background(), newProject()); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Update(context.Background(), newProject()); err != nil {
		t.Fatal(err)
	}
	if a.projectsMade+a.keysMade != 0 {
		t.Fatal("must not call Langfuse")
	}
}
