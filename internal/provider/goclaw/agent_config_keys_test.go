package goclaw

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"

	"github.com/dataplanelabs/gcplane/internal/manifest"
)

func agentRuntimeConfig() map[string]any {
	return map[string]any{
		"compactionConfig": map[string]any{
			"maxHistoryShare":  0.15,
			"keepLastMessages": 20.0,
			"memoryFlush":      map[string]any{"softThresholdTokens": 4000.0},
		},
		"contextPruning": map[string]any{
			"mode":                 "cache-ttl",
			"softTrimRatio":        0.3,
			"minPrunableToolChars": 20000.0,
			"softTrim":             map[string]any{"headChars": 1500.0},
		},
	}
}

func TestAgent_RuntimeConfigKeysReachGoClawUnchanged(t *testing.T) {
	var body map[string]any
	p, cleanup := newTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			json.NewEncoder(w).Encode(map[string]any{"agents": []map[string]any{{"id": "uuid-bot", "agent_key": "bot-one"}}})
			return
		}
		body = nil
		json.NewDecoder(r.Body).Decode(&body)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(body)
	}))
	defer cleanup()

	spec := agentRuntimeConfig()
	for name, apply := range map[string]func() error{
		"create": func() error { return p.Create(context.Background(), manifest.KindAgent, "bot-one", spec) },
		"update": func() error { return p.Update(context.Background(), manifest.KindAgent, "bot-one", spec) },
	} {
		if err := apply(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for wire, field := range map[string]string{"compaction_config": "compactionConfig", "context_pruning": "contextPruning"} {
			if !reflect.DeepEqual(body[wire], spec[field]) {
				t.Errorf("%s: %s = %v, want %v", name, wire, body[wire], spec[field])
			}
		}
	}
}

func TestAgent_Observe_IgnoresStoredRuntimeConfig(t *testing.T) {
	p, cleanup := newTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"agents": []map[string]any{{
			"id": "uuid-bot", "agent_key": "bot-one",
			"context_pruning":   map[string]any{"soft_trim_ratio": 0.3},
			"compaction_config": map[string]any{"max_history_share": 0.7},
		}}})
	}))
	defer cleanup()

	observed, err := p.Observe(context.Background(), manifest.KindAgent, "bot-one")
	if err != nil {
		t.Fatalf("observe: %v", err)
	}
	for _, field := range []string{"contextPruning", "compactionConfig"} {
		if v, ok := observed[field]; ok {
			t.Errorf("observed %s = %v, want it left out of comparison", field, v)
		}
	}
}
