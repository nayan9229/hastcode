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

// profileURL is where a Piece's "Verified by" line links the Reviewer:
// their first profile, or About's owner section when they list none.
func (r *Reviewer) profileURL() string {
	if len(r.SameAs) > 0 {
		return r.SameAs[0]
	}
	return ownerSectionURL
}

// reviewer is the configured Reviewer with the given id, or nil for ""
// and for an id site.yaml does not list (rule reviewer-unknown).
func (s *site) reviewer(id string) *Reviewer {
	if id == "" {
		return nil
	}
	for i := range s.cfg.Reviewers {
		if s.cfg.Reviewers[i].ID == id {
			return &s.cfg.Reviewers[i]
		}
	}
	return nil
}
