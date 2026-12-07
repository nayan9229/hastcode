package builder

import (
	"time"

	"hastcode.com/site/internal/content"
)

// Bylines is the area → House Byline mapping (ADR-0019), site.yaml
// "bylines": the Author file slug a new Piece is credited to. `make lead`
// writes it into a skeleton's author. A Bulletin has no byline: it is
// credited to the Publisher (ADR-0015).
type Bylines struct {
	// SwitchOverDay is the first Publication Day on which an Explainer or
	// Brief must carry its area's byline (rule byline-area); Pieces
	// published before it keep theirs. Zero turns the rule off.
	SwitchOverDay time.Time `yaml:"switch_over_day"`
	// Verticals maps a Vertical slug to the byline of its Explainers.
	Verticals map[string]string `yaml:"verticals"`
	// Briefs is every Brief's byline.
	Briefs string `yaml:"briefs"`
	// RepoProfiles is every Repo Profile's byline, whatever its Vertical.
	RepoProfiles string `yaml:"repo_profiles"`
	// Comparisons is every Comparison's byline, whatever its Vertical.
	Comparisons string `yaml:"comparisons"`
}

// The kinds of Piece that are not Explainers, as For takes them beside
// the Explainer kinds (content.Kind).
const (
	BriefKind    = "brief"
	BulletinKind = "bulletin"
)

// For is the one answer to which House Byline a Piece of kind in vertical
// takes, for `make lead` and rule byline-area alike: the Briefs byline
// for a Brief, the Repo Profiles byline for a Repo Profile, the
// Comparisons byline for a Comparison, else the Vertical's. It is "" for a Bulletin, credited to the Publisher, and
// for an area site.yaml maps to none.
func (b Bylines) For(kind, vertical string) string {
	switch kind {
	case BulletinKind:
		return ""
	case BriefKind:
		return b.Briefs
	case string(content.RepoProfile):
		return b.RepoProfiles
	case string(content.Comparison):
		return b.Comparisons
	}
	return b.Verticals[vertical]
}
