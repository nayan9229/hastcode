package builder_test

import (
	"strings"
	"testing"

	"hastcode.com/site/internal/buildtest"
)

// The editorial desk (ADR-0022): with site.yaml's editorial_desk set, every
// verified Piece is "Verified by" the desk, an Organization, never a person,
// whatever owner_name, reviewers or a Piece's reviewer: say.

const deskName = "HastCode Editorial"

func TestEditorialDesk_EveryVerifiedPieceIsVerifiedByTheDeskLinkingTheEditorialPolicy(t *testing.T) {
	for name, reviewers := range map[string]bool{"no Reviewers listed": false, "Reviewers still listed": true} {
		t.Run(name, func(t *testing.T) {
			tree, cfg := reviewedTree("sam-fixture")
			cfg.EditorialDesk, cfg.OwnerName, cfg.OwnerSameAs = deskName, "", nil
			if !reviewers {
				cfg.Reviewers = nil
			}
			out := buildtest.MustBuild(t, cfg, tree)

			for _, p := range verifiedPieces {
				line := buildtest.Page(t, out, p.page).Find("article.h-entry header .verified-by")
				want := "Verified by " + deskName + " on " + p.day
				if got := strings.Join(strings.Fields(line.Text()), " "); got != want {
					t.Errorf("%s's verifier line = %q, want %q", p.kind, got, want)
				}
				if href := line.Find("a").AttrOr("href", ""); href != "/editorial-policy/" {
					t.Errorf("%s's verifier link = %q, want the Editorial Policy", p.kind, href)
				}
				if twin := readStatic(t, out, p.twin); !strings.Contains(twin, "\n"+want+"\n") {
					t.Errorf("%s's twin lacks %q:\n%s", p.kind, want, twin)
				}
			}
		})
	}
}

func TestEditorialDesk_AVerifiedPiecesJSONLDNamesTheDeskAsReviewedByOrganization(t *testing.T) {
	tree, cfg := reviewedTree("")
	cfg.EditorialDesk, cfg.Reviewers = deskName, nil
	out := buildtest.MustBuild(t, cfg, tree)

	for _, p := range verifiedPieces {
		reviewer, _ := articleJSONLD(t, out, p.page)["reviewedBy"].(map[string]any)
		if reviewer["@type"] != "Organization" || reviewer["name"] != deskName {
			t.Errorf("%s's reviewedBy = %#v, want the Organization %s", p.kind, reviewer, deskName)
		}
		if url, _ := reviewer["url"].(string); !strings.HasSuffix(url, "/editorial-policy/") {
			t.Errorf("%s's reviewedBy url = %q, want the Editorial Policy", p.kind, url)
		}
		if _, ok := reviewer["sameAs"]; ok {
			t.Errorf("%s's reviewedBy has sameAs %#v; the desk has no personal profiles", p.kind, reviewer["sameAs"])
		}
	}
}

// With the desk set, Bulletins need no owner_name, and a Piece's reviewer:
// id need not be listed: the desk is who the site names.
func TestEditorialDesk_NeedsNoOwnerNameAndIgnoresUnlistedReviewerIDs(t *testing.T) {
	tree, cfg := reviewedTree("sam-fixture")
	cfg.EditorialDesk, cfg.OwnerName, cfg.OwnerSameAs, cfg.Reviewers = deskName, "", nil, nil
	_, res := buildtest.Build(t, cfg, tree)

	if len(res.Errors) != 0 {
		t.Fatalf("build failed:\n%s", res)
	}
	for _, rule := range []string{"owner-name", "reviewer-unknown"} {
		buildtest.RequireNoProblemRule(t, res, "", rule)
	}
}
