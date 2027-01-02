package protocol

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseConfigModelsAndCache(t *testing.T) {
	raw := []byte(`{
		"code": 0,
		"data": {
			"models": [
				{
					"id": "glm-5.3-flash",
					"name": "GLM-5.3-Flash",
					"credits": 0,
					"maxInputTokens": 1000000,
					"supportsImages": true,
					"reasoning": {"supportedLevels": ["low", "high", "max"]}
				},
				{
					"id": "glm-5.3-flash-paid",
					"name": "GLM-5.3-Flash",
					"credits": 0.08,
					"maxInputTokens": 1000000,
					"supportsImages": true,
					"onlyReasoning": true
				},
				{
					"id": "ignored-non-cli",
					"name": "Ignored",
					"credits": 1
				}
			],
			"agents": [
				{"name": "chat", "models": ["ignored-non-cli"]},
				{"name": "cli", "models": ["glm-5.3-flash", "glm-5.3-flash-paid"]}
			]
		}
	}`)

	models, err := ParseConfigModels("cn", raw)
	if err != nil {
		t.Fatalf("ParseConfigModels failed: %v", err)
	}
	if len(models) != 2 {
		t.Fatalf("expected 2 cli models, got %d: %+v", len(models), models)
	}
	if models[0].ID != "glm-5.3-flash" || models[0].Credits != "x0.00" || !models[0].Reasoning || !models[0].Vision {
		t.Fatalf("unexpected model[0]: %+v", models[0])
	}
	if models[1].ID != "glm-5.3-flash-paid" || models[1].Credits != "x0.08" || !models[1].Reasoning {
		t.Fatalf("unexpected model[1]: %+v", models[1])
	}

	tmp := filepath.Join(t.TempDir(), "models-cache.json")
	LoadModelsCache(tmp)
	t.Cleanup(func() {
		modelsMu.Lock()
		delete(dynamicModels, "cn")
		delete(dynamicUpdatedAt, "cn")
		modelsCachePath = ""
		modelsMu.Unlock()
	})

	UpdateDynamicModels("cn", models)
	if _, err := os.Stat(tmp); err != nil {
		t.Fatalf("expected cache file to be written: %v", err)
	}
	got := ListModels("cn")
	if len(got) != 2 || got[0].ID != "glm-5.3-flash" {
		t.Fatalf("expected dynamic list, got %+v", got)
	}

	// Simulate restart and reload from disk.
	modelsMu.Lock()
	delete(dynamicModels, "cn")
	delete(dynamicUpdatedAt, "cn")
	modelsMu.Unlock()

	LoadModelsCache(tmp)
	reloaded := ListModels("cn")
	if len(reloaded) != 2 || reloaded[1].ID != "glm-5.3-flash-paid" {
		t.Fatalf("expected reloaded list, got %+v", reloaded)
	}
}
