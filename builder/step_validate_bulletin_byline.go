package builder

import (
	"maps"
	"slices"
	"strings"

	"hastcode.com/site/internal/content"
)

// A Bulletin carries its beat's House Byline (ADR-0021), from its first
// day: no Bulletin was live before the mapping, so there is no switch-over
// day. Once site.yaml maps any beat it maps all five, so no Bulletin falls
// back to the Publisher; only a site that maps none (ADR-0015's) credits
// its Bulletins to HastCode, with no author. Same rule as the areas'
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
		case want == "" && len(s.cfg.Bylines.Bulletins) > 0:
			s.fail(b.File, ruleBylineArea, "a Bulletin carries its beat's House Byline (ADR-0021), but site.yaml names none for the %s beat: %s", beat, beatBylineFix(beat))
		case b.Author == want:
		case want == "":
			s.fail(b.File, ruleBylineArea, "remove author %q: site.yaml maps no Bulletin beat to a House Byline, so a Bulletin is credited to HastCode, the Publisher (ADR-0015)", b.Author)
		default:
			s.fail(b.File, ruleBylineArea, "a Bulletin on the %s beat carries its House Byline (ADR-0021): author is %q, set `author: %s`", beat, b.Author, want)
		}
	}
	return nil
}

// checkBylineBeats fails each key under site.yaml's bylines.bulletins that
// is not a Bulletin beat (a typo) and, once any beat is mapped, each beat
// with no byline there: make lead refuses that beat, and so does the build.
func (s *site) checkBylineBeats() {
	mapped := s.cfg.Bylines.Bulletins
	for _, key := range slices.Sorted(maps.Keys(mapped)) {
		if !slices.Contains(content.BulletinBeats, key) {
			s.fail("", ruleBylineArea, "site.yaml bylines.bulletins names %q, which is not a Bulletin beat: fix the key to one of %s", key, strings.Join(content.BulletinBeats, ", "))
		}
	}
	if len(mapped) == 0 {
		return
	}
	for _, beat := range content.BulletinBeats {
		if mapped[beat] == "" {
			s.fail("", ruleBylineArea, "Bulletin beat %s has no House Byline: %s (ADR-0021)", beat, beatBylineFix(beat))
		}
	}
}

// beatBylineFix is how to give beat a byline in site.yaml.
func beatBylineFix(beat string) string {
	return "add " + beat + " under bylines.bulletins in site.yaml"
}

// bulletinBeat is b's beat, its first tag, or "" when that is not a beat.
func bulletinBeat(b *content.Bulletin) string {
	if len(b.Tags) == 0 || !slices.Contains(content.BulletinBeats, b.Tags[0]) {
		return ""
	}
	return b.Tags[0]
}
