package builder

// Reviewer is one entry of site.yaml's reviewers (ADR-0021): a real,
// named person who verifies drafts claim by claim before the Author
// releases them. ID is what a released Piece's reviewer line carries;
// Name is how the Piece names them; SameAs are their public profiles
// (absolute https URLs, rule reviewer-links), the sameAs of the Piece's
// reviewedBy Person. A Reviewer is never a House Byline (rule
// reviewer-not-byline) and never gets an Author page.
type Reviewer struct {
	ID     string   `yaml:"id"`
	Name   string   `yaml:"name"`
	SameAs []string `yaml:"same_as"`
}
