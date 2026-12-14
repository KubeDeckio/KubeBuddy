package scan

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/KubeDeckio/KubeBuddy/internal/checks"
)

func TestAKSCatalogueWithContrastingClusterFixtures(t *testing.T) {
	checksDir := filepath.Join("..", "..", "checks", "aks")
	catalogue, err := checks.LoadCatalog(checksDir)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join("testdata", "aks-sample.json"))
	if err != nil {
		t.Fatal(err)
	}
	var failing map[string]any
	if err := json.Unmarshal(data, &failing); err != nil {
		t.Fatal(err)
	}
	failing["identity"] = map[string]any{"type": "None"}
	properties := failing["properties"].(map[string]any)
	properties["currentKubernetesVersion"] = "1.22.0"
	properties["addonProfiles"].(map[string]any)["kubeDashboard"] = map[string]any{"enabled": true}
	data, err = json.Marshal(failing)
	if err != nil {
		t.Fatal(err)
	}
	failingPath := filepath.Join(t.TempDir(), "failing.json")
	if err := os.WriteFile(failingPath, data, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name, path string
		failing    bool
	}{
		{"passing", filepath.Join("testdata", "aks-passing.json"), false},
		{"failing", failingPath, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			result, err := RunAKS(AKSOptions{ChecksDir: checksDir, InputFile: tt.path})
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Checks) != len(catalogue.Checks) {
				t.Fatalf("got %d AKS results for %d catalogue checks", len(result.Checks), len(catalogue.Checks))
			}
			for _, check := range result.Checks {
				if (check.Total > 0) != tt.failing || check.SummaryMessage != "" {
					t.Errorf("%s: findings=%d, summary=%q; want failing=%t", check.ID, check.Total, check.SummaryMessage, tt.failing)
				}
			}
		})
	}
}

func TestRunAKS(t *testing.T) {
	t.Helper()

	result, err := RunAKS(AKSOptions{
		ChecksDir: filepath.Clean(filepath.Join("..", "..", "checks", "aks")),
		InputFile: filepath.Clean(filepath.Join("..", "..", "internal", "scan", "testdata", "aks-sample.json")),
	})
	if err != nil {
		t.Fatalf("run aks scan: %v", err)
	}

	if len(result.Checks) == 0 {
		t.Fatalf("expected aks checks to execute")
	}

	found := false
	for _, check := range result.Checks {
		if check.ID == "AKSSEC001" && check.Total == 1 {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected AKSSEC001 finding from sample input")
	}
	for _, id := range []string{"AKSBP007", "AKSBP011", "AKSRES005", "AKSSEC008"} {
		found := false
		for _, check := range result.Checks {
			if check.ID == id {
				found = true
			}
		}
		if !found {
			t.Errorf("native AKS check %s was skipped", id)
		}
	}
}

func TestRunAKSRespectsExcludedChecksFromConfig(t *testing.T) {
	t.Helper()

	dir := t.TempDir()
	configPath := filepath.Join(dir, "kubebuddy-config.yaml")
	if err := os.WriteFile(configPath, []byte("excluded_checks:\n  - AKSSEC001\n"), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	result, err := RunAKS(AKSOptions{
		ChecksDir:  filepath.Clean(filepath.Join("..", "..", "checks", "aks")),
		ConfigPath: configPath,
		InputFile:  filepath.Clean(filepath.Join("..", "..", "internal", "scan", "testdata", "aks-sample.json")),
	})
	if err != nil {
		t.Fatalf("run aks scan: %v", err)
	}

	for _, check := range result.Checks {
		if check.ID == "AKSSEC001" {
			t.Fatalf("expected AKSSEC001 to be excluded")
		}
	}
}
