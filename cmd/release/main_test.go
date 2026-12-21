package main_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The release command run over fixture content (the release seam, spec
// "Testing Decisions"): its flags, what it prints and its exit codes. Its
// Reviewers are fixtures; site.yaml ships none (ticket 11 adds them).

var releaseBin string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "release-cmd")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	releaseBin = filepath.Join(dir, "release")
	if out, err := exec.Command("go", "build", "-o", releaseBin, ".").CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "go build cmd/release: %v\n%s", err, out)
		os.Exit(1)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

const siteYAML = "site_url: https://hastcode.test\nverticals: [{slug: distributed-systems, name: Distributed Systems, order: 1}]\n"

// fixtureReviewers are two Reviewers as site.yaml lists them.
const fixtureReviewers = `reviewers:
  - id: pat-example
    name: Pat Example
    same_as: [https://github.com/pat-example]
  - id: sam-fixture
    name: Sam Fixture
    same_as: [https://github.com/sam-fixture]
`

// tree writes a content directory with one draft Brief and one draft
// Explainer, and a site.yaml with the given extra lines, and returns the
// content directory and the site.yaml path.
func tree(t *testing.T, extra string) (content, site string) {
	t.Helper()
	root := t.TempDir()
	content = filepath.Join(root, "content")
	for rel, fm := range map[string]string{
		"briefs/b.md": "title: \"Brief B\"\npublished: \"2026-11-15T06:00:00+05:30\"\nauthor: selin-ardent\n",
		"explainers/distributed-systems/e.md": "title: \"Explainer E\"\nkind: concept\npublished: \"2026-11-15T07:00:00+05:30\"\nauthor: idris-calloway\n" +
			"reviewed: \"2026-11-15T07:00:00+05:30\"\n",
	} {
		p := filepath.Join(content, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("---\n"+fm+"draft: true\n---\n\nBody.\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	site = filepath.Join(root, "site.yaml")
	if err := os.WriteFile(site, []byte(siteYAML+extra), 0o644); err != nil {
		t.Fatal(err)
	}
	return content, site
}

// run runs the release command at a fixed clock and returns its stdout,
// stderr and exit code.
func run(t *testing.T, content, site string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	args = append([]string{"-content", content, "-site", site, "-now", "2026-11-15T10:00:00+05:30"}, args...)
	cmd := exec.Command(releaseBin, args...)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return out.String(), errOut.String(), exit.ExitCode()
	}
	if err != nil {
		t.Fatal(err)
	}
	return out.String(), errOut.String(), 0
}

// files is every file under dir with its contents.
func files(t *testing.T, dir string) map[string]string {
	t.Helper()
	got := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		got[path] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestReleaseCommand_TheDryRunPrintsTheReviewerOnEveryPiece(t *testing.T) {
	content, site := tree(t, fixtureReviewers)
	before := files(t, content)

	out, errOut, code := run(t, content, site, "-dry", "-reviewer", "sam-fixture")
	if code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errOut)
	}
	want := "release\tbriefs/b.md\t2026-11-15\t2026-11-15\tBrief B\tSam Fixture\n" +
		"release\texplainers/distributed-systems/e.md\t2026-11-15\t2026-11-15\tExplainer E\tSam Fixture\n"
	if out != want {
		t.Errorf("dry run printed:\n%s\nwant:\n%s", out, want)
	}
	if after := files(t, content); !reflect.DeepEqual(after, before) {
		t.Error("the dry run changed the content tree")
	}
}

func TestReleaseCommand_WritesTheReviewerOnEveryPieceItReleases(t *testing.T) {
	content, site := tree(t, fixtureReviewers)

	out, errOut, code := run(t, content, site, "-reviewer", "pat-example")
	if code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errOut)
	}
	if n := strings.Count(out, "released\t"); n != 2 || strings.Count(out, "\tPat Example\n") != 2 {
		t.Errorf("printed:\n%s\nwant two released lines naming Pat Example", out)
	}
	for path, data := range files(t, content) {
		if !strings.Contains(data, "verified: 2026-11-15\nreviewer: pat-example\n") {
			t.Errorf("%s lacks the Reviewer beside verified:\n%s", path, data)
		}
	}
}

func TestReleaseCommand_AnUnknownReviewerIsRefusedBeforeAnyFileChanges(t *testing.T) {
	for name, extra := range map[string]string{"Reviewers configured": fixtureReviewers, "none configured": ""} {
		t.Run(name, func(t *testing.T) {
			content, site := tree(t, extra)
			before := files(t, content)

			out, errOut, code := run(t, content, site, "-reviewer", "kim")
			if code != 2 || !strings.Contains(errOut, `"kim"`) || out != "" {
				t.Errorf("exit %d, stdout %q, stderr %q; want exit 2 naming \"kim\", nothing on stdout", code, out, errOut)
			}
			if after := files(t, content); !reflect.DeepEqual(after, before) {
				t.Error("a refused Release changed the content tree")
			}
		})
	}
}

func TestReleaseCommand_OnceAReviewerIsConfiguredAReleaseWithoutOneIsRefusedWithTheUsage(t *testing.T) {
	content, site := tree(t, fixtureReviewers)
	before := files(t, content)

	for _, args := range [][]string{nil, {"-dry"}} {
		out, errOut, code := run(t, content, site, args...)
		if code != 2 || out != "" {
			t.Errorf("%v: exit %d, stdout %q; want exit 2 and nothing on stdout", args, code, out)
		}
		for _, want := range []string{"pat-example, sam-fixture", "-reviewer"} {
			if !strings.Contains(errOut, want) {
				t.Errorf("%v: stderr lacks %q (the choices and the usage):\n%s", args, want, errOut)
			}
		}
	}
	if after := files(t, content); !reflect.DeepEqual(after, before) {
		t.Error("a refused Release changed the content tree")
	}
}

func TestReleaseCommand_WithNoReviewersConfiguredAReleaseIsAsBefore(t *testing.T) {
	content, site := tree(t, "")

	out, errOut, code := run(t, content, site)
	if code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errOut)
	}
	want := "released\tbriefs/b.md\t2026-11-15\t2026-11-15\tBrief B\n" +
		"released\texplainers/distributed-systems/e.md\t2026-11-15\t2026-11-15\tExplainer E\n"
	if out != want {
		t.Errorf("printed:\n%s\nwant:\n%s", out, want)
	}
	for path, data := range files(t, content) {
		if strings.Contains(data, "reviewer") || !strings.Contains(data, "verified: 2026-11-15\n") {
			t.Errorf("%s, released with no Reviewers configured:\n%s", path, data)
		}
	}
}

// fillDay writes two live Explainers on 2026-11-15, the cap, so the
// tree's draft Explainer has no slot on its own day.
func fillDay(t *testing.T, content string) {
	t.Helper()
	for _, slug := range []string{"live-a", "live-b"} {
		p := filepath.Join(content, "explainers", "distributed-systems", slug+".md")
		fm := "title: \"Live\"\nkind: concept\npublished: \"2026-11-15T05:00:00+05:30\"\nauthor: idris-calloway\nreviewed: \"2026-11-15T05:00:00+05:30\"\n"
		if err := os.WriteFile(p, []byte("---\n"+fm+"---\n\nBody.\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// A release of every draft moves a held Explainer to an open day first
// (ADR-0023): the dry run prints the move, then the release it makes room
// for, and writes nothing.
func TestReleaseCommand_DryRunPrintsMovesAndWritesNothing(t *testing.T) {
	content, site := tree(t, "")
	fillDay(t, content)
	before := files(t, content)

	out, errOut, code := run(t, content, site, "-dry")
	if code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errOut)
	}
	want := "move\texplainers/distributed-systems/e.md\t2026-11-15\t2026-11-14\n" +
		"release\tbriefs/b.md\t2026-11-15\t2026-11-15\tBrief B\n" +
		"release\texplainers/distributed-systems/e.md\t2026-11-14\t2026-11-15\tExplainer E\n"
	if out != want {
		t.Errorf("dry run printed:\n%s\nwant:\n%s", out, want)
	}
	if after := files(t, content); !reflect.DeepEqual(after, before) {
		t.Error("the dry run changed the content tree")
	}
}

func TestReleaseCommand_MovesAHeldExplainerAndReleasesIt(t *testing.T) {
	content, site := tree(t, "")
	fillDay(t, content)

	out, errOut, code := run(t, content, site)
	if code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errOut)
	}
	if !strings.HasPrefix(out, "moved\texplainers/distributed-systems/e.md\t2026-11-15\t2026-11-14\n") {
		t.Errorf("release printed:\n%s\nwant a moved line first", out)
	}
	got, err := os.ReadFile(filepath.Join(content, "explainers", "distributed-systems", "e.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "published: \"2026-11-14T07:00:00+05:30\"") || strings.Contains(string(got), "draft: true") {
		t.Errorf("e.md not moved to 2026-11-14 and released:\n%s", got)
	}
}
