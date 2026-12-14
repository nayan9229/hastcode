package builder

import (
	"maps"
	"slices"
	"strings"

	"hastcode.com/site/internal/content"
)

// A Bulletin carries its beat's House Byline (ADR-0021), from its first
// day: no Bulletin was live before the mapping, so there is no switch-over
// day. A Bulletin on a beat site.yaml maps to no byline is credited to the
// Publisher and carries no author (ADR-0015). Same rule as the areas'
// bylines, byline-area.
func init() {
	registerStep(phaseValidate, 37, "validate bulletin bylines", validateBulletinBylines)
}

func validateBulletinBylines(s *site) error {
	s.checkBylineBeats()
	for _, b := range s.bulletins {
		beat := bulletinBeat(b)
		if beat == "" {
			continue // rule bulletin-beat reports it; there is no byline to expect
		}
		want := s.cfg.Bylines.For(BulletinKind, beat)
		switch {
		case b.Author == want:
		case want == "":
			s.fail(b.File, ruleBylineArea, "remove author %q: site.yaml maps no House Byline to the %s beat, so a Bulletin on it is credited to HastCode, the Publisher (ADR-0015)", b.Author, beat)
		default:
			s.fail(b.File, ruleBylineArea, "a Bulletin on the %s beat carries its House Byline (ADR-0021): author is %q, set `author: %s`", beat, b.Author, want)
		}
	}
	return nil
}

// checkBylineBeats fails each key under site.yaml's bylines.bulletins that
// is not a Bulletin beat: a typo would leave its beat's Bulletins credited
// to the Publisher without a word.
func (s *site) checkBylineBeats() {
	for _, key := range slices.Sorted(maps.Keys(s.cfg.Bylines.Bulletins)) {
		if !slices.Contains(content.BulletinBeats, key) {
			s.fail("", ruleBylineArea, "site.yaml bylines.bulletins names %q, which is not a Bulletin beat: fix the key to one of %s", key, strings.Join(content.BulletinBeats, ", "))
		}
	}
}

// bulletinBeat is b's beat, its first tag, or "" when that is not a beat.
func bulletinBeat(b *content.Bulletin) string {
	if len(b.Tags) == 0 || !slices.Contains(content.BulletinBeats, b.Tags[0]) {
		return ""
	}
	return b.Tags[0]
}
