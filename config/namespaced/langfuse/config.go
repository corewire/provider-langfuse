package langfuse

import ujconfig "github.com/crossplane/upjet/v2/pkg/config"

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *ujconfig.Provider) {
	p.AddResourceConfigurator("langfuse_organization_api_key", func(r *ujconfig.Resource) {
		r.Kind = "OrganizationAPIKey"
		r.References["organization_id"] = ujconfig.Reference{
			Type: "github.com/corewire/provider-langfuse/apis/namespaced/langfuse/v1alpha1.Organization",
		}
	})

	p.AddResourceConfigurator("langfuse_organization_membership", func(r *ujconfig.Resource) {
		r.Kind = "OrganizationMembership"
	})

	p.AddResourceConfigurator("langfuse_project", func(r *ujconfig.Resource) {
		r.References["organization_id"] = ujconfig.Reference{
			Type: "github.com/corewire/provider-langfuse/apis/namespaced/langfuse/v1alpha1.Organization",
		}
	})

	p.AddResourceConfigurator("langfuse_project_api_key", func(r *ujconfig.Resource) {
		r.References["project_id"] = ujconfig.Reference{
			Type: "github.com/corewire/provider-langfuse/apis/namespaced/langfuse/v1alpha1.Project",
		}
	})
}
