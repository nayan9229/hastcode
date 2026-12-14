package builder

import (
	"time"

	"hastcode.com/site/internal/schema"
	"hastcode.com/site/internal/views"
)

// The verifier (ADR-0019, ADR-0021): every Explainer, Brief and Bulletin
// with a `verified` date names the person who checked it. A Piece the
// Author's Release recorded a Reviewer on (`reviewer`) names that
// Reviewer, linking their first profile; any other names the owner,
// site.yaml's owner_name, linking About's owner section, as Pieces
// verified before the Reviewer record always have. While owner_name is
// blank such a Piece, like one with no `verified` date, names nobody.
// An unknown Reviewer fails the build (reviewer-unknown), so it never
// falls back to the owner here.

// verifier is who checked a Piece verified on the given day, or nil when
// nobody is to be named.
func (s *site) verifier(verified time.Time, reviewer string) *views.Verifier {
	if verified.IsZero() {
		return nil
	}
	if r := s.reviewer(reviewer); r != nil {
		return &views.Verifier{Name: r.Name, URL: r.profileURL(), On: verified}
	}
	owner := s.ownerName()
	if owner == "" {
		return nil
	}
	return &views.Verifier{Name: owner, URL: ownerSectionURL, On: verified}
}

// reviewedBy is the Piece's verifier for its structured data (the
// article's schema.org reviewedBy): a Person with their public profiles
// (the Reviewer's same_as, or the owner's owner_same_as) as sameAs, or nil
// when verifier names nobody. The article's author stays its House Byline
// or the Publisher.
func (s *site) reviewedBy(verified time.Time, reviewer string) *schema.Author {
	v := s.verifier(verified, reviewer)
	if v == nil {
		return nil
	}
	sameAs := s.cfg.OwnerSameAs
	if r := s.reviewer(reviewer); r != nil {
		sameAs = r.SameAs
	}
	return &schema.Author{Type: "Person", Name: v.Name, SameAs: sameAs}
}
