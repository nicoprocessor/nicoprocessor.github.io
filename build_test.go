package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuild(t *testing.T) {
	media, err := NewMedia("media", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	site := &Site{
		cfg: Config{
			siteInfo: siteInfo{Name: "Test", Email: "t@example.com", GitHub: "https://example.com"},
			BaseURL:  "https://example.com",
		},
		content: NewContent("content", media, false),
		media:   media,
	}
	site.loadTemplates()

	out := t.TempDir()
	if err := site.build(out); err != nil {
		t.Fatal(err)
	}

	for _, f := range []string{
		"index.html",
		"giornale.html",
		"giornale/oggi.html",
		"en/journal/today.html",
		"chi-sono.html",
		"ora.html",
		"colophon.html",
		"en/about.html",
		"en/now.html",
		"en/colophon.html",
		"404.html",
		"sitemap.xml",
		"pensieri/rss.xml",
		"static/style.css",
		"media/480/demo-1.png",
		"media/demo-1.png",
	} {
		if _, err := os.Stat(filepath.Join(out, f)); err != nil {
			t.Fatalf("manca %s", f)
		}
	}

	home, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(home), "Giornale") || !strings.Contains(string(home), "https://example.com") {
		t.Fatal("home senza sezione giornale o canonical")
	}
	if !strings.Contains(string(home), "Ciao, sono Nico") || !strings.Contains(string(home), "Altro") {
		t.Fatal("home senza bio markdown o menu Altro")
	}

	page, err := os.ReadFile(filepath.Join(out, "chi-sono.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(page), "<h1>Chi sono</h1>") {
		t.Fatal("pagina Chi sono non renderizzata")
	}

	post, err := os.ReadFile(filepath.Join(out, "giornale", "oggi.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(post), "<h1>Oggi</h1>") {
		t.Fatal("post del giornale non renderizzato")
	}
}

func TestOutputPath(t *testing.T) {
	cases := map[string]string{
		"/":                "index.html",
		"/giornale":        "giornale.html",
		"/giornale/oggi":   "giornale/oggi.html",
		"/en/journal":      "en/journal.html",
		"/sitemap.xml":     "sitemap.xml",
		"/media/480/a.png": "media/480/a.png",
	}
	for route, want := range cases {
		got := outputPath("/tmp/dist", route)
		if got != filepath.Join("/tmp/dist", want) {
			t.Fatalf("%s: got %s, want %s", route, got, filepath.Join("/tmp/dist", want))
		}
	}
}
