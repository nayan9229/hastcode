package builder

// Bulletins (ADR-0015, GLOSSARY "Bulletin"): a short, dated report of one
// first-party document, credited to the Publisher. Content is
// content/bulletins/<slug>.md (content.ParseBulletin), the page
// /bulletins/<slug>/ (step_render_bulletins.go). This file holds what the
// Bulletin steps share: its label, the spelling of its sections and the
// switch.

// bulletinLabel is a Bulletin as Readers see it: the page's label, the
// title card's kind and the Markdown twin's kind.
const bulletinLabel = "Bulletin"

// The Bulletin's H2 sections, in order: What changed, Who is affected and
// what to do, Why it matters (headingWhyItMatters, spelled as a Brief's).
// docs/editorial/bulletin-template.md is built against them.
const (
	headingWhatChanged   = "What changed"
	headingWhoIsAffected = "Who is affected and what to do"
)
