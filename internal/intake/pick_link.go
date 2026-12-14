package intake

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"
)

// LinkLead is a document the Author names by its link, in place of a Lead
// from the queue: `make lead LINK=…`, and `make write` (spec "make write
// reuses the daily pipeline").
type LinkLead struct {
	// Link is the document's address: untrusted text, checked by
	// checkLink, never fetched here, never part of a file path.
	Link string
	// Title is the skeleton's title; empty leaves linkTitlePlaceholder for
	// the drafter, and then PickOptions.Slug names the file.
	Title string
	// Published is the document's own date; a Bulletin needs it.
	Published time.Time
}

// linkSource names the Source of every LinkLead in its Lead ID, so the
// same link gets the same ID on every pick.
const linkSource = "link"

// linkTitlePlaceholder is the title of a skeleton picked by link with no
// title: the drafter titles it on the primary query (spec "The
// query-first method").
const linkTitlePlaceholder = "TODO(author): the title, on the primary query"

// PickLink writes the draft skeleton for doc as Pick does for a queued
// Lead of the same kind, with the same options and the same refusals, and
// records doc's link as a Picked Lead, so no Intake run lists the document
// again; it returns the skeleton's path. It makes no network request.
//
// It also refuses, writing nothing: no kind (no Source suggests one), a
// link checkLink refuses, a link that is already an open or picked Lead
// (one document becomes at most one Piece), neither a title nor a slug,
// and a Bulletin with no date for its document.
func (in *Intake) PickLink(_ context.Context, doc LinkLead, opts PickOptions) (string, error) {
	if err := in.checkStateDir(); err != nil {
		return "", err
	}
	if in.ContentDir == "" {
		return "", errors.New("intake: no content directory to write the skeleton under")
	}
	source, err := checkLink(doc.Link)
	if err != nil {
		return "", err
	}
	if err := checkLinkPick(doc, opts); err != nil {
		return "", err
	}
	st, err := in.loadUnpicked(doc.Link)
	if err != nil {
		return "", err
	}
	now := in.pickTime()
	lead := Lead{
		ID:        leadID(linkSource, normaliseLink(doc.Link)),
		Source:    source,
		Title:     doc.Title,
		Link:      doc.Link,
		Published: doc.Published,
		Kind:      opts.Kind,
		Vertical:  opts.Vertical,
		Beat:      opts.Beat,
		FirstSeen: now.UTC(),
	}
	if lead.Title == "" {
		lead.Title = linkTitlePlaceholder
	}
	return in.writeSkeleton(st, lead, opts, now)
}

// checkLinkPick refuses what a link alone cannot supply: a kind, a title
// or slug, a one-line title and a Bulletin's document date.
func checkLinkPick(doc LinkLead, opts PickOptions) error {
	switch {
	case opts.Kind == "":
		return fmt.Errorf("intake: a link has no Source to suggest a kind; give one with KIND= (one of %s)", strings.Join(Kinds, ", "))
	case doc.Title == "" && opts.Slug == "":
		return errors.New("intake: a link gives no title to make a slug from; give TITLE= or SLUG=")
	case strings.ContainsFunc(doc.Title, unicode.IsControl): // a line break would end the Sources line early
		return fmt.Errorf("intake: TITLE= has a control character (%q); give the title on one line", doc.Title)
	case opts.Kind == bulletinKind && doc.Published.IsZero():
		return fmt.Errorf("intake: a Bulletin needs the date of its document, as it is published at most %s after it (ADR-0015); give it with PUBLISHED= (RFC 3339)",
			plural(int(BulletinMaxAge.Hours()), "hour"))
	}
	return nil
}

// CheckLink refuses, writing nothing, a link PickLink would refuse for
// itself: one checkLink refuses, or one that is already an open or picked
// Lead. make write asks before its paid resolving session (spec story 31).
func (in *Intake) CheckLink(link string) error {
	if err := in.checkStateDir(); err != nil {
		return err
	}
	if _, err := checkLink(link); err != nil {
		return err
	}
	_, err := in.loadUnpicked(link)
	return err
}

// loadUnpicked loads the state, refusing a link that is already an open or
// picked Lead.
func (in *Intake) loadUnpicked(link string) (*state, error) {
	st, err := loadState(in.StateDir)
	if err != nil {
		return nil, err
	}
	if err := st.checkUnpicked(link); err != nil {
		return nil, err
	}
	return st, nil
}

// maxLinkLength bounds a link given by hand; browsers and crawlers cap
// addresses near this length too.
const maxLinkLength = 2048

// linkPattern is a whole link urlPattern (covered.go) finds as one URL:
// no whitespace, quotes, backticks, angle brackets, parentheses or square
// brackets, so it sits in a YAML double-quoted scalar and a Markdown link
// as it is, and a later Intake run sees it as covered.
var linkPattern = regexp.MustCompile("^(?:" + urlPattern.String() + ")$")

// checkLink refuses a link that is not an absolute http or https address
// with a host and no user information; it returns the host, the
// skeleton's Source name.
func checkLink(link string) (string, error) {
	u, err := url.Parse(link)
	if err != nil || len(link) > maxLinkLength || !linkPattern.MatchString(link) || u.Hostname() == "" || u.User != nil {
		return "", fmt.Errorf("intake: link %q is not an absolute http or https address; give the document's own address (https://…)", link)
	}
	return u.Hostname(), nil
}

// pickedLinks are the normalised links of the Picked Leads: a run records
// an entry for one of them as Picked, never as a new Lead.
func (st *state) pickedLinks() map[string]bool {
	picked := map[string]bool{}
	for _, l := range st.Leads {
		if l.Decision == Picked && l.Link != "" {
			picked[normaliseLink(l.Link)] = true
		}
	}
	return picked
}

// checkUnpicked refuses a link that is already an open or picked Lead, by
// its normalised form, naming that Lead.
func (st *state) checkUnpicked(link string) error {
	norm := normaliseLink(link)
	for _, l := range st.Leads {
		if (l.Decision == Open || l.Decision == Picked) && normaliseLink(l.Link) == norm {
			return fmt.Errorf("intake: %s is already Lead %s (%q, %s); one document becomes at most one Piece", link, l.ID, l.Title, l.Decision)
		}
	}
	return nil
}
