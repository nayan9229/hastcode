package builder

import (
	"time"

	"hastcode.com/site/internal/content"
	"hastcode.com/site/internal/markdown"
)

// pieceView is what a site-wide rule reads of a Piece, whatever its kind
// (an Explainer, a Brief or a Bulletin), so a rule that treats every kind
// alike (unique slugs, the verified gate, prose warnings, the AI-note
// rule, heroes, link sources) loops once instead of once per kind. A rule
// that needs a kind's own fields still ranges over that kind.
type pieceView struct {
	file, slug, url     string
	title, description  string
	hero, heroAlt       string
	tags                []string
	published, verified time.Time
	draft               bool
	body                *markdown.Document
}

// piecesOf views the given Explainers, Briefs and Bulletins, in that
// order, each kind in its own order.
func piecesOf(es []*content.Explainer, bs []*content.Brief, us []*content.Bulletin) []pieceView {
	pieces := make([]pieceView, 0, len(es)+len(bs)+len(us))
	for _, e := range es {
		pieces = append(pieces, pieceView{e.File, e.Slug, explainerURL(e), e.Title, e.Description, e.Hero, e.HeroAlt, e.Tags, e.Published, e.Verified, e.Draft, e.Body})
	}
	for _, b := range bs {
		pieces = append(pieces, pieceView{b.File, b.Slug, briefURL(b), b.Title, b.Description, b.Hero, b.HeroAlt, b.Tags, b.Published, b.Verified, b.Draft, b.Body})
	}
	for _, u := range us {
		pieces = append(pieces, pieceView{u.File, u.Slug, bulletinURL(u), u.Title, u.Description, u.Hero, u.HeroAlt, u.Tags, u.Published, u.Verified, u.Draft, u.Body})
	}
	return pieces
}

// allPieces is every loaded Piece, drafts and failed ones included.
func (s *site) allPieces() []pieceView {
	return piecesOf(s.explainers, s.briefs, s.bulletins)
}

// publishedPieces is every Piece that passed every gate so far
// (publishedExplainers, publishedBriefs, publishedBulletins).
func (s *site) publishedPieces() []pieceView {
	return piecesOf(s.publishedExplainers(), s.publishedBriefs(), s.publishedBulletins())
}
