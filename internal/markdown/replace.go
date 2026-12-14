package markdown

import (
	"regexp"
	"strings"
)

// ReplaceProse replaces the first run of source text that reads as old,
// whatever its line wrapping, with replacement (Markdown) and parses the
// document again. It reports whether old was found; the document is
// unchanged when it was not. Parsing again drops any block a step already
// inserted, so a step that replaces prose runs before those that insert.
func (d *Document) ReplaceProse(old, replacement string) bool {
	words := strings.Fields(old)
	if len(words) == 0 {
		return false
	}
	for i, w := range words {
		words[i] = regexp.QuoteMeta(w)
	}
	loc := regexp.MustCompile(strings.Join(words, `\s+`)).FindIndex(d.Source)
	if loc == nil {
		return false
	}
	src := make([]byte, 0, len(d.Source)-(loc[1]-loc[0])+len(replacement))
	src = append(src, d.Source[:loc[0]]...)
	src = append(src, replacement...)
	src = append(src, d.Source[loc[1]:]...)
	*d = *Parse(src)
	return true
}
