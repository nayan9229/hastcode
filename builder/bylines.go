package builder

import "hastcode.com/site/internal/content"

// Bylines is the area → House Byline mapping (ADR-0019), site.yaml
// "bylines": the Author file slug a new Piece is credited to. `make lead`
// writes it into a skeleton's author. A Bulletin has no byline: it is
// credited to the Publisher (ADR-0015).
type Bylines struct {
	// Verticals maps a Vertical slug to the byline of its Explainers.
	Verticals map[string]string `yaml:"verticals"`
	// Briefs is every Brief's byline.
	Briefs string `yaml:"briefs"`
	// RepoProfiles is every Repo Profile's byline, whatever its Vertical.
	RepoProfiles string `yaml:"repo_profiles"`
}

// Explainer is the byline of an Explainer of kind in vertical: the Repo
// Profiles byline for a Repo Profile, else the Vertical's; "" when
// site.yaml maps none.
func (b Bylines) Explainer(kind content.Kind, vertical string) string {
	if kind == content.RepoProfile {
		return b.RepoProfiles
	}
	return b.Verticals[vertical]
}
