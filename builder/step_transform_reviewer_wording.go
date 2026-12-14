package builder

// The pages say who verifies (ADR-0021): while site.yaml lists no
// Reviewer, the Author verifies every piece, and About and the Editorial
// Policy say so in the words written in content/pages/. From the day one
// is listed, the Reviewers verify and the Author releases: this step puts
// the sentences below in place of the ones that say one person verifies.
// The Markdown keeps today's wording, so a page reads exactly as before
// while no Reviewer is listed.
//
// A Bulletin byline's profile (content/authors/) is written the other way
// round, for the day Reviewers exist (spec "Style guides are the
// persona"): while none is listed, this step puts back the sentence the
// older House Bylines' profiles carry, so no profile names Reviewers who
// do not exist yet. Those older profiles keep their wording in both
// states.
//
// builder/reviewers_on_pages_test.go and bulletin_byline_test.go build the
// repository's own pages and profiles in both states, so a change to the
// wording in content/ that this step no longer finds fails them. The step
// itself does not fail a build on a passage it does not find: fixture
// pages in other tests carry none of them.
func init() {
	// Before every step that inserts a block into a page or profile:
	// replacing prose parses the Markdown again.
	registerStep(phaseTransform, 5, "say who verifies on the pages", sayWhoVerifies)
}

// proseSwap is one passage of a page and what it reads once a Reviewer is
// listed.
type proseSwap struct{ today, withReviewers string }

// withReviewersWording are the passages that say one person verifies, by
// page, and the Markdown that replaces each once a Reviewer is listed.
var withReviewersWording = map[string][]proseSwap{
	aboutURL: {{
		today:         "every piece is researched, verified and edited by the Author before it is published",
		withReviewers: "every piece is verified claim by claim by one of the Reviewers named above before the Author releases it",
	}},
	editorialPolicyURL: {{
		today: `One person, the Author, verifies every piece. A draft is only the start: the
Author researches every claim against its first-party source, checks every number, diagram and code sample, rewrites
what is wrong or unclear, and decides whether the piece is published. We
publish only as many pieces as the Author can verify this way.`,
		withReviewers: `Named Reviewers verify every piece before it is published. Each is a real
person, named with their public profiles on the
[About page](` + ownerSectionURL + `), and a verified piece names who
checked it. A draft is only the start: the Reviewer researches every claim
against its first-party source, checks every number, diagram and code
sample, and rewrites what is wrong or unclear. The Author then decides
whether the piece is published, and releases it. We publish only as many
pieces as the Reviewers can verify this way.`,
	}},
}

// aboutDescription is About's description once a Reviewer is listed, in
// place of today's "verified and edited by one person".
var aboutDescription = proseSwap{
	today:         "HastCode explains how real systems are built: architecture Explainers and short Briefs for backend engineers, researched, verified and edited by one person.",
	withReviewers: "HastCode explains how real systems are built: architecture Explainers and short Briefs for backend engineers, checked claim by claim by named Reviewers.",
}

// Before a Reviewer is listed, a profile that says named Reviewers verify
// says what the older House Bylines' profiles say instead.
const (
	reviewersVerifyProfile = "Pieces published under this name are verified by named Reviewers, who check every claim against its Source before release."
	oneVerifierProfile     = "Pieces published under this name are researched, verified and edited by the one person behind HastCode, who is accountable for them."
)

func sayWhoVerifies(s *site) error {
	if len(s.cfg.Reviewers) == 0 {
		for _, a := range s.authors {
			if a.IsOrganization() {
				a.Bio.ReplaceProse(reviewersVerifyProfile, oneVerifierProfile)
			}
		}
		return nil
	}
	for _, p := range s.publishedPages() {
		url := staticPageURL(p)
		for _, w := range withReviewersWording[url] {
			p.Body.ReplaceProse(w.today, w.withReviewers)
		}
		if url == aboutURL && p.Description == aboutDescription.today {
			p.Description = aboutDescription.withReviewers
		}
	}
	return nil
}
