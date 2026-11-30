package builder

import (
	"net/url"
	"slices"
	"strings"

	"github.com/yuin/goldmark/ast"

	"hastcode.com/site/internal/content"
	"hastcode.com/site/internal/markdown"
)

// A Brief links into Explainers from its body. The Author may write the
// link as the Explainer's bare slug ("raft-leader-election") or its site
// path ("/distributed-systems/raft-leader-election", trailing slash and
// #fragment optional); the build checks the target exists and renders the
// canonical trailing-slash URL. A Bulletin may link Explainers too, by
// path only.

// explainerLink is a body link that points at an Explainer.
type explainerLink struct {
	node *ast.Link
	slug string
	// target is the Explainer linked to; nil when no such Explainer is
	// loaded (a broken internal link).
	target   *content.Explainer
	fragment string
}

// explainerLinks returns the links in a Piece's body that point at an
// Explainer, in document order. External URLs, fragment-only links and
// links to other site pages are not Explainer links. (A Bulletin links an
// Explainer by its path only; see checkBulletinExplainerLinks.)
func (s *site) explainerLinks(body *markdown.Document) []explainerLink {
	var links []explainerLink
	_ = ast.Walk(body.Root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		link, ok := n.(*ast.Link)
		if !entering || !ok {
			return ast.WalkContinue, nil
		}
		if l, ok := s.resolveExplainerLink(string(link.Destination)); ok {
			l.node = link
			links = append(links, l)
		}
		return ast.WalkContinue, nil
	})
	return links
}

// resolveExplainerLink reports whether dest has the shape of an Explainer
// link (bare slug, or /{vertical}/{slug} for a configured Vertical) and,
// if so, which loaded Explainer it names.
func (s *site) resolveExplainerLink(dest string) (explainerLink, bool) {
	u, err := url.Parse(dest)
	if err != nil || u.Scheme != "" || u.Host != "" || u.Path == "" {
		return explainerLink{}, false
	}
	var vertical, slug string
	switch parts := strings.Split(strings.Trim(u.Path, "/"), "/"); {
	case !strings.HasPrefix(u.Path, "/") && len(parts) == 1:
		slug = parts[0]
	case strings.HasPrefix(u.Path, "/") && len(parts) == 2:
		if _, ok := s.verticals[parts[0]]; !ok {
			return explainerLink{}, false
		}
		vertical, slug = parts[0], parts[1]
	default:
		return explainerLink{}, false
	}
	l := explainerLink{slug: slug, fragment: u.Fragment}
	for _, e := range s.explainers {
		if e.Slug == slug && (vertical == "" || e.Vertical == vertical) {
			l.target = e
			break
		}
	}
	return l, true
}

// href is the canonical URL the link renders with.
func (l explainerLink) href() string {
	h := explainerURL(l.target)
	if l.fragment != "" {
		h += "#" + l.fragment
	}
	return h
}

// checkExplainerListing reconciles the Explainers a body links to with
// the `explainers` frontmatter listing them, a Brief's or a Bulletin's,
// reporting each problem through report: a link or a listed slug naming
// no Explainer under ruleBrokenLink, a listed slug the body does not link
// or a linked one not listed under rule. each, when set, sees every link
// that names an Explainer (a Bulletin's must be a path). It returns the
// linked slugs, in body order.
func (s *site) checkExplainerListing(body *markdown.Document, listed []string, rule string, report func(rule, format string, args ...any), each func(explainerLink)) []string {
	var linked []string
	for _, l := range s.explainerLinks(body) {
		if l.target == nil {
			report(ruleBrokenLink, "link %s points at no Explainer: there is no Explainer %q", l.node.Destination, l.slug)
			continue
		}
		if each != nil {
			each(l)
		}
		if !slices.Contains(linked, l.slug) {
			linked = append(linked, l.slug)
		}
	}
	for _, slug := range listed {
		switch {
		case !slices.ContainsFunc(s.explainers, func(e *content.Explainer) bool { return e.Slug == slug }):
			report(ruleBrokenLink, "explainers lists %q, but there is no such Explainer", slug)
		case !slices.Contains(linked, slug):
			report(rule, "explainers lists %q, but the body does not link to it", slug)
		}
	}
	for _, slug := range linked {
		if !slices.Contains(listed, slug) {
			report(rule, "the body links to Explainer %q; add it to explainers in frontmatter", slug)
		}
	}
	return linked
}

// isAbsoluteHTTP reports whether raw is an absolute http(s) URL with a
// host, the form a Brief's and a Bulletin's source_url take.
func isAbsoluteHTTP(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}
