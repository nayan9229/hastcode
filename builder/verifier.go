package builder

import (
	"strings"
	"time"

	"hastcode.com/site/internal/schema"
	"hastcode.com/site/internal/views"
)

// The verifier (ADR-0019, ADR-0021, ADR-0022): every Explainer, Brief and
// Bulletin with a `verified` date names who checked it. With site.yaml's
// editorial_desk set, that is the desk, an Organization linking the
// Editorial Policy, for every Piece: no person is named. Otherwise a Piece
// the Author's Release recorded a Reviewer on (`reviewer`) names that
// Reviewer, linking their first profile; any other names the owner,
// site.yaml's owner_name, linking About's owner section, as Pieces
// verified before the Reviewer record always have. While owner_name is
// blank such a Piece, like one with no `verified` date, names nobody.
// An unknown Reviewer fails the build (reviewer-unknown), so it never
// falls back to the owner here.

// checker is who checked a Piece: the Verified by line, the public
// profiles (the Reviewer's same_as, or the owner's owner_same_as) its
// structured data names, and whether it is the editorial desk.
type checker struct {
	views.Verifier
	sameAs []string
	desk   bool
}

// editorialDesk is site.yaml's editorial_desk, "" while it is blank.
func (s *site) editorialDesk() string { return strings.TrimSpace(s.cfg.EditorialDesk) }

// whoChecked resolves the checker of a Piece verified on the given day
// once, for the page and its structured data, or is nil when nobody is to
// be named.
func (s *site) whoChecked(verified time.Time, reviewer string) *checker {
	if verified.IsZero() {
		return nil
	}
	if desk := s.editorialDesk(); desk != "" {
		return &checker{Verifier: views.Verifier{Name: desk, URL: editorialPolicyURL, On: verified}, desk: true}
	}
	if r := s.reviewer(reviewer); r != nil {
		return &checker{Verifier: views.Verifier{Name: r.Name, URL: r.profileURL(), On: verified}, sameAs: r.SameAs}
	}
	owner := s.ownerName()
	if owner == "" {
		return nil
	}
	return &checker{Verifier: views.Verifier{Name: owner, URL: ownerSectionURL, On: verified}, sameAs: s.cfg.OwnerSameAs}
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
// article's schema.org reviewedBy): the editorial desk as an Organization
// with the Editorial Policy as its url, else a Person with their public
// profiles as sameAs, or nil when nobody is to be named. The article's
// author stays its House Byline.
func (s *site) reviewedBy(verified time.Time, reviewer string) *schema.Author {
	c := s.whoChecked(verified, reviewer)
	if c == nil {
		return nil
	}
	if c.desk {
		return &schema.Author{Type: "Organization", Name: c.Name, URL: s.absURL(editorialPolicyURL)}
	}
	return &schema.Author{Type: "Person", Name: c.Name, SameAs: c.sameAs}
}
