// Package site renders the static website from the same curriculum files the
// course itself uses, so the two never disagree.
package site

import (
	"bytes"
	"embed"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"go/doc/comment"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Nitesh000/golangling/internal/course"
	"github.com/Nitesh000/golangling/internal/ui"
)

//go:embed templates
var templates embed.FS

// Repo is where the source code lives.
const Repo = "https://github.com/Nitesh000/golangling"

type page struct {
	Base        string // absolute URL of the site, without a trailing slash
	Root        string // relative path from this page to the site root
	Path        string // path of this page below Base
	Title       string
	Description string
	JSONLD      template.JS
	Repo        string
	Logo        string
	Parts       []part
	Total, Left int
	Chapters    int
	Chapter     *chapter
	Prev, Next  *chapter
	Questions   []question
}

type part struct {
	Name     string
	Chapters []*chapter
}

type chapter struct {
	*course.Chapter
	Slug      string
	Number    int
	Exercises []exercise
	Topics    string
}

type exercise struct {
	*course.Exercise
	Intro template.HTML
	Stars string
}

type question struct{ Q, A string }

var questions = []question{
	{"Do I need to know Go already?", "No. The first exercise is a program with a missing quote. If you have never programmed at all, keep the Tour of Go open next to it."},
	{"Do I have to use a special editor?", "No. You clone the repository and work in the editor you like: VS Code, GoLand, Vim, Zed or anything else. Golangling watches the files and checks them when you save."},
	{"What do I need to install?", "Go and Git. 14 exercises on SQL, from chapter 18 on, use a real Postgres in Docker, which golangling starts for you. All others work without Docker."},
	{"What if I get stuck?", "Every exercise has several hints that go from a nudge to nearly the answer, and a complete solution with comments. Compiler errors are explained in plain English."},
	{"Which packages will I learn?", "testify, go-cmp, uuid, decimal, lo, errgroup, singleflight, cobra, viper, validator, zap, cron, chi, gin, bcrypt, JWT, gorilla/websocket, sqlx, GORM, go-redis, pgx, sqlc, golang-migrate, fsnotify, gRPC, x/time/rate, Prometheus and OpenTelemetry."},
	{"Is it free?", "Yes. The whole course is on GitHub, and you can work offline once the packages are downloaded."},
}

// Build writes the site to dir. base is its public address.
func Build(c *course.Course, dir, base string) error {
	base = strings.TrimRight(base, "/")
	tmpl, err := template.New("").Funcs(template.FuncMap{"short": short}).ParseFS(templates, "templates/*.html")
	if err != nil {
		return err
	}
	var parts []part
	var all []*chapter
	for i, ch := range c.Chapters {
		cc := &chapter{Chapter: ch, Number: i + 1, Slug: slug(ch.ID)}
		var topics []string
		for _, e := range ch.Exercises {
			intro, err := introduction(c, e)
			if err != nil {
				return err
			}
			cc.Exercises = append(cc.Exercises, exercise{e, intro, strings.Repeat("★", e.Level) + strings.Repeat("☆", 5-e.Level)})
			topics = append(topics, e.Concepts[0])
		}
		cc.Topics = strings.Join(topics, ", ")
		all = append(all, cc)
		if len(parts) == 0 || parts[len(parts)-1].Name != ch.Part {
			parts = append(parts, part{Name: ch.Part})
		}
		p := &parts[len(parts)-1]
		p.Chapters = append(p.Chapters, cc)
	}

	common := page{Base: base, Repo: Repo, Logo: ui.Logo, Parts: parts, Total: len(c.All), Left: len(c.All) - 1, Chapters: len(all), Questions: questions}
	urls := []string{base + "/"}

	index := common
	index.Root = "."
	index.Title = "Golangling: learn Go by fixing small programs"
	index.Description = fmt.Sprintf("Free Go course with %d hands-on exercises, from Hello World to gin, Postgres, gRPC, Go internals and Raft. Work in your own editor, with instant feedback and hints.", len(c.All))
	index.JSONLD, err = courseData(index)
	if err != nil {
		return err
	}
	if err := render(tmpl, "index.html", filepath.Join(dir, "index.html"), index); err != nil {
		return err
	}
	for i, ch := range all {
		p := common
		p.Root = "../.."
		p.Path = "/learn/" + ch.Slug + "/"
		p.Title = ch.Title + ": Go exercises | Golangling"
		p.Description = fmt.Sprintf("%d hands-on Go exercises on %s. %s", len(ch.Exercises), strings.ToLower(ch.Title), ch.Summary)
		p.Chapter = ch
		if i > 0 {
			p.Prev = all[i-1]
		}
		if i+1 < len(all) {
			p.Next = all[i+1]
		}
		p.JSONLD, err = chapterData(p)
		if err != nil {
			return err
		}
		if err := render(tmpl, "chapter.html", filepath.Join(dir, "learn", ch.Slug, "index.html"), p); err != nil {
			return err
		}
		urls = append(urls, base+p.Path)
	}

	missing := common
	missing.Root = base
	missing.Title = "Page not found | Golangling"
	if err := render(tmpl, "404.html", filepath.Join(dir, "404.html"), missing); err != nil {
		return err
	}
	if err := sitemap(filepath.Join(dir, "sitemap.xml"), urls); err != nil {
		return err
	}
	for _, name := range []string{"style.css", "favicon.svg"} {
		data, err := fs.ReadFile(templates, "templates/"+name)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			return err
		}
	}
	for _, name := range []string{"social.png", "dashboard.png"} {
		data, err := os.ReadFile(c.Path("assets/" + name))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// short turns a link into something readable: "pkg.go.dev/sync#WaitGroup".
func short(url string) string {
	url = strings.TrimPrefix(strings.TrimPrefix(url, "https://"), "www.")
	return strings.TrimSuffix(url, "/")
}

func slug(id string) string {
	_, name, _ := strings.Cut(id, "_")
	return "go-" + strings.ReplaceAll(name, "_", "-")
}

func render(t *template.Template, name, path string, data page) error {
	var b bytes.Buffer
	if err := t.ExecuteTemplate(&b, name, data); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, b.Bytes(), 0o644)
}

var commentMark = regexp.MustCompile(`(?m)^(//|#) ?`)

// introduction turns the comment at the top of an exercise into HTML.
func introduction(c *course.Course, e *course.Exercise) (template.HTML, error) {
	files, err := c.Originals(e)
	if err != nil {
		return "", err
	}
	head := ""
	for _, name := range e.Edit {
		h, _, _ := strings.Cut(string(files[name]), "\n\n")
		if strings.Contains(h, " Check it:") {
			head = commentMark.ReplaceAllString(h, "")
		}
	}
	_, head, _ = strings.Cut(head, "\n")          // the title is shown separately
	head, _, _ = strings.Cut(head, "\nCheck it:") // so are the commands
	doc := new(comment.Parser).Parse(head)
	pr := &comment.Printer{HeadingLevel: 4}
	// The printer escapes the text; the exercises are our own anyway.
	html := inlineCode(string(pr.HTML(doc)))
	return template.HTML(strings.Replace(html, "YOUR TASK:", "<strong>Your task:</strong>", 1)), nil
}

var (
	preBlock = regexp.MustCompile("(?s)<pre>.*?</pre>")
	ticks    = regexp.MustCompile("`([^`\n]+)`")
)

// inlineCode marks up `code` in the text, but not inside code blocks.
func inlineCode(s string) string {
	var b strings.Builder
	at := 0
	for _, m := range preBlock.FindAllStringIndex(s, -1) {
		b.WriteString(ticks.ReplaceAllString(s[at:m[0]], "<code>$1</code>"))
		b.WriteString(s[m[0]:m[1]])
		at = m[1]
	}
	b.WriteString(ticks.ReplaceAllString(s[at:], "<code>$1</code>"))
	return b.String()
}

func toJS(v any) (template.JS, error) {
	data, err := json.Marshal(v) // escapes <, > and &, so it is safe in a script element
	return template.JS(data), err
}

type object = map[string]any

func courseData(p page) (template.JS, error) {
	var faq, sections []object
	for _, q := range p.Questions {
		faq = append(faq, object{"@type": "Question", "name": q.Q, "acceptedAnswer": object{"@type": "Answer", "text": q.A}})
	}
	for _, part := range p.Parts {
		for _, ch := range part.Chapters {
			sections = append(sections, object{"@type": "Syllabus", "name": ch.Title, "description": ch.Summary})
		}
	}
	return toJS(object{"@context": "https://schema.org", "@graph": []object{
		{
			"@type": "Course", "@id": p.Base + "/#course", "name": "Golangling", "url": p.Base + "/", "description": p.Description,
			"inLanguage": "en", "isAccessibleForFree": true, "educationalLevel": "Beginner to advanced",
			"provider":          object{"@type": "Organization", "name": "Golangling", "url": p.Base + "/", "sameAs": p.Repo},
			"offers":            object{"@type": "Offer", "price": 0, "priceCurrency": "USD", "category": "Free"},
			"hasCourseInstance": object{"@type": "CourseInstance", "courseMode": "Online", "courseWorkload": "PT60H"},
			"syllabusSections":  sections,
		},
		{"@type": "SoftwareSourceCode", "name": "golangling", "codeRepository": p.Repo, "programmingLanguage": "Go"},
		{"@type": "FAQPage", "mainEntity": faq},
	}})
}

func chapterData(p page) (template.JS, error) {
	return toJS(object{"@context": "https://schema.org", "@graph": []object{
		{
			"@type": "LearningResource", "name": p.Chapter.Title, "description": p.Description, "url": p.Base + p.Path,
			"learningResourceType": "Exercise", "inLanguage": "en", "isAccessibleForFree": true,
			"isPartOf": object{"@type": "Course", "@id": p.Base + "/#course", "name": "Golangling"},
		},
		{"@type": "BreadcrumbList", "itemListElement": []object{
			{"@type": "ListItem", "position": 1, "name": "Golangling", "item": p.Base + "/"},
			{"@type": "ListItem", "position": 2, "name": p.Chapter.Title, "item": p.Base + p.Path},
		}},
	}})
}

func sitemap(path string, urls []string) error {
	type entry struct {
		Loc string `xml:"loc"`
	}
	set := struct {
		XMLName xml.Name `xml:"urlset"`
		NS      string   `xml:"xmlns,attr"`
		URLs    []entry  `xml:"url"`
	}{NS: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	for _, u := range urls {
		set.URLs = append(set.URLs, entry{u})
	}
	data, err := xml.MarshalIndent(set, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append([]byte(xml.Header), data...), 0o644)
}
