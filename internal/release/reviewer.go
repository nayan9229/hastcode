package release

import (
	"fmt"
	"strings"
)

// Reviewer is a real, named person who verified the Pieces a Release
// releases (ADR-0021): ID is their short identifier in site.yaml's
// reviewers, the value a released Piece's reviewer line carries; Name is
// how the release names them. cmd/release reads the configured Reviewers
// through the builder's loader and passes them in, as it does the Bulletins
// switch.
type Reviewer struct {
	ID, Name string
}

// ChooseReviewer is the Reviewer a Release records, by id among the
// configured Reviewers. With none configured and none given it is nil and
// the Release is the one before the Reviewer record. Once one is
// configured, a Release must name one: an empty id is refused, naming the
// choices, and so is an id that is not configured, so that a typing
// mistake cannot credit nobody.
func ChooseReviewer(id string, configured []Reviewer) (*Reviewer, error) {
	if id == "" && len(configured) == 0 {
		return nil, nil
	}
	if len(configured) == 0 {
		return nil, fmt.Errorf("reviewer %q is not configured: site.yaml lists no Reviewers yet (reviewers:), so a Release names none", id)
	}
	var ids []string
	for i, r := range configured {
		if r.ID == id {
			return &configured[i], nil
		}
		ids = append(ids, r.ID)
	}
	if id == "" {
		return nil, fmt.Errorf("name the Reviewer who verified these Pieces, one of %s (site.yaml reviewers:)", strings.Join(ids, ", "))
	}
	return nil, fmt.Errorf("reviewer %q is not in site.yaml's reviewers: use one of %s", id, strings.Join(ids, ", "))
}
