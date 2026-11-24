package content

import "time"

// India is the offset drafts are dated in (spec "India day", decided
// 2026-11-24): `make lead` and `make daily` write `published` (and an
// Explainer's `reviewed`) in +05:30, so a run just after midnight in India
// lands on the India Publication Day, not the previous UTC day. India keeps
// no daylight saving, so a fixed offset needs no time-zone database. Live
// Pieces keep whatever offset they were published with: every day rule
// reads a Piece's day in its own offset.
var India = time.FixedZone("IST", 5*60*60+30*60)
