package builder

import (
	"time"

	"hastcode.com/site/internal/schema"
	"hastcode.com/site/internal/views"
)

// The verifier (ADR-0019, spec "Verifier"): every Explainer, Brief and
// Bulletin with a `verified` date names the Author, site.yaml's
// owner_name, as the person who checked it. Only the Author fills in the
// name: while it is blank, or the Piece has no `verified` date, nothing
// names a verifier.

// verifier is who checked a Piece verified on the given day, linking
// About's owner section, or nil when nobody is to be named.
func (s *site) verifier(verified time.Time) *views.Verifier {
	owner := s.ownerName()
	if owner == "" || verified.IsZero() {
		return nil
	}
	return &views.Verifier{Name: owner, URL: ownerSectionURL, On: verified}
}

// reviewedBy is the Piece's verifier for its structured data (the
// article's schema.org reviewedBy): a Person with the owner's public
// profiles (owner_same_as) as sameAs, or nil when verifier names nobody.
// The article's author stays its House Byline or the Publisher.
func (s *site) reviewedBy(verified time.Time) *schema.Author {
	v := s.verifier(verified)
	if v == nil {
		return nil
	}
	return &schema.Author{Type: "Person", Name: v.Name, SameAs: s.cfg.OwnerSameAs}
}
