package builder

import (
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/yuin/goldmark/ast"

	"hastcode.com/site/internal/content"
)

func init() {
	registerStep(phaseValidate, 36, "validate bulletin shape", validateBulletinShape)
}

// Rules for the Bulletin's shape (spec "Build gates", ADR-0015), in the
// style of the Brief rules. Each is an error in every mode, and each
// message ends by pointing at the Bulletin guide.
const (
	ruleBulletinLength        = "bulletin-length"
	ruleBulletinSections      = "bulletin-sections"
	ruleBulletinSource        = "bulletin-source"
	ruleBulletinLeadAge       = "bulletin-lead-age"
	ruleBulletinBeat          = "bulletin-beat"
	ruleBulletinKeys          = "bulletin-keys"
	ruleBulletinExplainerLink = "bulletin-explainer-link"
)

// bulletinGuide is where a Bulletin rule's message sends the Author.
const bulletinGuide = "see docs/editorial/bulletin-writing-guide.md"

// maxBulletinWords is a Bulletin's word limit, headings included.
const maxBulletinWords = 250

// validateBulletinShape enforces the Bulletin's shape on every Bulletin.
// Every broken rule is reported, not just the first.
func validateBulletinShape(s *site) error {
	for _, b := range s.bulletins {
		checkBulletinLength(s, b)
		checkBulletinSections(s, b)
		checkBulletinSource(s, b)
		checkBulletinLeadAge(s, b)
		checkBulletinBeat(s, b)
		checkBulletinKeys(s, b)
		checkBulletinExplainerLinks(s, b)
	}
	return nil
}

// failBulletin records an error on b under rule, pointing at the guide.
func failBulletin(s *site, b *content.Bulletin, rule, format string, args ...any) {
	s.fail(b.File, rule, format+" ("+bulletinGuide+")", args...)
}

// bulletinSections are a Bulletin's H2 sections, exactly these and in
// this order.
var bulletinSections = []string{headingWhatChanged, headingWhoIsAffected, headingWhyItMatters}

// checkBulletinSections: the H2 sections are exactly bulletinSections, in
// order, and nothing comes before the first.
func checkBulletinSections(s *site, b *content.Bulletin) {
	const shape = "a Bulletin has exactly ## " + headingWhatChanged + ", ## " + headingWhoIsAffected + ", ## " + headingWhyItMatters + ", in that order"
	intro, sections := b.Body.Sections()
	if len(intro) > 0 {
		failBulletin(s, b, ruleBulletinSections, "text before ## %s; a Bulletin opens with ## %s", headingWhatChanged, headingWhatChanged)
	}
	var got []string
	for _, sec := range sections {
		got = append(got, sec.Heading)
	}
	if slices.Equal(got, bulletinSections) {
		return
	}
	reported := false
	for _, h := range bulletinSections {
		if !slices.Contains(got, h) {
			failBulletin(s, b, ruleBulletinSections, "missing ## %s; %s", h, shape)
			reported = true
		}
	}
	for _, h := range got {
		if !slices.Contains(bulletinSections, h) {
			failBulletin(s, b, ruleBulletinSections, "unexpected section ## %s; %s", h, shape)
			reported = true
		}
	}
	if !reported {
		failBulletin(s, b, ruleBulletinSections, "sections are ## %s; %s", strings.Join(got, ", ## "), shape)
	}
}

// checkBulletinSource: source_url gives exactly one absolute http(s) URL,
// the first-party document the Bulletin reports. (That it is first-party
// is the Author's check, against the document itself.)
func checkBulletinSource(s *site, b *content.Bulletin) {
	switch len(b.SourceURLs) {
	case 0:
		failBulletin(s, b, ruleBulletinSource, "missing source_url: a Bulletin reports one first-party document; put its URL in source_url")
		return
	case 1:
	default:
		failBulletin(s, b, ruleBulletinSource, "source_url gives %d URLs; a Bulletin reports exactly one first-party document: keep it and link the others inline", len(b.SourceURLs))
		return
	}
	u, err := url.Parse(b.SourceURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		failBulletin(s, b, ruleBulletinSource, "source_url %q must be an absolute http(s) URL", b.SourceURL)
	}
}

// checkBulletinBeat: the first tag is one of content.BulletinBeats and no
// other tag is a beat.
func checkBulletinBeat(s *site, b *content.Bulletin) {
	beats := strings.Join(content.BulletinBeats, ", ")
	var found []string
	for _, tag := range b.Tags {
		if slices.Contains(content.BulletinBeats, tag) {
			found = append(found, tag)
		}
	}
	switch {
	case len(b.Tags) == 0:
		failBulletin(s, b, ruleBulletinBeat, "no beat tag: the first tag names the beat, one of %s", beats)
	case len(found) > 1:
		failBulletin(s, b, ruleBulletinBeat, "two beat tags, %q and %q: a Bulletin has exactly one beat", found[0], found[1])
	case len(found) == 1 && found[0] != b.Tags[0]:
		failBulletin(s, b, ruleBulletinBeat, "the beat tag %q comes first in tags", found[0])
	case len(found) == 0:
		failBulletin(s, b, ruleBulletinBeat, "unknown beat %q: the first tag names the beat, one of %s", b.Tags[0], beats)
	}
}

// foreignKeyReasons say why a Bulletin has none of the keys of other
// kinds (content.Bulletin.ForeignKeys).
var foreignKeyReasons = map[string]string{
	"author":   "a Bulletin is credited to HastCode, the Publisher, never to a byline",
	"vertical": "a Bulletin has a beat (its first tag), not a Vertical",
	"kind":     "a Bulletin is its own kind of Piece",
}

// checkBulletinKeys: no author, vertical or kind.
func checkBulletinKeys(s *site, b *content.Bulletin) {
	for _, key := range b.ForeignKeys {
		failBulletin(s, b, ruleBulletinKeys, "remove %s: %s", key, foreignKeyReasons[key])
	}
}

// checkBulletinExplainerLinks: linking an Explainer is optional, but each
// Explainer link names a live Explainer by its path (a draft is not
// loaded in Production, so a link to one is broken), and `explainers`
// lists exactly the linked slugs.
func checkBulletinExplainerLinks(s *site, b *content.Bulletin) {
	var linked []string
	for _, l := range s.explainerLinks(b.Body) {
		dest := string(l.node.Destination)
		if l.target == nil {
			failBulletin(s, b, ruleBrokenLink, "link %s points at no Explainer: there is no Explainer %q", dest, l.slug)
			continue
		}
		if !strings.HasPrefix(dest, "/") {
			failBulletin(s, b, ruleBulletinExplainerLink, "link %s names an Explainer by its slug; link it by its path, %s", dest, explainerURL(l.target))
		}
		if !slices.Contains(linked, l.slug) {
			linked = append(linked, l.slug)
		}
	}
	for _, slug := range b.Explainers {
		switch {
		case !slices.ContainsFunc(s.explainers, func(e *content.Explainer) bool { return e.Slug == slug }):
			failBulletin(s, b, ruleBrokenLink, "explainers lists %q, but there is no such Explainer", slug)
		case !slices.Contains(linked, slug):
			failBulletin(s, b, ruleBulletinExplainerLink, "explainers lists %q, but the body does not link to it", slug)
		}
	}
	for _, slug := range linked {
		if !slices.Contains(b.Explainers, slug) {
			failBulletin(s, b, ruleBulletinExplainerLink, "the body links to Explainer %q; add it to explainers in frontmatter", slug)
		}
	}
}

// maxLeadAge is how long before `published` a Bulletin's Lead may be
// dated: a Bulletin expires, it is never backfilled (ADR-0015).
const maxLeadAge = 72 * time.Hour

// checkBulletinLeadAge: lead_published is set, not after published, and
// at most maxLeadAge before it, each read in its own offset.
func checkBulletinLeadAge(s *site, b *content.Bulletin) {
	if b.LeadPublished.IsZero() {
		failBulletin(s, b, ruleBulletinLeadAge, "missing lead_published: the date of the document the Bulletin reports, RFC 3339 with an offset")
		return
	}
	age := b.Published.Sub(b.LeadPublished)
	switch {
	case age < 0:
		failBulletin(s, b, ruleBulletinLeadAge, "lead_published %s is after published %s; a Bulletin is published after the document it reports", b.LeadPublished.Format(time.RFC3339), b.Published.Format(time.RFC3339))
	case age > maxLeadAge:
		failBulletin(s, b, ruleBulletinLeadAge, "lead_published is %s before published; a Bulletin is published at most %d hours after its Lead, or not at all", hoursText(age), int(maxLeadAge.Hours()))
	}
}

// hoursText spells d in hours: "73 hours", "72.5 hours".
func hoursText(d time.Duration) string {
	return strconv.FormatFloat(d.Hours(), 'f', -1, 64) + " hours"
}

// checkBulletinLength: the body is at most maxBulletinWords words.
func checkBulletinLength(s *site, b *content.Bulletin) {
	if n := b.Body.Words([]ast.Node{b.Body.Root}); n > maxBulletinWords {
		failBulletin(s, b, ruleBulletinLength, "body is %d words; a Bulletin is at most %d words, headings included", n, maxBulletinWords)
	}
}
