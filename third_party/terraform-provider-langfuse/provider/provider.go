package provider

import (
	"context"
	"os"

	"github.com/Breee/terraform-provider-langfuse/langfuse"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ provider.Provider = &langfuseProvider{}

type langfuseProvider struct {
	version string
}

type langfuseProviderModel struct {
	Host        types.String `tfsdk:"host"`
	AdminAPIKey types.String `tfsdk:"admin_api_key"`

	ProjectPublicKey types.String `tfsdk:"project_public_key"`
	ProjectSecretKey types.String `tfsdk:"project_secret_key"`
}

func (p *langfuseProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "langfuse"
	resp.Version = p.version
}

func (p *langfuseProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manage Langfuse organizations, projects, API keys, memberships, and LLM connections with Terraform or OpenTofu. " +
			"Organization management requires an Enterprise-enabled Langfuse instance and an admin API key. " +
			"Project, membership, blob storage integration, and organization LLM connection resources use organization-scoped keys; LLM connections, annotation queues, datasets, dataset items, evaluation rules, evaluators, models, prompts, score configs, and skills use project-scoped keys.",
		Attributes: map[string]schema.Attribute{
			"host": schema.StringAttribute{
				Optional:    true,
				Description: "Base URI of the Langfuse instance (defaults to https://app.langfuse.com).",
			},
			"admin_api_key": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Admin API key. Only needed when managing organizations. Can also come from LANGFUSE_ADMIN_KEY.",
			},
			"project_public_key": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Project public key used by project-scoped resources that set no key of their own.",
			},
			"project_secret_key": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Project secret key used by project-scoped resources that set no key of their own.",
			},
		},
	}
}

func (p *langfuseProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config langfuseProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if config.Host.IsUnknown() || config.AdminAPIKey.IsUnknown() || config.ProjectPublicKey.IsUnknown() || config.ProjectSecretKey.IsUnknown() {
		return
	}

	host := "https://app.langfuse.com"
	if !config.Host.IsNull() && config.Host.ValueString() != "" {
		host = config.Host.ValueString()
	}

	apiKey := os.Getenv("LANGFUSE_ADMIN_KEY")
	if !config.AdminAPIKey.IsNull() && config.AdminAPIKey.ValueString() != "" {
		apiKey = config.AdminAPIKey.ValueString()
	}

	clientFactory := langfuse.NewClientFactoryWithProjectKeys(host, apiKey, config.ProjectPublicKey.ValueString(), config.ProjectSecretKey.ValueString())
	resp.DataSourceData = clientFactory
	resp.ResourceData = clientFactory
}

func (p *langfuseProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewDatasetDataSource,
		NewOrganizationsDataSource,
		NewProjectDataSource,
		NewProjectsDataSource,
		NewPromptDataSource,
		NewScoreConfigDataSource,
		NewUserDataSource,
	}
}

func (p *langfuseProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewOrganizationResource,
		NewOrganizationApiKeyResource,
		NewOrganizationMembershipResource,
		NewProjectResource,
		NewProjectApiKeyResource,
		NewProjectMembershipResource,
		NewLlmConnectionResource,
		NewAnnotationQueueResource,
		NewAnnotationQueueAssignmentResource,
		NewBlobStorageIntegrationResource,
		NewDatasetResource,
		NewDatasetItemResource,
		NewEvaluationRuleResource,
		NewEvaluatorResource,
		NewModelResource,
		NewOrganizationLlmConnectionResource,
		NewPromptResource,
		NewScoreConfigResource,
		NewSkillResource,
	}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &langfuseProvider{version: version}
	}
}
