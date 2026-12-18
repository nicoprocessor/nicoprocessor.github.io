package main

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"gopkg.in/yaml.v3"
)

type Post struct {
	Key       string
	Slug      string
	Lang      string
	Section   string
	Title     string
	Summary   string
	Date      time.Time
	DateLabel string
	Tags      []string
	Draft     bool
	HTML      template.HTML
	URL       string
	Role      string
	Avatar    string
}

type Content struct {
	root   string
	drafts bool
	md     goldmark.Markdown

	mu     sync.Mutex
	sig    string
	posts  map[string][]*Post
	bySlug map[string]*Post
	byKey  map[string]*Post
}

func NewContent(root string, media *Media, drafts bool) *Content {
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(
			parser.WithASTTransformers(util.Prioritized(&imageOptimizer{media: media}, 100)),
		),
	)
	return &Content{
		root:   root,
		drafts: drafts,
		md:     md,
		posts:  map[string][]*Post{},
		bySlug: map[string]*Post{},
		byKey:  map[string]*Post{},
	}
}

func (c *Content) reload() {
	c.mu.Lock()
	defer c.mu.Unlock()

	sig := c.signature()
	if sig == c.sig {
		return
	}

	posts := map[string][]*Post{}
	bySlug := map[string]*Post{}
	byKey := map[string]*Post{}
	err := filepath.WalkDir(c.root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".md") {
			return nil
		}
		rel, err := filepath.Rel(c.root, path)
		if err != nil {
			return nil
		}
		parts := strings.Split(rel, string(filepath.Separator))
		if len(parts) != 3 {
			log.Printf("content: %s ignorato (atteso lingua/sezione/file.md)", rel)
			return nil
		}
		lang, section, file := parts[0], parts[1], parts[2]
		key := strings.TrimSuffix(file, ".md")
		post, err := c.parse(path, lang, section, key)
		if err != nil {
			log.Printf("content: %s: %v", rel, err)
			return nil
		}
		if post.Draft && !c.drafts {
			return nil
		}
		group := lang + "/" + section
		posts[group] = append(posts[group], post)
		bySlug[group+"/"+post.Slug] = post
		byKey[group+"/"+post.Key] = post
		return nil
	})
	if err != nil {
		log.Printf("content: %v", err)
	}

	for _, list := range posts {
		sort.SliceStable(list, func(i, j int) bool {
			if list[i].Date.Equal(list[j].Date) {
				return list[i].Slug < list[j].Slug
			}
			return list[i].Date.After(list[j].Date)
		})
	}

	c.posts = posts
	c.bySlug = bySlug
	c.byKey = byKey
	c.sig = sig
}

func (c *Content) signature() string {
	var b strings.Builder
	_ = filepath.WalkDir(c.root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".md") {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		fmt.Fprintf(&b, "%s|%d|%d\n", path, info.ModTime().UnixNano(), info.Size())
		return nil
	})
	return b.String()
}

func (c *Content) List(lang, section string) []*Post {
	c.reload()
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.posts[lang+"/"+section]
}

func (c *Content) Get(lang, section, slug string) *Post {
	c.reload()
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.bySlug[lang+"/"+section+"/"+slug]
}

// GetKey recupera la traduzione: Key è il nome file, uguale in tutte le lingue.
func (c *Content) GetKey(lang, section, key string) *Post {
	c.reload()
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.byKey[lang+"/"+section+"/"+key]
}

type frontMatter struct {
	Title   string   `yaml:"title"`
	Date    string   `yaml:"date"`
	Summary string   `yaml:"summary"`
	Tags    []string `yaml:"tags"`
	Draft   bool     `yaml:"draft"`
	Slug    string   `yaml:"slug"`
	Role    string   `yaml:"role"`
	Avatar  string   `yaml:"avatar"`
}

func (c *Content) parse(path, lang, section, key string) (*Post, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	meta, body, err := splitFrontMatter(raw)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := c.md.Convert(body, &buf); err != nil {
		return nil, err
	}

	title := meta.Title
	if title == "" {
		title = key
	}
	slug := key
	if meta.Slug != "" {
		slug = meta.Slug
	}
	if !validSlug(slug) {
		return nil, fmt.Errorf("slug non valido: %q", slug)
	}
	date, err := parseDate(meta.Date)
	if err != nil {
		return nil, err
	}
	url := sectionPath(lang, section) + "/" + slug
	if section == "pagine" {
		url = pageURL(lang, key)
	}
	post := &Post{
		Key:       key,
		Slug:      slug,
		Lang:      lang,
		Section:   section,
		Title:     title,
		Summary:   meta.Summary,
		Date:      date,
		DateLabel: formatDate(date, lang),
		Tags:      meta.Tags,
		Draft:     meta.Draft,
		HTML:      template.HTML(buf.String()),
		URL:       url,
		Role:      meta.Role,
		Avatar:    meta.Avatar,
	}
	return post, nil
}

func validSlug(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' && r != '_' {
			return false
		}
	}
	return true
}

func splitFrontMatter(raw []byte) (frontMatter, []byte, error) {
	var fm frontMatter
	b := bytes.ReplaceAll(raw, []byte("\r\n"), []byte("\n"))
	if !bytes.HasPrefix(b, []byte("---\n")) {
		return fm, b, nil
	}
	rest := b[4:]
	i := bytes.Index(rest, []byte("\n---\n"))
	if i < 0 {
		if bytes.HasSuffix(rest, []byte("\n---")) {
			if err := yaml.Unmarshal(rest[:len(rest)-4], &fm); err != nil {
				return fm, nil, fmt.Errorf("front matter: %w", err)
			}
			return fm, nil, nil
		}
		return fm, nil, fmt.Errorf("front matter non chiuso con ---")
	}
	if err := yaml.Unmarshal(rest[:i], &fm); err != nil {
		return fm, nil, fmt.Errorf("front matter: %w", err)
	}
	return fm, rest[i+5:], nil
}

func parseDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, nil
	}
	for _, layout := range []string{"2006-01-02", time.RFC3339, "2006-01-02 15:04"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("data non valida: %q", s)
}

var itMonths = [...]string{
	"gennaio", "febbraio", "marzo", "aprile", "maggio", "giugno",
	"luglio", "agosto", "settembre", "ottobre", "novembre", "dicembre",
}

func formatDate(t time.Time, lang string) string {
	if t.IsZero() {
		return ""
	}
	if lang == "en" {
		return t.Format("2 January 2006")
	}
	return fmt.Sprintf("%d %s %d", t.Day(), itMonths[t.Month()-1], t.Year())
}

// imageOptimizer riscrive le immagini markdown in srcset responsive.
type imageOptimizer struct {
	media *Media
}

func (o *imageOptimizer) Transform(doc *ast.Document, reader text.Reader, pc parser.Context) {
	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		img, ok := n.(*ast.Image)
		if !ok {
			return ast.WalkContinue, nil
		}
		info, ok := o.media.Info(string(img.Destination))
		if !ok {
			return ast.WalkContinue, nil
		}
		img.Destination = []byte(info.Src)
		img.SetAttributeString("srcset", info.Srcset)
		img.SetAttributeString("sizes", "(max-width: 720px) 100vw, 720px")
		img.SetAttributeString("width", strconv.Itoa(info.Width))
		img.SetAttributeString("height", strconv.Itoa(info.Height))
		img.SetAttributeString("loading", "lazy")
		img.SetAttributeString("decoding", "async")
		return ast.WalkContinue, nil
	})
}
