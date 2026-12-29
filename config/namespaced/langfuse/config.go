package langfuse

import ujconfig "github.com/crossplane/upjet/v2/pkg/config"

var kinds = map[string]string{
	"langfuse_dataset":         "Dataset",
	"langfuse_dataset_item":    "DatasetItem",
	"langfuse_evaluation_rule": "EvaluationRule",
	"langfuse_evaluator":       "Evaluator",
	"langfuse_llm_connection":  "LLMConnection",
	"langfuse_prompt":          "Prompt",
	"langfuse_score_config":    "ScoreConfig",
}

// Configure sets explicit kinds; upjet's prefix stripping yields names like Item and Rule.
func Configure(p *ujconfig.Provider) {
	for name, kind := range kinds {
		p.AddResourceConfigurator(name, func(r *ujconfig.Resource) {
			r.Kind = kind
			// Project keys come from the ProviderConfig, never from the resource.
			delete(r.TerraformResource.Schema, "project_public_key")
			delete(r.TerraformResource.Schema, "project_secret_key")
		})
	}
}
