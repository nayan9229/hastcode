package daily

// The chooser's beats are copies of content.BulletinBeats, the list the
// build checks a Bulletin's beat tag against: its JSON schema's enum and
// its instructions. ADR-0020 renamed the fifth beat in all of them at once.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"hastcode.com/site/internal/content"
)

func TestDryRun_TheChoosersBeatsAreTheBuildsBeats(t *testing.T) {
	r := dryRun(t, dryRunSetup{bulletinsEnabled: true, leads: []lead{goFix}})

	b, err := os.ReadFile(filepath.Join(r.root, "stub-log", "schema-0.json"))
	if err != nil {
		t.Fatalf("the chooser got no JSON schema: %v", err)
	}
	var schema struct {
		Properties struct {
			Picks struct {
				Items struct {
					Properties struct {
						Beat struct {
							Enum []string `json:"enum"`
						} `json:"beat"`
					} `json:"properties"`
				} `json:"items"`
			} `json:"picks"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(b, &schema); err != nil {
		t.Fatalf("the chooser's schema is not JSON: %v\n%s", err, b)
	}
	if got := schema.Properties.Picks.Items.Properties.Beat.Enum; !slices.Equal(got, content.BulletinBeats) {
		t.Errorf("the chooser's beat enum is %q, want content.BulletinBeats %q", got, content.BulletinBeats)
	}

	for _, beat := range content.BulletinBeats {
		if !strings.Contains(r.prompt, beat) {
			t.Errorf("the chooser's instructions do not name the beat %q", beat)
		}
	}
	if strings.Contains(r.prompt, "standards-and-regulation") {
		t.Error("the chooser's instructions still name the retired beat standards-and-regulation")
	}
}
