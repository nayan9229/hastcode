package builder_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"

	"hastcode.com/site/builder"
	"hastcode.com/site/internal/buildtest"
)

// Reviewers on the pages (ADR-0021, ticket 10): from the day site.yaml
// lists a Reviewer, About names each one with their links as the people
// who verify every claim before a Piece is released. With none listed, the
// page says what it says today. These tests build the repository's own
// pages and byline profiles, the wording Readers get.

// reviewedPagesBuild builds the repository's pages and bylines with the
// owner named and reviewers configured, and fails on any build error.
func reviewedPagesBuild(t *testing.T, reviewers []builder.Reviewer) string {
	t.Helper()
	cfg := withBeatBylines(buildtest.Config())
	cfg.OwnerName = "Kim Fixture"
	cfg.OwnerSameAs = ownerLinks
	cfg.Reviewers = reviewers
	out, res := buildtest.Build(t, cfg, withRepoBylines(t, repoPagesTree(t)))
	if len(res.Errors) != 0 {
		t.Fatalf("build failed:\n%s", res)
	}
	return out
}

func TestReviewersOnPages_AboutNamesEachReviewerWithTheirLinksAboveTheBylines(t *testing.T) {
	out := reviewedPagesBuild(t, fixtureReviewers)

	text := ownerSectionText(t, out)
	for _, want := range []string{
		"Sam Fixture: github.com, sam.example", "Lee Fixture: github.com",
		"checks every claim against its first-party source before the Author releases it",
		"HastCode is run by one person, Kim Fixture",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("About's owner section = %q, want it to say %q", text, want)
		}
	}
	if strings.Contains(text, "researches, verifies and edits every piece") {
		t.Errorf("About's owner section still says the owner verifies every piece: %q", text)
	}
	if strings.Index(text, "Lee Fixture") > strings.Index(text, "house bylines") {
		t.Errorf("About names the Reviewers below the house bylines: %q", text)
	}
	links := ownerSectionLinks(t, out)
	for _, r := range fixtureReviewers {
		for _, u := range r.SameAs {
			if _, ok := links[u]; !ok {
				t.Errorf("About's owner section does not link %s's profile %s: %v", r.Name, u, links)
			}
		}
	}
	requireEveryHouseBylineDisclosed(t, out)
}

func TestReviewersOnPages_WithNoneAboutNamesNoReviewer(t *testing.T) {
	out := reviewedPagesBuild(t, nil)

	text := ownerSectionText(t, out)
	if !strings.Contains(text, "HastCode is run by one person, Kim Fixture, who researches, verifies and edits every piece") {
		t.Errorf("About's owner section = %q, want today's wording", text)
	}
	if strings.Contains(strings.ToLower(text), "reviewer") {
		t.Errorf("About's owner section mentions Reviewers while none is configured: %q", text)
	}
	requireEveryHouseBylineDisclosed(t, out)
}

// pageText is a page's meta description and its article's text,
// whitespace collapsed: what the page itself says, without the site's
// navigation.
func pageText(t *testing.T, out, url string) string {
	t.Helper()
	doc := buildtest.Page(t, out, url)
	text := doc.Find(`meta[name="description"]`).AttrOr("content", "") + " " + doc.Find("main article").Text()
	return strings.Join(strings.Fields(text), " ")
}

// oneVerifier are the phrases that say one person verifies every piece:
// true while no Reviewer is configured, false from the day one is.
var oneVerifier = map[string][]string{
	"/about/": {
		"researched, verified and edited by one person",
		"every piece is researched, verified and edited by the Author before it is published",
	},
	"/editorial-policy/": {
		"One person, the Author, verifies every piece.",
		"as many pieces as the Author can verify this way",
	},
}

func TestReviewersOnPages_WithReviewersNeitherPageSaysOnePersonVerifies(t *testing.T) {
	out := reviewedPagesBuild(t, fixtureReviewers)

	for url, phrases := range oneVerifier {
		text := pageText(t, out, url)
		for _, p := range phrases {
			if strings.Contains(text, p) {
				t.Errorf("%s still says %q while Reviewers are configured", url, p)
			}
		}
		if !strings.Contains(text, "Reviewer") {
			t.Errorf("%s does not say Reviewers verify:\n%s", url, text)
		}
		requireNoTeamOrMachineClaim(t, url, text)
	}
	policy := pageText(t, out, "/editorial-policy/")
	for _, want := range []string{
		"Named Reviewers verify every piece before it is published.",
		"The Author then decides whether the piece is published",
		"as many pieces as the Reviewers can verify this way",
	} {
		if !strings.Contains(policy, want) {
			t.Errorf("the Editorial Policy does not say %q:\n%s", want, policy)
		}
	}
	// The Reviewers are named in About's owner section, where the Verified
	// by line links too.
	link := buildtest.Page(t, out, "/editorial-policy/").Find(`a[href="/about/` + ownerSection + `"]`).FilterFunction(func(_ int, a *goquery.Selection) bool {
		return a.Text() == "About page"
	})
	if link.Length() != 1 {
		t.Errorf("the Editorial Policy's \"About page\" links About's owner section %d times, want once", link.Length())
	}
	about := pageText(t, out, "/about/")
	for _, want := range []string{
		"every piece is verified claim by claim by one of the Reviewers named above",
		"checked claim by claim by named Reviewers",
	} {
		if !strings.Contains(about, want) {
			t.Errorf("About does not say %q:\n%s", want, about)
		}
	}
}

func TestReviewersOnPages_WithNoneBothPagesSayWhatTheySayToday(t *testing.T) {
	out := reviewedPagesBuild(t, nil)

	for url, phrases := range oneVerifier {
		text := pageText(t, out, url)
		for _, p := range phrases {
			if !strings.Contains(text, p) {
				t.Errorf("%s no longer says %q with no Reviewer configured", url, p)
			}
		}
		if strings.Contains(text, "Reviewer") {
			t.Errorf("%s mentions Reviewers while none is configured", url)
		}
	}
}

// requireNoTeamOrMachineClaim fails when text claims a team or a newsroom
// (one person runs HastCode), or says or denies how drafts are made
// (ADR-0014: no AI note, and no human-only claim either).
func requireNoTeamOrMachineClaim(t *testing.T, url, text string) {
	t.Helper()
	if m := teamClaim.FindString(text); m != "" {
		t.Errorf("%s claims a team: %q", url, m)
	}
	if m := humanOnlyClaim.FindString(text); m != "" {
		t.Errorf("%s claims the work is human-only: %q", url, m)
	}
	if m := machineWord.FindString(text); m != "" {
		t.Errorf("%s says how drafts are made: %q", url, m)
	}
}

var (
	teamClaim = regexp.MustCompile(`(?i)\b(?:team|newsroom|staff|journalists?|editors|years of experience)\b`)
	// "AI" but not the AI/ML Systems Vertical that About lists.
	machineWord = regexp.MustCompile(`(?i)\bAI(?:$|[^/\w])|\b(?:artificial intelligence|LLM|language model|generated|drafted|automated|machine)\b`)
)

// oneVerifierProfile is the sentence the nine older byline profiles carry
// (ticket 10 leaves them as they are, as live pages, unless the Author
// says otherwise), and every byline profile carries while no Reviewer is
// listed.
const oneVerifierProfile = "Pieces published under this name are researched, verified and edited by the one person behind HastCode, who is accountable for them."

// profileText is a byline profile's card text, whitespace collapsed.
func profileText(t *testing.T, out, slug string) string {
	t.Helper()
	return strings.Join(strings.Fields(buildtest.Page(t, out, "/authors/"+slug+"/").Find("main .h-card").Text()), " ")
}

func TestReviewersOnPages_WithNoneNoBylineProfileNamesReviewers(t *testing.T) {
	out := reviewedPagesBuild(t, nil)

	for _, b := range allHouseBylines() {
		text := profileText(t, out, b.slug)
		if strings.Contains(text, "Reviewer") {
			t.Errorf("%s's profile names Reviewers while none is listed: %q", b.name, text)
		}
		if !strings.Contains(text, oneVerifierProfile) {
			t.Errorf("%s's profile = %q, want it to say %q", b.name, text, oneVerifierProfile)
		}
	}
}

func TestReviewersOnPages_WithReviewersTheOlderProfilesAreUnchanged(t *testing.T) {
	out := reviewedPagesBuild(t, fixtureReviewers)

	for _, b := range allHouseBylines() {
		text := profileText(t, out, b.slug)
		if isBeatByline(b.slug) {
			if !strings.Contains(text, "verified by named Reviewers") {
				t.Errorf("%s's profile = %q, want it to say named Reviewers verify", b.name, text)
			}
			continue
		}
		if !strings.Contains(text, oneVerifierProfile) {
			t.Errorf("%s's profile = %q, want it unchanged, saying %q", b.name, text, oneVerifierProfile)
		}
	}
}

// isBeatByline reports whether slug is one of the five Bulletin bylines,
// whose profiles are written for the day Reviewers exist.
func isBeatByline(slug string) bool {
	for _, bb := range beatBylines {
		if bb.byline.slug == slug {
			return true
		}
	}
	return false
}
