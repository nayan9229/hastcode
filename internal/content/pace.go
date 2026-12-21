package content

import "time"

// The daily caps and the Lead's age limit: the one place the build
// (builder's publish-pace and bulletin-lead-age rules), the release
// (internal/release) and Intake's pick read them from. scripts/daily.sh
// and scripts/daily/candidates.py keep copies (shell and Python cannot
// import Go), each with a comment pointing here: change them with these.

// MaxExplainersAndBriefsPerDay is the Publish cap (ADR-0010): Explainers
// per Publication Day. Briefs left the build's and the release's count in
// ADR-0023; the name stays because make daily's drafting split still
// gives a Brief one of these slots (ADR-0016).
const MaxExplainersAndBriefsPerDay = 2

// MaxBulletinsPerDay is the Bulletin cap (ADR-0015), counted apart from
// and on top of MaxExplainersAndBriefsPerDay: a Bulletin never fills an
// Explainer's slot.
const MaxBulletinsPerDay = 1

// CapStart is the first Publication Day the caps apply to (ADR-0010): the
// 32 Explainers published on 28 and 29 October 2026, before the cap, stay.
var CapStart = time.Date(2026, 10, 30, 0, 0, 0, 0, time.UTC)

// MaxLeadAge is how old a Lead may be, by its date, when a Brief or a
// Bulletin is made of it: 72 hours (3 days). A Bulletin is published, and
// released, at most MaxLeadAge after its Lead's date (lead_published), or
// not at all: it expires, it is never backfilled (ADR-0015).
const MaxLeadAge = 72 * time.Hour
