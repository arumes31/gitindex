// Package render converts README markdown into safe, same-origin HTML.
//
//   - Relative links/images are resolved against the repo on GitHub.
//   - Every image — whether written as Markdown (![](…)) or as a raw HTML <img>
//     tag — is routed through the local /img proxy, so the rendered page loads
//     no third-party resources (privacy + strict CSP + caching).
//   - Element ids are prefixed with "user-content-" (as on GitHub) so README
//     HTML cannot clobber the page's own ids; in-page "#anchor" links follow.
//   - Output is sanitized with bluemonday before it ever reaches a browser.
package render

import (
	"bytes"
	"net/url"
	"regexp"
	"strings"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	htmlrenderer "github.com/yuin/goldmark/renderer/html"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

var policy = buildPolicy()

func buildPolicy() *bluemonday.Policy {
	p := bluemonday.UGCPolicy()
	p.AllowAttrs("loading", "align", "width", "height").OnElements("img")
	p.AllowAttrs("align").OnElements("div", "p", "table", "td", "th", "h1", "h2", "h3")
	// Only syntax-highlighting hints; README HTML must not reuse site classes.
	p.AllowAttrs("class").Matching(regexp.MustCompile(`^language-[\w-]+$`)).OnElements("code")
	p.AllowElements("details", "summary", "del", "ins", "sup", "sub", "kbd")
	// Task-list checkboxes only; rewriteURLs drops every other <input>.
	p.AllowAttrs("type").Matching(regexp.MustCompile(`(?i)^checkbox$`)).OnElements("input")
	p.AllowAttrs("checked", "disabled").OnElements("input")
	p.RequireNoFollowOnLinks(true)
	p.AddTargetBlankToFullyQualifiedLinks(true)
	// Our proxied image src and resolved links are root-relative ("/img?...").
	p.AllowRelativeURLs(true)
	p.AllowDataURIImages()
	return p
}

// idPrefix namespaces README element ids, mirroring GitHub's behavior.
const idPrefix = "user-content-"

var schemeRe = regexp.MustCompile(`(?i)^(https?:|mailto:|tel:|#|data:|//)`)

func isRelative(s string) bool {
	return s != "" && !schemeRe.MatchString(s)
}

// ReadmeHTML renders a README's markdown to sanitized, same-origin HTML.
func ReadmeHTML(md, user, repo, branch string) string {
	if branch == "" {
		branch = "HEAD"
	}
	rawBase := "https://raw.githubusercontent.com/" + user + "/" + repo + "/" + branch + "/"
	blobBase := "https://github.com/" + user + "/" + repo + "/blob/" + branch + "/"

	gm := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(htmlrenderer.WithUnsafe()), // raw HTML kept; rewritten + sanitized below
	)
	var buf bytes.Buffer
	if err := gm.Convert([]byte(md), &buf); err != nil {
		return policy.Sanitize("<p>Failed to render README.</p>")
	}

	// Rewrite URLs across the whole document (Markdown- and raw-HTML-generated),
	// then sanitize.
	rewritten := rewriteURLs(buf.String(), rawBase, blobBase)
	return string(policy.SanitizeBytes([]byte(rewritten)))
}

// rewriteURLs walks the rendered HTML and:
//   - resolves relative <img>/<a> URLs against the repo on GitHub, and
//   - routes every <img> through the same-origin /img proxy, and
//   - prefixes ids (and matching "#anchor" links) with idPrefix.
func rewriteURLs(htmlStr, rawBase, blobBase string) string {
	ctx := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
	nodes, err := html.ParseFragment(strings.NewReader(htmlStr), ctx)
	if err != nil {
		return htmlStr
	}

	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			rewriteAttr(n, "id", prefixID)
			switch n.DataAtom {
			case atom.Input:
				// Only task-list checkboxes may render. The sanitizer can strip
				// a type attribute but would keep the element as a text field,
				// so turn any other input into a comment, which it removes.
				if !hasCheckboxType(n) {
					n.Type, n.Data, n.Attr = html.CommentNode, "", nil
				}
			case atom.Img:
				rewriteAttr(n, "src", func(v string) string {
					return proxify(resolveImageURL(v, rawBase))
				})
				// srcset would re-introduce external hosts; drop it.
				removeAttr(n, "srcset")
			case atom.A:
				rewriteAttr(n, "href", func(v string) string {
					if frag, ok := strings.CutPrefix(v, "#"); ok && frag != "" {
						return "#" + prefixID(frag)
					}
					if isRelative(v) {
						return blobBase + strings.TrimPrefix(v, "./")
					}
					return v
				})
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	for _, n := range nodes {
		walk(n)
	}

	var out bytes.Buffer
	for _, n := range nodes {
		_ = html.Render(&out, n)
	}
	return out.String()
}

func prefixID(v string) string {
	if v == "" || strings.HasPrefix(v, idPrefix) {
		return v
	}
	return idPrefix + v
}

// resolveImageURL turns a relative or protocol-relative image URL into an
// absolute https URL pointing at the repo's raw content / original host.
func resolveImageURL(v, rawBase string) string {
	switch {
	case v == "":
		return ""
	case strings.HasPrefix(v, "//"):
		return "https:" + v
	case isRelative(v):
		return rawBase + strings.TrimPrefix(v, "./")
	default:
		return v
	}
}

// proxify routes an absolute http(s) image URL through the same-origin proxy.
func proxify(abs string) string {
	if strings.HasPrefix(abs, "http://") || strings.HasPrefix(abs, "https://") {
		return "/img?u=" + url.QueryEscape(abs)
	}
	return abs
}

func hasCheckboxType(n *html.Node) bool {
	for _, a := range n.Attr {
		if a.Namespace == "" && a.Key == "type" { // not xlink:type
			return strings.EqualFold(a.Val, "checkbox")
		}
	}
	return false
}

func rewriteAttr(n *html.Node, key string, fn func(string) string) {
	for i := range n.Attr {
		if n.Attr[i].Key == key {
			n.Attr[i].Val = fn(n.Attr[i].Val)
			return
		}
	}
}

func removeAttr(n *html.Node, key string) {
	out := n.Attr[:0]
	for _, a := range n.Attr {
		if a.Key != key {
			out = append(out, a)
		}
	}
	n.Attr = out
}
