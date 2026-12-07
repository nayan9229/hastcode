package builder

// A House Byline (an organization-kind Author) is a disclosed house name,
// never a real individual (ADR-0019). A face photo or profile links would
// present it as a person, so either fails the build.
func init() {
	registerStep(phaseValidate, 13, "validate house bylines", validateHouseBylines)
}

const ruleHouseByline = "house-byline"

func validateHouseBylines(s *site) error {
	for _, a := range s.sortedAuthors() {
		if !a.IsOrganization() {
			continue
		}
		if a.Photo != "" {
			s.fail(a.File, ruleHouseByline, "a house byline has no photo: remove `photo` (%s)", a.Photo)
		}
		if len(a.SameAs) > 0 {
			s.fail(a.File, ruleHouseByline, "a house byline has no personal links: empty `same_as`")
		}
	}
	return nil
}
