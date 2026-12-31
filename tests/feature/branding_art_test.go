package feature_test

import (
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

func TestVisibleUIHasNoPlaceholderOrObviousAITemplateCopy(t *testing.T) {
	files := []string{
		filepath.Join("..", "..", "resources", "js", "pages", "Welcome.vue"),
		filepath.Join("..", "..", "resources", "js", "components", "RulesContent.vue"),
		filepath.Join("..", "..", "resources", "js", "components", "GamePreview.vue"),
	}
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		text := strings.ToLower(string(content))
		for _, banned := range []string{"ai placeholder", "replace before launch", "human-first"} {
			if strings.Contains(text, banned) {
				t.Errorf("%s still contains visible placeholder copy %q", file, banned)
			}
		}
	}
}
