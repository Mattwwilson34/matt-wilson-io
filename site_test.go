package main

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

const staticDir = "static"

// page is one parsed HTML file under static/.
type page struct {
	file  string // path on disk, e.g. static/deep-dives/x/index.html
	url   string // path as served, e.g. /deep-dives/x/
	nodes []*html.Node
}

func attr(n *html.Node, key string) (string, bool) {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val, true
		}
	}
	return "", false
}

func (p page) elements(tag string) []*html.Node {
	var out []*html.Node
	for _, n := range p.nodes {
		if n.Data == tag {
			out = append(out, n)
		}
	}
	return out
}

func (p page) ids() map[string]bool {
	ids := map[string]bool{}
	for _, n := range p.nodes {
		if id, ok := attr(n, "id"); ok {
			ids[id] = true
		}
	}
	return ids
}

func loadPages(t *testing.T) map[string]page {
	t.Helper()
	pages := map[string]page{}
	err := filepath.WalkDir(staticDir, func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(file) != ".html" {
			return err
		}
		f, err := os.Open(file)
		if err != nil {
			return err
		}
		defer f.Close()
		root, err := html.Parse(f)
		if err != nil {
			return err
		}
		p := page{file: file}
		p.url = "/" + filepath.ToSlash(strings.TrimPrefix(file, staticDir+string(filepath.Separator)))
		p.url = strings.TrimSuffix(p.url, "index.html")
		var walk func(*html.Node)
		walk = func(n *html.Node) {
			if n.Type == html.ElementNode {
				p.nodes = append(p.nodes, n)
			}
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				walk(c)
			}
		}
		walk(root)
		pages[p.url] = p
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) == 0 {
		t.Fatal("no HTML pages found under " + staticDir)
	}
	return pages
}

// eachPage runs check as a subtest for every page.
func eachPage(t *testing.T, check func(t *testing.T, p page, all map[string]page)) {
	pages := loadPages(t)
	for _, p := range pages {
		t.Run(p.file, func(t *testing.T) { check(t, p, pages) })
	}
}

func isExternal(ref string) bool {
	return strings.Contains(ref, "://") || strings.HasPrefix(ref, "mailto:") || strings.HasPrefix(ref, "tel:")
}

func TestInternalLinksResolve(t *testing.T) {
	eachPage(t, func(t *testing.T, p page, all map[string]page) {
		for _, n := range p.nodes {
			for _, key := range []string{"href", "src"} {
				ref, ok := attr(n, key)
				if !ok || isExternal(ref) {
					continue
				}
				target, fragment, _ := strings.Cut(ref, "#")
				if target == "" {
					target = p.url
				} else if !strings.HasPrefix(target, "/") {
					target = path.Join(path.Dir(p.url+"x"), target)
				}
				if dest, isPage := all[target]; isPage {
					if fragment != "" && !dest.ids()[fragment] {
						t.Errorf("%s=%q: no element with id %q in %s", key, ref, fragment, dest.file)
					}
					continue
				}
				if info, err := os.Stat(filepath.Join(staticDir, filepath.FromSlash(target))); err != nil || info.IsDir() {
					t.Errorf("%s=%q: no such file under %s", key, ref, staticDir)
				}
			}
		}
	})
}

// The production CSP allows scripts and styles only from files, so anything
// inline is silently dropped by the browser.
func TestNoInlineScriptOrStyle(t *testing.T) {
	eachPage(t, func(t *testing.T, p page, _ map[string]page) {
		if n := len(p.elements("style")); n > 0 {
			t.Errorf("%d <style> element(s)", n)
		}
		for _, s := range p.elements("script") {
			if _, ok := attr(s, "src"); !ok {
				t.Error("<script> without src")
			}
		}
		for _, n := range p.nodes {
			if _, ok := attr(n, "style"); ok {
				t.Errorf("<%s> has a style attribute", n.Data)
			}
			for _, a := range n.Attr {
				if strings.HasPrefix(a.Key, "on") {
					t.Errorf("<%s> has an inline %s handler", n.Data, a.Key)
				}
			}
		}
	})
}

func TestPagesHaveMetadata(t *testing.T) {
	eachPage(t, func(t *testing.T, p page, _ map[string]page) {
		if n := len(p.elements("title")); n != 1 {
			t.Errorf("want 1 <title>, got %d", n)
		}
		if n := len(p.elements("h1")); n != 1 {
			t.Errorf("want 1 <h1>, got %d", n)
		}
		meta := map[string]string{}
		for _, m := range p.elements("meta") {
			name, _ := attr(m, "name")
			if prop, ok := attr(m, "property"); ok {
				name = prop
			}
			meta[name], _ = attr(m, "content")
		}
		for _, name := range []string{"description", "og:title", "og:description", "og:image"} {
			if strings.TrimSpace(meta[name]) == "" {
				t.Errorf("missing or empty meta %q", name)
			}
		}
		want := "https://mattwilson.io" + p.url
		if meta["og:url"] != want {
			t.Errorf("og:url = %q, want %q", meta["og:url"], want)
		}
		canonical := ""
		for _, l := range p.elements("link") {
			if rel, _ := attr(l, "rel"); rel == "canonical" {
				canonical, _ = attr(l, "href")
			}
		}
		if canonical != want {
			t.Errorf("canonical = %q, want %q", canonical, want)
		}
	})
}

func TestImagesHaveAlt(t *testing.T) {
	eachPage(t, func(t *testing.T, p page, _ map[string]page) {
		for _, img := range p.elements("img") {
			if alt, _ := attr(img, "alt"); strings.TrimSpace(alt) == "" {
				src, _ := attr(img, "src")
				t.Errorf("img %q has no alt text", src)
			}
		}
	})
}

func TestExternalLinksAreSafe(t *testing.T) {
	eachPage(t, func(t *testing.T, p page, _ map[string]page) {
		for _, a := range p.elements("a") {
			if target, _ := attr(a, "target"); target != "_blank" {
				continue
			}
			rel, _ := attr(a, "rel")
			if !strings.Contains(rel, "noopener") {
				href, _ := attr(a, "href")
				t.Errorf("link %q opens a new tab without rel=noopener", href)
			}
		}
	})
}
