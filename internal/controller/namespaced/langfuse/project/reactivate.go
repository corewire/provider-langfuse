package project

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const pausedNoConnection = "LLM_CONNECTION_MISSING"

var httpClient = &http.Client{Timeout: 15 * time.Second}

// reactivateEvaluators re-saves evaluators Langfuse paused because they were created before the project's LLM connection.
func reactivateEvaluators(ctx context.Context, host, publicKey, secretKey string) error {
	var evs struct {
		Data []map[string]json.RawMessage `json:"data"`
	}
	if err := call(ctx, http.MethodGet, host+"/api/public/v2/evaluators", publicKey, secretKey, nil, &evs); err != nil {
		return err
	}
	var conns struct {
		Data []json.RawMessage `json:"data"`
	}
	checked := false
	for _, ev := range evs.Data {
		var reason string
		_ = json.Unmarshal(ev["pausedReason"], &reason)
		if reason != pausedNoConnection {
			continue
		}
		if !checked {
			if err := call(ctx, http.MethodGet, host+"/api/public/llm-connections", publicKey, secretKey, nil, &conns); err != nil {
				return err
			}
			checked = true
		}
		if len(conns.Data) == 0 {
			return nil
		}
		body := map[string]json.RawMessage{}
		for _, k := range []string{"type", "prompt", "variableMapping", "outputDefinition", "modelConfig"} {
			if v, ok := ev[k]; ok && string(v) != "null" {
				body[k] = v
			}
		}
		var id string
		_ = json.Unmarshal(ev["id"], &id)
		if err := call(ctx, http.MethodPatch, host+"/api/public/v2/evaluators/"+id, publicKey, secretKey, body, nil); err != nil {
			return err
		}
	}
	return nil
}

func call(ctx context.Context, method, url, publicKey, secretKey string, body, out any) error {
	var r bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&r).Encode(body); err != nil {
			return err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, url, &r)
	if err != nil {
		return err
	}
	req.SetBasicAuth(publicKey, secretKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("%s %s: %s", method, url, resp.Status)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
