package project

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReactivateEvaluators(t *testing.T) {
	var patched string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, p, ok := r.BasicAuth(); !ok || u != "pk" || p != "sk" {
			w.WriteHeader(401)
			return
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/public/v2/evaluators":
			_, _ = w.Write([]byte(`{"data":[
{"id":"a","type":"llm_as_judge","prompt":[],"pausedReason":"LLM_CONNECTION_MISSING","name":"x"},
{"id":"b","type":"llm_as_judge","pausedReason":null}]}`))
		case r.URL.Path == "/api/public/llm-connections":
			_, _ = w.Write([]byte(`{"data":[{"id":"c"}]}`))
		case r.Method == http.MethodPatch:
			b, _ := io.ReadAll(r.Body)
			patched = r.URL.Path + " " + strings.TrimSpace(string(b))
		}
	}))
	defer srv.Close()

	if err := reactivateEvaluators(context.Background(), srv.URL, "pk", "sk"); err != nil {
		t.Fatal(err)
	}
	if patched != `/api/public/v2/evaluators/a {"prompt":[],"type":"llm_as_judge"}` {
		t.Fatalf("patched %q", patched)
	}
}
