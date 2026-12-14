package daily

// The Author's release step (ADR-0012, ADR-0021): scripts/release.sh runs
// cmd/release, the production build, then commits, naming who verified
// the Pieces. These tests run the script on a scratch repo with cmd/release
// and make stood in for: the stand-in release edits one draft and prints
// the line cmd/release prints for it. No build, no network.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// runReleaseScript runs scripts/release.sh in a scratch repo whose
// stand-in cmd/release releases one Brief, naming reviewerName (none when
// ""), and returns the release commit's subject.
func runReleaseScript(t *testing.T, reviewerName string, env ...string) string {
	t.Helper()
	root := t.TempDir()
	copyInto(t, filepath.Join(root, "scripts"), filepath.Join("..", "release.sh"), 0o755)
	writeFile(t, filepath.Join(root, "content", "briefs", "acme-queue-outage.md"), "---\ndraft: true\n---\n\nBody.\n", 0o644)
	git := gitInit(t, root)

	stubs := filepath.Join(root, "stubs")
	// cmd/release prints one tab-separated line per Piece: "released",
	// the path, the Publication Day, the verified day, the title and, with
	// a Reviewer, their name (cmd/release/main.go).
	writeFile(t, filepath.Join(stubs, "go"), `#!/usr/bin/env bash
[ "$1 $2" = "run ./cmd/release" ] || { echo "stand-in go: unexpected go $*" >&2; exit 9; }
printf 'verified: 2026-12-15\n' >>content/briefs/acme-queue-outage.md
line=$(printf 'released\tbriefs/acme-queue-outage.md\t2026-12-15\t2026-12-15\tAcme queue outage')
[ -z "$STUB_REVIEWER_NAME" ] || line="$line"$(printf '\t%s' "$STUB_REVIEWER_NAME")
printf '%s\n' "$line"
`, 0o755)
	writeFile(t, filepath.Join(stubs, "make"), `#!/usr/bin/env bash
[ "$*" = "-s build" ] || { echo "stand-in make: unexpected make $*" >&2; exit 9; }
`, 0o755)

	cmd := exec.Command("bash", filepath.Join(root, "scripts", "release.sh"))
	cmd.Dir = root
	cmd.Env = append(append(withoutGitVariables(os.Environ()), gitIdentity...),
		append([]string{"PATH=" + stubs + string(os.PathListSeparator) + os.Getenv("PATH"),
			"STUB_REVIEWER_NAME=" + reviewerName, "FILES=", "DRY=", "REVIEWER="}, env...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("scripts/release.sh: %v\n%s", err, out)
	}
	return strings.TrimSpace(git("log", "-1", "--format=%s"))
}

func TestReleaseScript_TheCommitNamesTheReviewerWhoVerified(t *testing.T) {
	subject := runReleaseScript(t, "Pat Example", "REVIEWER=pat-example")
	if !strings.HasPrefix(subject, "Release ") || !strings.HasSuffix(subject, ": Acme queue outage, verified by Pat Example") {
		t.Errorf("commit subject = %q, want the title and \"verified by Pat Example\"", subject)
	}
}

func TestReleaseScript_WithNoReviewerTheCommitSaysTheAuthorVerified(t *testing.T) {
	subject := runReleaseScript(t, "")
	if !strings.HasSuffix(subject, ": Acme queue outage, verified by the Author") {
		t.Errorf("commit subject = %q, want \"verified by the Author\"", subject)
	}
}
