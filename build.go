package main

import (
	"fmt"
	"io"
	"io/fs"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// build scrive in out tutti gli HTML, i feed e le varianti delle immagini.
// Dopo il build il sito non fa alcun lavoro per richiesta: sono file.
func (s *Site) build(out string) error {
	if out == "" {
		out = "dist"
	}
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}

	h := s.routes()
	for _, route := range s.buildRoutes() {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", route, nil))
		if rec.Code != 200 {
			return fmt.Errorf("%s: status %d", route, rec.Code)
		}
		if err := writeFile(outputPath(out, route), rec.Body.Bytes()); err != nil {
			return err
		}
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/__non_esiste", nil))
	if err := writeFile(filepath.Join(out, "404.html"), rec.Body.Bytes()); err != nil {
		return err
	}

	if err := s.buildMedia(out); err != nil {
		return err
	}
	return copyDir("static", filepath.Join(out, "static"))
}

func (s *Site) buildRoutes() []string {
	routes := []string{
		"/", "/en",
		"/progetti", "/en/projects",
		"/pensieri", "/en/thoughts",
		"/giornale", "/en/journal",
		"/contattami", "/en/contact",
		"/sitemap.xml",
		"/pensieri/rss.xml", "/en/thoughts/rss.xml",
	}
	for _, lang := range []string{"it", "en"} {
		for _, section := range []string{"progetti", "pensieri", "giornale"} {
			for _, post := range s.content.List(lang, section) {
				routes = append(routes, post.URL)
			}
		}
		for _, def := range sitePages {
			if s.content.GetKey(lang, "pagine", def.Key) != nil {
				routes = append(routes, pageURL(lang, def.Key))
			}
		}
	}
	return routes
}

// outputPath usa URL puliti senza slash finale: /giornale -> giornale.html.
func outputPath(out, route string) string {
	p := strings.TrimPrefix(route, "/")
	if p == "" {
		return filepath.Join(out, "index.html")
	}
	if filepath.Ext(p) == "" {
		p += ".html"
	}
	return filepath.Join(out, filepath.FromSlash(p))
}

func (s *Site) buildMedia(out string) error {
	return filepath.WalkDir("media", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel("media", path)
		if err != nil {
			return err
		}
		if err := copyFile(path, filepath.Join(out, "media", rel)); err != nil {
			return err
		}
		info, ok := s.media.Info("/media/" + filepath.ToSlash(rel))
		if !ok {
			return nil
		}
		for _, width := range info.Widths {
			generated, err := s.media.generate(path, width)
			if err != nil {
				return err
			}
			if err := copyFile(generated, filepath.Join(out, "media", strconv.Itoa(width), rel)); err != nil {
				return err
			}
		}
		return nil
	})
}

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		return copyFile(path, filepath.Join(dst, rel))
	})
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
