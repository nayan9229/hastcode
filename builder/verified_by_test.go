package builder_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"hastcode.com/site/builder"
	"hastcode.com/site/internal/buildtest"
)

// The verifier (ADR-0019, spec "Verifier"): a verified Piece names the
// Author, site.yaml's owner_name, as the person who checked it, linking
// About's owner section; its JSON-LD names them as reviewedBy, a Person
// with owner_same_as as sameAs. Only with owner_name set and only where
// `verified:` is.

// ownerLinks are the fixture owner's public profiles (owner_same_as).
var ownerLinks = []string{"https://github.com/pat-example", "https://www.linkedin.com/in/pat-example/"}

// verifiedPieces are an Explainer, a Brief and a Bulletin, each verified
// and live, with the page and twin each is written at and the day its
// verifier line names.
var verifiedPieces = []struct{ kind, page, twin, day string }{
	{"Explainer", "/distributed-systems/raft-leader-election/", "/distributed-systems/raft-leader-election.md", "15 October 2026"},
	{"Brief", "/briefs/etcd-raft-rewrite/", "/briefs/etcd-raft-rewrite.md", "20 October 2026"},
	{"Bulletin", bulletinURL, "/bulletins/go-net-http-request-smuggling.md", "24 November 2026"},
}

// verifiedTree builds verifiedPieces with verified dates set (verified
// says whether they are) under a config with the owner and their links.
func verifiedTree(verified bool) (buildtest.Tree, builder.Config) {
	e, b := buildtest.ValidExplainer(), buildtest.ValidBrief()
	u, cfg := liveBulletin()
	cfg.BulletinsEnabled = true
	cfg.OwnerSameAs = ownerLinks
	if verified {
		e.Verified, b.Verified = "2026-10-15", "2026-10-20"
	} else {
		// A Piece without `verified:` can still be live in a Preview.
		u.Verified = ""
		cfg.Mode = builder.Preview
	}
	return buildtest.NewTree().WithExplainer(e).WithBrief(b).WithBulletin(u), cfg
}

func TestVerifiedBy_AVerifiedPieceNamesTheOwnerLinkingAboutsOwnerSection(t *testing.T) {
	tree, cfg := verifiedTree(true)
	out, res := buildtest.Build(t, cfg, tree)
	if len(res.Errors) != 0 {
		t.Fatalf("build failed:\n%s", res)
	}

	for _, p := range verifiedPieces {
		line := buildtest.Page(t, out, p.page).Find("article.h-entry header .verified-by")
		want := "Verified by " + buildtest.OwnerName + " on " + p.day
		if got := strings.Join(strings.Fields(line.Text()), " "); got != want {
			t.Errorf("%s's verifier line = %q, want %q", p.kind, got, want)
		}
		if a := line.Find("a"); a.Text() != buildtest.OwnerName || a.AttrOr("href", "") != "/about/#who-is-behind-hastcode" {
			t.Errorf("%s's verifier link = %q to %q, want %s to /about/#who-is-behind-hastcode", p.kind, a.Text(), a.AttrOr("href", ""), buildtest.OwnerName)
		}
	}
}

// requireNoVerifier fails when any verifiedPieces page names a verifier,
// in its HTML or its JSON-LD.
func requireNoVerifier(t *testing.T, out string) {
	t.Helper()
	for _, p := range verifiedPieces {
		if text := buildtest.Page(t, out, p.page).Find("body").Text(); strings.Contains(text, "Verified by") {
			t.Errorf("%s says %q", p.kind, "Verified by")
		}
		if r, ok := articleJSONLD(t, out, p.page)["reviewedBy"]; ok {
			t.Errorf("%s has reviewedBy %#v", p.kind, r)
		}
		if twin := readStatic(t, out, p.twin); strings.Contains(twin, "Verified by") {
			t.Errorf("%s's twin says %q", p.kind, "Verified by")
		}
	}
}

func TestVerifiedBy_BlankOwnerNameNamesNoVerifier(t *testing.T) {
	for name, owner := range map[string]string{"blank": "", "only spaces": "  "} {
		t.Run(name, func(t *testing.T) {
			tree, cfg := verifiedTree(true)
			cfg.OwnerName = owner
			cfg.BulletinsEnabled = false // a blank name fails Production with Bulletins on (owner-name)
			cfg.Mode = builder.Preview

			requireNoVerifier(t, buildtest.MustBuild(t, cfg, tree))
		})
	}
}

func TestVerifiedBy_APieceWithoutVerifiedNamesNoVerifier(t *testing.T) {
	tree, cfg := verifiedTree(false)

	requireNoVerifier(t, buildtest.MustBuild(t, cfg, tree))
}

func TestVerifiedBy_TheMarkdownTwinCarriesTheSameLine(t *testing.T) {
	tree, cfg := verifiedTree(true)
	out := buildtest.MustBuild(t, cfg, tree)

	for _, p := range verifiedPieces {
		want := "\nVerified by " + buildtest.OwnerName + " on " + p.day + "\n"
		if twin := readStatic(t, out, p.twin); !strings.Contains(twin, want) {
			t.Errorf("%s's twin lacks %q:\n%s", p.kind, strings.TrimSpace(want), twin)
		}
	}
}

func TestOwnerLinks_LoadFromSiteYAMLBesideOwnerName(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "site.yaml")
	yaml := "site_url: https://hastcode.test\nverticals: [{slug: a, name: A, order: 1}]\nowner_name: Kim Fixture\nowner_same_as:\n  - https://github.com/kim-fixture\n"
	if err := os.WriteFile(tmp, []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := builder.LoadConfig(tmp)
	if err != nil || len(cfg.OwnerSameAs) != 1 || cfg.OwnerSameAs[0] != "https://github.com/kim-fixture" {
		t.Errorf("owner_same_as loads as %q (%v), want [https://github.com/kim-fixture]", cfg.OwnerSameAs, err)
	}

	misspelt := strings.Replace(yaml, "owner_same_as", "owner_links", 1)
	if err := os.WriteFile(tmp, []byte(misspelt), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := builder.LoadConfig(tmp); err == nil {
		t.Error("site.yaml with an unknown owner_links key loads; want an error")
	}
}

func TestOwnerLinks_ANonHTTPSOrRelativeLinkFailsTheBuild(t *testing.T) {
	for _, link := range []string{"http://github.com/pat-example", "/about/", "github.com/pat-example", "https://", "https:///path"} {
		t.Run(link, func(t *testing.T) {
			cfg := buildtest.Config()
			cfg.OwnerSameAs = []string{ownerLinks[0], link}

			_, res := buildtest.Build(t, cfg, buildtest.NewTree())

			buildtest.RequireErrorRule(t, res, "", "owner-links", link)
		})
	}
}

// articleJSONLD is a Piece page's Article or NewsArticle block.
func articleJSONLD(t *testing.T, out, page string) map[string]any {
	t.Helper()
	doc := buildtest.Page(t, out, page)
	if a := buildtest.JSONLDOfType(t, doc, "Article"); a != nil {
		return a
	}
	return buildtest.JSONLDOfType(t, doc, "NewsArticle")
}

func TestVerifiedBy_AVerifiedPiecesJSONLDNamesTheOwnerAsReviewedByPerson(t *testing.T) {
	tree, cfg := verifiedTree(true)
	out := buildtest.MustBuild(t, cfg, tree)

	for _, p := range verifiedPieces {
		article := articleJSONLD(t, out, p.page)
		reviewer, _ := article["reviewedBy"].(map[string]any)
		if reviewer["@type"] != "Person" || reviewer["name"] != buildtest.OwnerName {
			t.Errorf("%s's reviewedBy = %#v, want a Person named %s", p.kind, article["reviewedBy"], buildtest.OwnerName)
		}
		sameAs, _ := reviewer["sameAs"].([]any)
		if len(sameAs) != 2 || sameAs[0] != ownerLinks[0] || sameAs[1] != ownerLinks[1] {
			t.Errorf("%s's reviewedBy sameAs = %#v, want %q", p.kind, reviewer["sameAs"], ownerLinks)
		}
	}
}
