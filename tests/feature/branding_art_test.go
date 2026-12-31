package feature_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"app/tests"
)

type artManifest struct {
	Assets []struct {
		Path                string `json:"path"`
		SettingID           string `json:"setting_id"`
		Kind                string `json:"kind"`
		Status              string `json:"status"`
		AIGenerated         bool   `json:"ai_generated"`
		ReplacementRequired bool   `json:"replacement_required"`
	} `json:"assets"`
}

func TestHomepageUsesNewBrandingAndHowlNightSetting(t *testing.T) {
	client := tests.New(t)
	client.Get("/").
		AssertOK().
		AssertInertia("Welcome").
		AssertProp("settings.0.id", "starter-werewolves").
		AssertProp("settings.0.name", "Howl Night")
}

func TestPlaceholderArtIsVisiblyWatermarkedAndTracked(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "resources", "art", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest artManifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	if len(manifest.Assets) == 0 {
		t.Fatal("art manifest has no assets")
	}
	for _, asset := range manifest.Assets {
		if asset.SettingID != "starter-werewolves" || asset.Kind == "" {
			t.Errorf("asset metadata incomplete: %+v", asset)
		}
		if asset.Status != "ai-placeholder" || !asset.AIGenerated || !asset.ReplacementRequired {
			t.Errorf("asset is not tracked as replaceable AI placeholder: %+v", asset)
		}
		assetPath := filepath.Join("..", "..", asset.Path)
		content, err := os.ReadFile(assetPath)
		if err != nil {
			t.Errorf("missing asset %s: %v", asset.Path, err)
			continue
		}
		text := strings.ToLower(string(content))
		if !strings.Contains(text, "placeholder") || !strings.Contains(text, "replace") {
			t.Errorf("asset %s is not visibly watermarked as a replaceable placeholder", asset.Path)
		}
		if asset.Kind == "role_icon" && !strings.Contains(text, `data-asset-status="ai-placeholder"`) {
			t.Errorf("role icon %s missing watermark metadata", asset.Path)
		}
	}
}
