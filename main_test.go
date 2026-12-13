package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSplitFrontMatter(t *testing.T) {
	fm, body, err := splitFrontMatter([]byte("---\ntitle: Ciao\ndate: 2026-12-12\ntags: [a, b]\n---\n\nTesto\n"))
	if err != nil {
		t.Fatal(err)
	}
	if fm.Title != "Ciao" || fm.Date != "2026-12-12" || len(fm.Tags) != 2 {
		t.Fatalf("front matter inatteso: %+v", fm)
	}
	if string(body) != "\nTesto\n" {
		t.Fatalf("body inatteso: %q", body)
	}

	if _, _, err := splitFrontMatter([]byte("---\ntitle: rotto\n")); err == nil {
		t.Fatal("front matter non chiuso: atteso errore")
	}
}

func TestPaths(t *testing.T) {
	if got := sectionPath("it", "pensieri"); got != "/pensieri" {
		t.Fatalf("it pensieri: %q", got)
	}
	if got := sectionPath("en", "pensieri"); got != "/en/thoughts" {
		t.Fatalf("en pensieri: %q", got)
	}
	if got := sectionPath("en", "progetti") + "/x"; got != "/en/projects/x" {
		t.Fatalf("en post: %q", got)
	}
	if got := contactPath("en"); got != "/en/contact" {
		t.Fatalf("en contact: %q", got)
	}
}

func TestMediaInfo(t *testing.T) {
	dir := t.TempDir()
	mediaDir := filepath.Join(dir, "media")
	if err := os.MkdirAll(mediaDir, 0o755); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 1000, 500))
	for x := 0; x < 1000; x++ {
		for y := 0; y < 500; y++ {
			img.Set(x, y, color.RGBA{uint8(x), uint8(y), 120, 255})
		}
	}
	f, err := os.Create(filepath.Join(mediaDir, "foto.png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	f.Close()

	m, err := NewMedia(mediaDir, filepath.Join(dir, "cache"))
	if err != nil {
		t.Fatal(err)
	}
	info, ok := m.Info("/media/foto.png")
	if !ok {
		t.Fatal("Info ha rifiutato un png valido")
	}
	if info.Width != 960 || info.Height != 480 {
		t.Fatalf("dimensioni inattese: %dx%d", info.Width, info.Height)
	}
	if !strings.Contains(info.Srcset, "/media/480/foto.png 480w") || !strings.Contains(info.Srcset, "/media/960/foto.png 960w") {
		t.Fatalf("srcset inatteso: %q", info.Srcset)
	}
	if _, ok := m.Info("/media/manca.png"); ok {
		t.Fatal("Info ha accettato un file inesistente")
	}
	if got, ok := m.Info("media/foto.png"); !ok || got.Width != 960 {
		t.Fatal("Info non accetta il link Obsidian media/foto.png")
	}
	if _, ok := m.Info("/media/../../etc/passwd"); ok {
		t.Fatal("Info ha accettato un path non locale")
	}
}

func TestMarkdownImageRewrite(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "media"), 0o755); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 800, 400))
	f, err := os.Create(filepath.Join(dir, "media", "foto.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	f.Close()
	// png.Encode su .jpg: il decoder riconosce il contenuto, basta per il test.

	postDir := filepath.Join(dir, "content", "it", "pensieri")
	if err := os.MkdirAll(postDir, 0o755); err != nil {
		t.Fatal(err)
	}
	md := "---\ntitle: Test\ndate: 2026-12-12\n---\n\n![Foto](/media/foto.jpg)\n"
	if err := os.WriteFile(filepath.Join(postDir, "test.md"), []byte(md), 0o644); err != nil {
		t.Fatal(err)
	}

	m, err := NewMedia(filepath.Join(dir, "media"), filepath.Join(dir, "cache"))
	if err != nil {
		t.Fatal(err)
	}
	c := NewContent(filepath.Join(dir, "content"), m, false)
	posts := c.List("it", "pensieri")
	if len(posts) != 1 {
		t.Fatalf("post attesi 1, trovati %d", len(posts))
	}
	html := string(posts[0].HTML)
	for _, want := range []string{`srcset=`, `/media/480/foto.jpg 480w`, `loading="lazy"`, `width="480"`, `height="240"`} {
		if !strings.Contains(html, want) {
			t.Fatalf("HTML senza %q:\n%s", want, html)
		}
	}
}
