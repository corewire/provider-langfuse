// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	apikey "github.com/corewire/provider-langfuse/internal/controller/namespaced/langfuse/apikey"
	connection "github.com/corewire/provider-langfuse/internal/controller/namespaced/langfuse/connection"
	membership "github.com/corewire/provider-langfuse/internal/controller/namespaced/langfuse/membership"
	organization "github.com/corewire/provider-langfuse/internal/controller/namespaced/langfuse/organization"
	organizationapikey "github.com/corewire/provider-langfuse/internal/controller/namespaced/langfuse/organizationapikey"
	organizationmembership "github.com/corewire/provider-langfuse/internal/controller/namespaced/langfuse/organizationmembership"
	project "github.com/corewire/provider-langfuse/internal/controller/namespaced/langfuse/project"
	providerconfig "github.com/corewire/provider-langfuse/internal/controller/namespaced/providerconfig"
)

// Setup creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		apikey.Setup,
		connection.Setup,
		membership.Setup,
		organization.Setup,
		organizationapikey.Setup,
		organizationmembership.Setup,
		project.Setup,
		providerconfig.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		apikey.SetupGated,
		connection.SetupGated,
		membership.SetupGated,
		organization.SetupGated,
		organizationapikey.SetupGated,
		organizationmembership.SetupGated,
		project.SetupGated,
		providerconfig.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		apikey.SetupWebhookWithManager,
		connection.SetupWebhookWithManager,
		membership.SetupWebhookWithManager,
		organization.SetupWebhookWithManager,
		organizationapikey.SetupWebhookWithManager,
		organizationmembership.SetupWebhookWithManager,
		project.SetupWebhookWithManager,
		providerconfig.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
