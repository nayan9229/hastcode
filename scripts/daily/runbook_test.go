package daily

// The Author's runbook (docs/author-runbook.md) is copy-paste: every
// command it names must exist as written. Each one is checked without
// running it: a make target with `make -n` (prints the recipe, runs
// nothing) and the values it passes, a `go run ./cmd/...` command's flags
// against its -h, a scripts/ file on disk. No Intake, no Claude session,
// no release, no network.

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const (
	runbook = "docs/author-runbook.md"
	// bulletinsSection is the runbook's Bulletins heading, which README
	// links from its Bulletins documentation.
	bulletinsSection = "## 7. Bulletins: turning them on and running them"
)

// repoRoot is the repository root (this package is scripts/daily).
func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func readRepo(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot(t), filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// section returns the text under heading, up to the next heading of the
// same level.
func section(t *testing.T, doc, heading string) string {
	t.Helper()
	_, rest, ok := strings.Cut(doc, "\n"+heading+"\n")
	if !ok {
		t.Fatalf("%s has no %q heading", runbook, heading)
	}
	level := heading[:strings.Index(heading, " ")+1]
	if i := strings.Index(rest, "\n"+level); i >= 0 {
		rest = rest[:i]
	}
	return rest
}

var (
	fence = regexp.MustCompile("(?s)```sh\n(.*?)```")
	// Any fenced block, ```text ones too: none of it is prose.
	anyFence = regexp.MustCompile("(?s)```[a-z]*\n.*?```")
	// An inline code span may wrap onto the next line, never past a blank one.
	inlineCode = regexp.MustCompile("`([^`]+)`")
	// A command the runbook names inline starts with one of these.
	commandStart = regexp.MustCompile(`^(make |make$|go run |scripts/)`)
)

// runbookCommands lists every command in text: each line of a ```sh block
// and every inline code span that starts like a command, split into
// commands at &&, ||, | and ; and without # comments.
func runbookCommands(text string) []string {
	var lines []string
	for _, m := range fence.FindAllStringSubmatch(text, -1) {
		lines = append(lines, strings.Split(m[1], "\n")...)
	}
	prose := anyFence.ReplaceAllString(text, "")
	for _, m := range inlineCode.FindAllStringSubmatch(prose, -1) {
		if span := strings.ReplaceAll(m[1], "\n", " "); !strings.Contains(m[1], "\n\n") && commandStart.MatchString(span) {
			lines = append(lines, span)
		}
	}
	var cmds []string
	for _, line := range lines {
		cmds = append(cmds, commandsIn(line)...)
	}
	return cmds
}

// commandsIn splits one shell line into its commands at &&, ||, | and ;
// outside quotes, and drops a # comment.
func commandsIn(line string) []string {
	var out []string
	var cur strings.Builder
	flush := func() {
		if c := strings.TrimSpace(cur.String()); c != "" {
			out = append(out, c)
		}
		cur.Reset()
	}
	rs := []rune(line)
	var quote rune
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			}
			cur.WriteRune(r)
		case r == '"' || r == '\'':
			quote = r
			cur.WriteRune(r)
		case r == '#' && (i == 0 || rs[i-1] == ' '):
			i = len(rs)
		case r == ';' || r == '|' || r == '&' && i+1 < len(rs) && rs[i+1] == '&':
			flush()
			if i+1 < len(rs) && rs[i+1] == r {
				i++
			}
		default:
			cur.WriteRune(r)
		}
	}
	flush()
	return out
}

// words splits a command line as the shell would for these simple cases:
// on spaces, keeping "…" and '…' together and dropping the quotes.
func words(line string) []string {
	var out []string
	var cur strings.Builder
	var quote rune
	in := false
	for _, r := range line {
		switch {
		case quote != 0 && r == quote:
			quote = 0
		case quote != 0:
			cur.WriteRune(r)
		case r == '"' || r == '\'':
			quote, in = r, true
		case r == ' ' || r == '\t':
			if in {
				out = append(out, cur.String())
				cur.Reset()
				in = false
			}
		default:
			cur.WriteRune(r)
			in = true
		}
	}
	if in {
		out = append(out, cur.String())
	}
	kept := out[:0]
	for _, w := range out {
		if !redirect.MatchString(w) { // 2>&1, >file: the shell's, not the command's
			kept = append(kept, w)
		}
	}
	return kept
}

var (
	assignment = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*=`)
	redirect   = regexp.MustCompile(`^[0-9]*[<>]`)
)

// checkMake runs `make -n` (print the recipe, run nothing) for a make
// command: the target must exist, and each VAR=value it sets must reach
// the recipe: "value" quoted, as most targets pass their variables, or
// "$VAR", as `make lead` passes LINK= and TITLE= from the environment so
// that untrusted text never becomes recipe text.
func checkMake(t *testing.T, root, line string, w []string) {
	t.Helper()
	args := []string{"-n", "-C", root}
	values := map[string]string{}
	for _, a := range w[1:] {
		if strings.HasPrefix(a, "-") {
			continue // make's own flags, such as -s
		}
		if assignment.MatchString(a) {
			if name, v, _ := strings.Cut(a, "="); v != "" {
				values[name] = v
			}
		}
		args = append(args, a)
	}
	out, err := exec.Command("make", args...).CombinedOutput()
	if err != nil {
		t.Errorf("%s names `%s`, but `make %s` fails: %v\n%s", runbook, line, strings.Join(args, " "), err, out)
		return
	}
	for name, v := range values {
		if !strings.Contains(string(out), `"`+v+`"`) && !strings.Contains(string(out), `"$`+name+`"`) {
			t.Errorf("%s names `%s`, but the recipe never gets %q:\n%s", runbook, line, v, out)
		}
	}
}

var flagLine = regexp.MustCompile(`(?m)^\s+-([a-z0-9-]+)`)

// checkGoRun runs the command's package with -h and checks that each flag
// the runbook passes is listed.
func checkGoRun(t *testing.T, root, line string, w []string) {
	t.Helper()
	if len(w) < 3 || !strings.HasPrefix(w[2], "./cmd/") {
		t.Errorf("%s names `%s`: not a go run ./cmd/... command", runbook, line)
		return
	}
	cmd := exec.Command("go", "run", w[2], "-h")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Errorf("%s names `%s`, but `go run %s -h` fails: %v\n%s", runbook, line, w[2], err, out)
		return
	}
	known := map[string]bool{}
	for _, m := range flagLine.FindAllStringSubmatch(string(out), -1) {
		known[m[1]] = true
	}
	for _, a := range w[3:] {
		if !strings.HasPrefix(a, "-") {
			continue // a flag's value
		}
		name, _, _ := strings.Cut(strings.TrimLeft(a, "-"), "=")
		if !known[name] {
			t.Errorf("%s names `%s`, but %s has no -%s flag:\n%s", runbook, line, w[2], name, out)
		}
	}
}

// checkScript checks that a scripts/ command is an executable file.
func checkScript(t *testing.T, root, line, path string) {
	t.Helper()
	fi, err := os.Stat(filepath.Join(root, filepath.FromSlash(path)))
	if err != nil {
		t.Errorf("%s names `%s`, but %s does not exist", runbook, line, path)
		return
	}
	if fi.Mode()&0o111 == 0 {
		t.Errorf("%s names `%s`, but %s is not executable", runbook, line, path)
	}
}

// Every make target, go run ./cmd/... flag and scripts/ file the runbook
// names exists as written.
func TestRunbook_EveryCommandItNamesExists(t *testing.T) {
	for _, tool := range []string{"make", "go"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Fatalf("%s is not on PATH", tool)
		}
	}
	root := repoRoot(t)
	cmds := runbookCommands(readRepo(t, runbook))
	seen := map[string]bool{}
	checked := 0
	for _, line := range cmds {
		if seen[line] {
			continue
		}
		seen[line] = true
		w := words(line)
		for len(w) > 0 && assignment.MatchString(w[0]) {
			w = w[1:] // PORT=3001 make dev: the environment, then the command
		}
		if len(w) == 0 {
			continue
		}
		switch {
		case w[0] == "make":
			checkMake(t, root, line, w)
		case w[0] == "go" && len(w) > 1 && w[1] == "run":
			checkGoRun(t, root, line, w)
		case strings.HasPrefix(w[0], "scripts/"):
			checkScript(t, root, line, w[0])
		default:
			continue // git, gh, curl, open, grep: not ours
		}
		checked++
	}
	if checked == 0 {
		t.Fatalf("found no make, go run or scripts/ command in %s", runbook)
	}
	t.Logf("checked %d commands in %s", checked, runbook)
}

// The Bulletins section names the commands the Author runs for Bulletins:
// today's allowance, Phase 0's minutes, the release dry run, and the
// weekly Gap Day look-back.
func TestRunbook_BulletinsSectionGivesItsCommands(t *testing.T) {
	text := section(t, readRepo(t, runbook), bulletinsSection)
	cmds := strings.Join(runbookCommands(text), "\n")
	for _, want := range []string{
		"go run ./cmd/release -bulletin-allowance",
		"make minutes",
		"make release DRY=1",
		"go run ./cmd/release -gaps -lookback 7",
	} {
		if !strings.Contains(cmds, want) {
			t.Errorf("%s %q does not give `%s`", runbook, bulletinsSection, want)
		}
	}
}

// README's Bulletins documentation links the runbook's Bulletins section
// by its heading.
func TestREADME_LinksTheRunbooksBulletinsSection(t *testing.T) {
	readme := readRepo(t, "README.md")
	title := strings.TrimPrefix(bulletinsSection, "## ")
	var para strings.Builder
	sc := bufio.NewScanner(strings.NewReader(readme))
	for sc.Scan() {
		if para.Len() == 0 && !strings.HasPrefix(sc.Text(), "**The Bulletins switch.**") {
			continue
		}
		if strings.TrimSpace(sc.Text()) == "" {
			break
		}
		para.WriteString(sc.Text() + " ")
	}
	if p := para.String(); !strings.Contains(p, runbook) || !strings.Contains(p, title) {
		t.Errorf("README \"The Bulletins switch\" paragraph does not link %s %q", runbook, title)
	}
	section(t, readRepo(t, runbook), bulletinsSection)
}
