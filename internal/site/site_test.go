package site

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/Nitesh000/golangling/internal/course"
)

const base = "https://example.com/golangling"

var (
	titleRE = regexp.MustCompile(`<title>(.*?)</title>`)
	descRE  = regexp.MustCompile(`<meta name="description" content="(.*?)">`)
	jsonRE  = regexp.MustCompile(`(?s)<script type="application/ld\+json">(.*?)</script>`)
	linkRE  = regexp.MustCompile(`(?:href|src)="([^"]*)"`)
	idRE    = regexp.MustCompile(` id="([^"]*)"`)
)

// Everything a search engine relies on: unique titles and descriptions,
// canonical addresses, valid structured data and links that lead somewhere.
func TestBuild(t *testing.T) {
	c, err := course.Load("../..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := Build(c, dir, base+"/"); err != nil {
		t.Fatal(err)
	}
	read := func(p string) string {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	sitemap := read(filepath.Join(dir, "sitemap.xml"))
	titles, descriptions := map[string]string{}, map[string]string{}
	pages := 0
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.Name() != "index.html" {
			return err
		}
		pages++
		rel, _ := filepath.Rel(dir, filepath.Dir(p))
		url := base + "/"
		if rel != "." {
			url += filepath.ToSlash(rel) + "/"
		}
		html := read(p)
		if !strings.Contains(html, `<link rel="canonical" href="`+url+`">`) {
			t.Errorf("%s: wrong canonical address", rel)
		}
		if !strings.Contains(sitemap, "<loc>"+url+"</loc>") {
			t.Errorf("%s: not in the sitemap", rel)
		}
		if n := strings.Count(html, "<h1"); n != 1 {
			t.Errorf("%s: %d h1 elements", rel, n)
		}
		for what, seen := range map[*regexp.Regexp]map[string]string{titleRE: titles, descRE: descriptions} {
			m := what.FindStringSubmatch(html)
			if m == nil || m[1] == "" {
				t.Errorf("%s: no match for %s", rel, what)
				continue
			}
			if other, dup := seen[m[1]]; dup {
				t.Errorf("%s and %s share %q", rel, other, m[1])
			}
			seen[m[1]] = rel
		}
		if m := jsonRE.FindStringSubmatch(html); m == nil || !json.Valid([]byte(m[1])) {
			t.Errorf("%s: structured data is not valid JSON", rel)
		}
		for _, m := range linkRE.FindAllStringSubmatch(html, -1) {
			link, frag, _ := strings.Cut(m[1], "#")
			if strings.Contains(link, "://") {
				continue
			}
			target := filepath.Join(filepath.Dir(p), link)
			if link == "" {
				target = p
			}
			if info, err := os.Stat(target); err == nil && info.IsDir() {
				target = filepath.Join(target, "index.html")
			}
			data, err := os.ReadFile(target)
			if err != nil {
				t.Errorf("%s: broken link %s", rel, m[1])
				continue
			}
			ok := frag == ""
			for _, id := range idRE.FindAllStringSubmatch(string(data), -1) {
				ok = ok || id[1] == frag
			}
			if !ok {
				t.Errorf("%s: nothing is called #%s", rel, frag)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if pages != len(c.Chapters)+1 {
		t.Errorf("%d pages, want %d", pages, len(c.Chapters)+1)
	}
}
