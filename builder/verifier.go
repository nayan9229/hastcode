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

// checker is who checked a Piece: the Verified by line, and the public
// profiles (the Reviewer's same_as, or the owner's owner_same_as) its
// structured data names.
type checker struct {
	views.Verifier
	sameAs []string
}

// whoChecked resolves the checker of a Piece verified on the given day
// once, for the page and its structured data, or is nil when nobody is to
// be named.
func (s *site) whoChecked(verified time.Time, reviewer string) *checker {
	if verified.IsZero() {
		return nil
	}
	if r := s.reviewer(reviewer); r != nil {
		return &checker{views.Verifier{Name: r.Name, URL: r.profileURL(), On: verified}, r.SameAs}
	}
	owner := s.ownerName()
	if owner == "" {
		return nil
	}
	return &checker{views.Verifier{Name: owner, URL: ownerSectionURL, On: verified}, s.cfg.OwnerSameAs}
}

// verifier is the Verified by line of a Piece verified on the given day,
// or nil when nobody is to be named.
func (s *site) verifier(verified time.Time, reviewer string) *views.Verifier {
	c := s.whoChecked(verified, reviewer)
	if c == nil {
		return nil
	}
	return &c.Verifier
}

// reviewedBy is the Piece's checker for its structured data (the
// article's schema.org reviewedBy): a Person with their public profiles as
// sameAs, or nil when nobody is to be named. The article's author stays
// its House Byline.
func (s *site) reviewedBy(verified time.Time, reviewer string) *schema.Author {
	c := s.whoChecked(verified, reviewer)
	if c == nil {
		return nil
	}
	return &schema.Author{Type: "Person", Name: c.Name, SameAs: c.sameAs}
}
