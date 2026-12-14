package builder

import (
	"time"

	"hastcode.com/site/internal/content"
)

// Bylines is the area → House Byline mapping (ADR-0019), site.yaml
// "bylines": the Author file slug a new Piece is credited to. `make lead`
// writes it into a skeleton's author. A Bulletin takes its beat's byline
// (ADR-0021); only a site that maps no beat credits its Bulletins to the
// Publisher (ADR-0015).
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
	// Bulletins maps a Bulletin beat (content.BulletinBeats) to the byline
	// of its Bulletins. It needs no switch-over day: no Bulletin was live
	// when it came in (ADR-0021).
	Bulletins map[string]string `yaml:"bulletins"`
}

// The kinds of Piece that are not Explainers, as For takes them beside
// the Explainer kinds (content.Kind).
const (
	BriefKind    = "brief"
	BulletinKind = "bulletin"
)

// For is the one answer to which House Byline a Piece of kind in area
// takes, for `make lead` and rule byline-area alike. area is a Vertical,
// or a beat for a Bulletin. It is the beat's byline for a Bulletin, the
// Briefs byline for a Brief, the Repo Profiles byline for a Repo Profile,
// the Comparisons byline for a Comparison, else the Vertical's. It is ""
// for an area site.yaml maps to none, which make lead refuses and rule
// byline-area reports.
func (b Bylines) For(kind, area string) string {
	switch kind {
	case BulletinKind:
		return b.Bulletins[area]
	case BriefKind:
		return b.Briefs
	case string(content.RepoProfile):
		return b.RepoProfiles
	case string(content.Comparison):
		return b.Comparisons
	}
	return b.Verticals[area]
}
