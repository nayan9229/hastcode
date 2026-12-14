package builder_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"hastcode.com/site/internal/buildtest"
)

// House Bylines (ADR-0019): one disclosed house name per area, each an
// organization-kind Author whose profile says it is not a real individual.
// These tests build the repository's own profiles (content/authors/), the
// wording Readers get.

type houseByline struct{ slug, name, area string }

var areaBylines = []houseByline{
	{"idris-calloway", "Idris Calloway", "Distributed Systems"},
	{"noor-halvorsen", "Noor Halvorsen", "Databases & Storage"},
	{"callum-rook", "Callum Rook", "APIs & Networking"},
	{"kofi-lindqvist", "Kofi Lindqvist", "Infrastructure & Cloud"},
	{"priya-castellan", "Priya Castellan", "AI/ML Systems"},
	{"lennart-ise", "Lennart Ise", "Languages & Runtimes"},
	{"selin-ardent", "Selin Ardent", "Briefs"},
	{"elio-brandt", "Elio Brandt", "Repo Profiles"},
	{"nadia-okafor", "Nadia Okafor", "security Bulletins"},
	{"tomas-eklund", "Tomas Eklund", "cloud and developer tools Bulletins"},
	{"kenji-hallberg", "Kenji Hallberg", "OS, browsers and runtimes Bulletins"},
	{"anjali-subramanian", "Anjali Subramanian", "AI platforms Bulletins"},
	{"devon-gallagher", "Devon Gallagher", "standards and protocols Bulletins"},
}

// withRepoBylines adds the repository's area and beat byline profiles to
// tree.
func withRepoBylines(t *testing.T, tree buildtest.Tree) buildtest.Tree {
	t.Helper()
	for _, b := range areaBylines {
		data, err := os.ReadFile(filepath.Join(buildtest.RepoRoot(), "content", "authors", b.slug+".md"))
		if err != nil {
			t.Fatalf("house byline %s: %v", b.name, err)
		}
		tree.With("authors/"+b.slug+".md", data)
	}
	return tree
}

func TestHouseBylines_EachProfileDisclosesAHouseNameForItsArea(t *testing.T) {
	out, res := buildtest.Build(t, buildtest.Config(), withRepoBylines(t, buildtest.ValidTree()))
	if len(res.Errors) != 0 {
		t.Fatalf("the house byline profiles failed the build:\n%s", res)
	}
	locs := readSitemap(t, out, "/sitemap.xml").locs()

	for _, b := range areaBylines {
		t.Run(b.slug, func(t *testing.T) {
			u := "/authors/" + b.slug + "/"
			doc := buildtest.Page(t, out, u)
			card := doc.Find("main .h-card")
			text := strings.Join(strings.Fields(card.Text()), " ")
			for _, want := range []string{b.name, b.area, "house byline", "not a real individual"} {
				if !strings.Contains(text, want) {
					t.Errorf("profile = %q, want it to say %q", text, want)
				}
			}
			for _, link := range []string{"/editorial-policy/", "/about/"} {
				if card.Find(`a[href="`+link+`"]`).Length() == 0 {
					t.Errorf("profile does not link %s", link)
				}
			}
			if n := card.Find("img").Length() + card.Find(`a[rel~=me]`).Length(); n != 0 {
				t.Errorf("profile has %d photos or personal links, want none", n)
			}
			if p := buildtest.JSONLDOfType(t, doc, "Person"); p != nil {
				t.Errorf("profile has a Person block %#v, want none", p)
			}
			org := buildtest.JSONLDOfType(t, doc, "Organization")
			if org == nil || org["name"] != b.name || org["sameAs"] != nil || org["image"] != nil {
				t.Errorf("Organization = %#v, want %s with no sameAs or image", org, b.name)
			}
			if !slices.Contains(locs, "https://hastcode.test"+u) {
				t.Errorf("sitemap.xml lacks %s", u)
			}
		})
	}
}

// A new byline has no Pieces on its first day; its profile still builds,
// and lists a Piece once one is credited to it.
func TestHouseBylines_AProfileListsItsPiecesOnceItHasSome(t *testing.T) {
	byIdris := buildtest.ValidExplainer()
	byIdris.Author = "idris-calloway"
	tree := withRepoBylines(t, buildtest.ValidTree().WithExplainer(byIdris))

	out := buildtest.MustBuild(t, buildtest.Config(), tree)

	if got := buildtest.Page(t, out, "/authors/idris-calloway/").Find("main .latest li a").AttrOr("href", ""); got != raftURL {
		t.Errorf("Idris Calloway's latest piece = %q, want %s", got, raftURL)
	}
}

// A house name can never be dressed up as a person: an organization-kind
// Author with a photo or profile links fails the build, naming the file.
func TestHouseBylines_AnOrganizationWithAPhotoOrProfileLinksIsABuildError(t *testing.T) {
	withPhoto := organizationAuthor()
	withPhoto.Photo = "ada.png"
	withPhoto.PhotoImage = buildtest.HeroPNG(400, 400)
	withLinks := organizationAuthor()
	withLinks.SameAs = []string{"https://github.com/ada-example"}

	for name, tc := range map[string]struct {
		author buildtest.Author
		want   string
	}{
		"photo":   {withPhoto, "photo"},
		"same_as": {withLinks, "same_as"},
	} {
		t.Run(name, func(t *testing.T) {
			_, res := buildtest.Build(t, buildtest.Config(), buildtest.ValidTree().WithAuthor(tc.author))
			buildtest.RequireErrorRule(t, res, "authors/ada.md", "house-byline", tc.want)
		})
	}
}

// The real person's Author file keeps its photo and profile links.
func TestHouseBylines_APersonMayHaveAPhotoAndProfileLinks(t *testing.T) {
	ada := buildtest.DefaultAuthor()
	ada.Photo = "ada.png"
	ada.PhotoImage = buildtest.HeroPNG(400, 400)
	_, res := buildtest.Build(t, buildtest.Config(), buildtest.ValidTree().WithAuthor(ada))
	buildtest.RequireNoProblemRule(t, res, "authors/ada.md", "house-byline")
}
