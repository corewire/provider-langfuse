package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"

	"github.com/Breee/terraform-provider-langfuse/langfuse/publicapi"
)

func evaluatorServer(t *testing.T, pages ...string) publicapi.ClientInterface {
	t.Helper()
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(pages[calls]))
		calls++
	}))
	t.Cleanup(srv.Close)
	client, err := publicapi.NewClientWithResponses(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	return client.ClientInterface
}

func TestResolveEvaluatorNames(t *testing.T) {
	ctx := context.Background()
	page1 := `{"data":[{"id":"e1","name":"a/b/polite"}],"meta":{"cursor":"next"}}`
	page2 := `{"data":[{"id":"e2","name":"a/b/helpful"},{"id":"e3","name":"dup"},{"id":"e4","name":"dup"}],"meta":{}}`

	t.Run("resolves names across pages", func(t *testing.T) {
		in := jsontypes.NewNormalizedValue(`[{"evaluatorName":"a/b/helpful","variableMapping":[]},{"evaluatorName":"a/b/polite"}]`)
		out, err := resolveEvaluatorNames(ctx, evaluatorServer(t, page1, page2), in)
		if err != nil {
			t.Fatal(err)
		}
		var got []map[string]any
		if err := json.Unmarshal([]byte(out.ValueString()), &got); err != nil {
			t.Fatal(err)
		}
		if got[0]["evaluatorId"] != "e2" || got[1]["evaluatorId"] != "e1" {
			t.Fatalf("unexpected ids: %v", got)
		}
		if _, ok := got[0]["evaluatorName"]; ok {
			t.Fatalf("evaluatorName kept: %v", got[0])
		}
	})

	t.Run("leaves id-only assignments alone without calling the API", func(t *testing.T) {
		in := jsontypes.NewNormalizedValue(`[{"evaluatorId":"x"}]`)
		out, err := resolveEvaluatorNames(ctx, evaluatorServer(t), in)
		if err != nil || !out.Equal(in) {
			t.Fatalf("got %v, %v", out, err)
		}
	})

	t.Run("unknown name fails", func(t *testing.T) {
		in := jsontypes.NewNormalizedValue(`[{"evaluatorName":"missing"}]`)
		_, err := resolveEvaluatorNames(ctx, evaluatorServer(t, page1, page2), in)
		if err == nil || !strings.Contains(err.Error(), `no evaluator named "missing"`) {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("ambiguous name fails", func(t *testing.T) {
		in := jsontypes.NewNormalizedValue(`[{"evaluatorName":"dup"}]`)
		_, err := resolveEvaluatorNames(ctx, evaluatorServer(t, page1, page2), in)
		if err == nil || !strings.Contains(err.Error(), `2 evaluators are named "dup"`) {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("both id and name fails", func(t *testing.T) {
		in := jsontypes.NewNormalizedValue(`[{"evaluatorId":"x","evaluatorName":"y"}]`)
		if _, err := resolveEvaluatorNames(ctx, evaluatorServer(t), in); err == nil {
			t.Fatal("expected an error")
		}
	})
}
