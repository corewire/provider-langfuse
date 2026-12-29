// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	dataset "github.com/corewire/provider-langfuse/internal/controller/namespaced/langfuse/dataset"
	datasetitem "github.com/corewire/provider-langfuse/internal/controller/namespaced/langfuse/datasetitem"
	evaluationrule "github.com/corewire/provider-langfuse/internal/controller/namespaced/langfuse/evaluationrule"
	evaluator "github.com/corewire/provider-langfuse/internal/controller/namespaced/langfuse/evaluator"
	llmconnection "github.com/corewire/provider-langfuse/internal/controller/namespaced/langfuse/llmconnection"
	prompt "github.com/corewire/provider-langfuse/internal/controller/namespaced/langfuse/prompt"
	scoreconfig "github.com/corewire/provider-langfuse/internal/controller/namespaced/langfuse/scoreconfig"
	providerconfig "github.com/corewire/provider-langfuse/internal/controller/namespaced/providerconfig"
)

// Setup creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		dataset.Setup,
		datasetitem.Setup,
		evaluationrule.Setup,
		evaluator.Setup,
		llmconnection.Setup,
		prompt.Setup,
		scoreconfig.Setup,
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
		dataset.SetupGated,
		datasetitem.SetupGated,
		evaluationrule.SetupGated,
		evaluator.SetupGated,
		llmconnection.SetupGated,
		prompt.SetupGated,
		scoreconfig.SetupGated,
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
		dataset.SetupWebhookWithManager,
		datasetitem.SetupWebhookWithManager,
		evaluationrule.SetupWebhookWithManager,
		evaluator.SetupWebhookWithManager,
		llmconnection.SetupWebhookWithManager,
		prompt.SetupWebhookWithManager,
		scoreconfig.SetupWebhookWithManager,
		providerconfig.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
