package intake_test

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"hastcode.com/site/internal/intake"
)

// The fixture Leads' links (testdata/feeds), for picks by link.
const (
	regionOutageLink = "https://engineering.example.com/posts/region-outage"
	advisoryLink     = "https://security.example.com/advisories/ex-2026-0042"
)

// advisoryPublished is advisoryLead's date, as its feed gives it.
var advisoryPublished = time.Date(2026, 10, 25, 6, 15, 0, 0, time.UTC)

func mustPickLink(t *testing.T, in *intake.Intake, doc intake.LinkLead, opts intake.PickOptions) string {
	t.Helper()
	file, err := in.PickLink(context.Background(), doc, opts)
	if err != nil {
		t.Fatalf("PickLink %+v %+v: %v", doc, opts, err)
	}
	return file
}

// frontmatterLines are the skeleton file's frontmatter lines other than
// comments: what the build and the drafter read.
func frontmatterLines(t *testing.T, file string) []string {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	fm, _, _ := strings.Cut(strings.TrimPrefix(string(data), "---\n"), "\n---\n")
	var lines []string
	for _, line := range strings.Split(fm, "\n") {
		if !strings.HasPrefix(line, "#") {
			lines = append(lines, line)
		}
	}
	return lines
}

// A skeleton from a link is the one a queued Lead of the same kind gets:
// the same frontmatter (byline, dates, Source, draft: true, the
// TODO(author) placeholders) and the same headings, in the same place.
func TestPickLink_WritesTheSkeletonAQueuedLeadOfTheKindGets(t *testing.T) {
	for _, tc := range []struct {
		name  string
		title string
		doc   intake.LinkLead
		opts  intake.PickOptions
	}{
		{"case study", regionOutage,
			intake.LinkLead{Link: regionOutageLink, Title: regionOutage},
			intake.PickOptions{Kind: "case-study", Vertical: "distributed-systems"}},
		{"brief", regionOutage,
			intake.LinkLead{Link: regionOutageLink, Title: regionOutage},
			intake.PickOptions{Kind: "brief", Explainers: []string{"metastable-failures"}}},
		{"bulletin", advisoryLead,
			intake.LinkLead{Link: advisoryLink, Title: advisoryLead, Published: advisoryPublished},
			intake.PickOptions{Kind: "bulletin", Beat: "security"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			queued := newPickIntake(t)
			withExplainer(t, queued, "distributed-systems", "metastable-failures")
			fromQueue := mustPick(t, queued, tc.title, tc.opts)
			byLink := newPickIntakeBeforeAnyRun(t)
			withExplainer(t, byLink, "distributed-systems", "metastable-failures")

			fromLink := mustPickLink(t, byLink, tc.doc, tc.opts)

			want, got := readSkeleton(t, queued, fromQueue), readSkeleton(t, byLink, fromLink)
			if got.Path != want.Path {
				t.Errorf("skeleton at %s, want %s, where the queued Lead's lands", got.Path, want.Path)
			}
			if g, w := frontmatterLines(t, fromLink), frontmatterLines(t, fromQueue); !slices.Equal(g, w) {
				t.Errorf("frontmatter:\n%s\nwant the queued Lead's:\n%s", strings.Join(g, "\n"), strings.Join(w, "\n"))
			}
			if !slices.Equal(got.Headings, want.Headings) {
				t.Errorf("headings %q, want %q", got.Headings, want.Headings)
			}
		})
	}
}

// requireLinkRefused checks that picking doc with opts fails with an error
// containing want and writes nothing: no skeleton, no state.
func requireLinkRefused(t *testing.T, doc intake.LinkLead, opts intake.PickOptions, want string) {
	t.Helper()
	in := newPickIntakeBeforeAnyRun(t)

	_, err := in.PickLink(context.Background(), doc, opts)

	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("PickLink %+v %+v: err = %v, want a refusal containing %q", doc, opts, err, want)
	}
	if files := filesUnder(t, in.ContentDir); len(files) > 0 {
		t.Errorf("a refused pick wrote %q", files)
	}
	if _, err := os.Stat(in.StateDir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a refused pick wrote the state directory (%v)", err)
	}
}

func TestPickLink_KeepsTheRulesOfTheKind(t *testing.T) {
	outage := intake.LinkLead{Link: regionOutageLink, Title: regionOutage}
	advisory := intake.LinkLead{Link: advisoryLink, Title: advisoryLead, Published: advisoryPublished}
	undated := intake.LinkLead{Link: advisoryLink, Title: advisoryLead}
	overThreeDaysOld := intake.LinkLead{Link: advisoryLink, Title: advisoryLead, Published: testNow.Add(-73 * time.Hour)}
	for _, tc := range []struct {
		name string
		doc  intake.LinkLead
		opts intake.PickOptions
		want string
	}{
		{"no kind", outage, intake.PickOptions{Vertical: "distributed-systems"}, "KIND="},
		{"a Brief without Explainers", outage, intake.PickOptions{Kind: "brief"}, "EXPLAINER="},
		{"a Brief naming a missing Explainer", outage, intake.PickOptions{Kind: "brief", Explainers: []string{"metastable-failures"}}, `no Explainer "metastable-failures"`},
		{"an Explainer without a Vertical", outage, intake.PickOptions{Kind: "concept"}, "VERTICAL="},
		{"a Bulletin without a beat", advisory, intake.PickOptions{Kind: "bulletin"}, "BEAT="},
		{"a Bulletin without its document's date", undated, intake.PickOptions{Kind: "bulletin", Beat: "security"}, "PUBLISHED="},
		{"a Bulletin from a document over 72 hours old", overThreeDaysOld, intake.PickOptions{Kind: "bulletin", Beat: "security"}, "at most 3 days (72 hours) old"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requireLinkRefused(t, tc.doc, tc.opts, tc.want)
		})
	}
}

// The link is untrusted text: only an absolute http or https address that
// Markdown and YAML can hold as it is goes into a skeleton.
func TestPickLink_RefusesALinkThatIsNotAnAbsoluteHTTPAddress(t *testing.T) {
	for _, link := range []string{
		"",
		"engineering.example.com/posts/region-outage",
		"/posts/region-outage",
		"ftp://engineering.example.com/posts/region-outage",
		"file:///etc/passwd",
		"javascript:alert(1)",
		"https://",
		"https:///posts/region-outage",
		"https://user:secret@engineering.example.com/posts/region-outage",
		"https://engineering.example.com/posts/region outage",
		"https://engineering.example.com/posts/region-outage\nverified: 2026-10-26",
		"https://engineering.example.com/posts/$(touch pwned)",
		"https://engineering.example.com/posts/`touch pwned`",
		`https://engineering.example.com/posts/"region-outage"`,
		"https://engineering.example.com/posts/region-outage)[x](https://evil.example",
		" https://engineering.example.com/posts/region-outage",
	} {
		t.Run(link, func(t *testing.T) {
			doc := intake.LinkLead{Link: link, Title: regionOutage}
			requireLinkRefused(t, doc, intake.PickOptions{Kind: "case-study", Vertical: "distributed-systems"}, "not an absolute http or https address")
		})
	}
}

// The skeleton's file name comes from the title, as for a queued Lead, or
// from SLUG=; never from the link.
func TestPickLink_NamesTheSkeletonFromTheTitleOrTheSlugNeverTheLink(t *testing.T) {
	traversal := "https://engineering.example.com/../../../outside/region-outage.md"
	for _, tc := range []struct {
		name      string
		doc       intake.LinkLead
		slug      string
		wantPath  string
		wantTitle string
	}{
		{"from the title", intake.LinkLead{Link: traversal, Title: regionOutage}, "",
			"explainers/distributed-systems/how-we-lost-a-region-for-40-minutes.md", regionOutage},
		{"from SLUG=", intake.LinkLead{Link: traversal, Title: regionOutage}, "region-outage",
			"explainers/distributed-systems/region-outage.md", regionOutage},
		{"from SLUG= with no title", intake.LinkLead{Link: traversal}, "region-outage",
			"explainers/distributed-systems/region-outage.md", "TODO(author): the title, on the primary query"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := newPickIntakeBeforeAnyRun(t)

			s := readSkeleton(t, in, mustPickLink(t, in, tc.doc, intake.PickOptions{Kind: "case-study", Vertical: "distributed-systems", Slug: tc.slug}))

			if s.Path != tc.wantPath {
				t.Errorf("skeleton at %s, want %s", s.Path, tc.wantPath)
			}
			if got := s.Frontmatter["title"]; got != tc.wantTitle {
				t.Errorf("title = %#v, want %#v", got, tc.wantTitle)
			}
			if got, want := s.section(t, "Sources"), "]("+traversal+"), engineering.example.com"; !strings.HasSuffix(got, want) {
				t.Errorf("## Sources = %q, want the link with its host as the Source (%q)", got, want)
			}
		})
	}
}

func TestPickLink_RefusesNoTitleAndNoSlugATitleOverLinesOrASlugThatIsNotOne(t *testing.T) {
	opts := intake.PickOptions{Kind: "case-study", Vertical: "distributed-systems"}
	requireLinkRefused(t, intake.LinkLead{Link: regionOutageLink}, opts, "TITLE= or SLUG=")
	requireLinkRefused(t, intake.LinkLead{Link: regionOutageLink, Title: "A title\n## Sources"}, opts, "TITLE= has a control character")
	opts.Slug = "../outside"
	requireLinkRefused(t, intake.LinkLead{Link: regionOutageLink, Title: regionOutage}, opts, `SLUG="../outside" is not a slug`)
}

// sameDocument is regionOutageLink as another page might write it: http,
// www., a trailing slash and a tracking parameter (normaliseLink).
const sameDocument = "http://www.engineering.example.com/posts/region-outage/?utm_source=feed"

// One document becomes at most one Piece: a link that is already an open
// or picked Lead, in any of its forms, is refused with that Lead's ID, and
// nothing is written.
func TestPickLink_RefusesALinkThatIsAlreadyAnOpenOrPickedLead(t *testing.T) {
	caseStudy := intake.PickOptions{Kind: "case-study", Vertical: "distributed-systems"}
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T, in *intake.Intake) (id string)
		want  string
	}{
		{"open in the queue", func(t *testing.T, in *intake.Intake) string {
			return leadID(t, in, regionOutage)
		}, "open"},
		{"picked from the queue", func(t *testing.T, in *intake.Intake) string {
			id := leadID(t, in, regionOutage)
			if _, err := in.Pick(context.Background(), id, intake.PickOptions{}); err != nil {
				t.Fatal(err)
			}
			return id
		}, "picked"},
		{"picked by link", func(t *testing.T, in *intake.Intake) string {
			id := leadID(t, in, regionOutage)
			if err := in.Dismiss(context.Background(), id); err != nil {
				t.Fatal(err)
			}
			mustPickLink(t, in, intake.LinkLead{Link: regionOutageLink, Title: regionOutage}, caseStudy)
			for id, l := range readState(t, in) {
				if l.Decision == "picked" {
					return id
				}
			}
			t.Fatal("no picked Lead after a pick by link")
			return ""
		}, "picked"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := newPickIntake(t)
			id := tc.setup(t, in)
			before := filesUnder(t, in.ContentDir)

			_, err := in.PickLink(context.Background(), intake.LinkLead{Link: sameDocument, Title: "Another title"}, caseStudy)

			if err == nil || !strings.Contains(err.Error(), "already Lead "+id) || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v, want a refusal naming Lead %s, %s", err, id, tc.want)
			}
			if after := filesUnder(t, in.ContentDir); !slices.Equal(after, before) {
				t.Errorf("the refused pick changed the content tree: %q, was %q", after, before)
			}
		})
	}
}

// The link is recorded as picked: a later Intake run that finds the same
// document in a Source's feed does not list it as a new Lead.
func TestPickLink_RecordsTheLinkPickedSoALaterRunDoesNotListIt(t *testing.T) {
	in := newPickIntakeBeforeAnyRun(t)
	mustPickLink(t, in, intake.LinkLead{Link: sameDocument, Title: regionOutage},
		intake.PickOptions{Kind: "case-study", Vertical: "distributed-systems"})

	report := mustRun(t, in)

	if got := titles(readQueue(t, in)); slices.Contains(got, regionOutage) {
		t.Errorf("the run's queue %q lists the document already picked by link", got)
	}
	for _, l := range report.New {
		if l.Title == regionOutage {
			t.Errorf("the run reports the document already picked by link as new: %+v", l)
		}
	}
	if !slices.Contains(titles(readQueue(t, in)), walLead) {
		t.Errorf("the run's queue lost the other Leads: %q", titles(readQueue(t, in)))
	}
}

// failingTransport fails the test on any request.
type failingTransport struct{ t *testing.T }

func (f failingTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	f.t.Errorf("a pick by link requested %s; the link stays text until a drafting run fetches it", r.URL)
	return nil, errors.New("no network in a pick")
}

func TestPickLink_MakesNoNetworkRequest(t *testing.T) {
	in := newPickIntakeBeforeAnyRun(t)
	in.HTTP = &http.Client{Transport: failingTransport{t}}

	mustPickLink(t, in, intake.LinkLead{Link: regionOutageLink, Title: regionOutage},
		intake.PickOptions{Kind: "case-study", Vertical: "distributed-systems"})
}
