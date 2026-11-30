package builder

import "hastcode.com/site/internal/content"

func init() {
	registerStep(phaseLoad, 26, "load bulletins", loadBulletins)
}

func loadBulletins(s *site) error {
	return s.eachMarkdown("bulletins", func(rel string, data []byte) {
		b, err := content.ParseBulletin(rel, data)
		if err != nil {
			s.fail(rel, ruleFrontmatter, "%v", err)
			return
		}
		s.bulletins = append(s.bulletins, b)
	})
}
