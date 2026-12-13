package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/disintegration/imaging"
)

var imageWidths = []int{480, 960, 1600}

type ImageInfo struct {
	Src    string
	Srcset string
	Widths []int
	Width  int
	Height int
}

type Media struct {
	srcDir   string
	cacheDir string
	mu       sync.Mutex
}

func NewMedia(srcDir, cacheDir string) (*Media, error) {
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return nil, err
	}
	return &Media{srcDir: srcDir, cacheDir: cacheDir}, nil
}

func (m *Media) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/media/")
	if rest == "" || !filepath.IsLocal(rest) {
		http.NotFound(w, r)
		return
	}
	parts := strings.Split(rest, "/")
	switch len(parts) {
	case 1:
		m.serveOriginal(w, r, parts[0])
	case 2:
		width, err := strconv.Atoi(parts[0])
		if err != nil || width <= 0 {
			http.NotFound(w, r)
			return
		}
		m.serveVariant(w, r, parts[1], width)
	default:
		http.NotFound(w, r)
	}
}

func (m *Media) serveOriginal(w http.ResponseWriter, r *http.Request, name string) {
	f, err := os.Open(filepath.Join(m.srcDir, name))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || st.IsDir() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=86400")
	http.ServeContent(w, r, name, st.ModTime(), f)
}

func (m *Media) serveVariant(w http.ResponseWriter, r *http.Request, name string, width int) {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg", ".png":
	default:
		m.serveOriginal(w, r, name)
		return
	}
	dst, err := m.generate(filepath.Join(m.srcDir, name), width)
	if err != nil {
		log.Printf("media: %s: %v", name, err)
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(dst)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeContent(w, r, filepath.Base(dst), st.ModTime(), f)
}

func (m *Media) generate(src string, width int) (string, error) {
	st, err := os.Stat(src)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%d|%d|%d", src, st.ModTime().UnixNano(), st.Size(), width)))
	ext := strings.ToLower(filepath.Ext(src))
	dst := filepath.Join(m.cacheDir, hex.EncodeToString(sum[:8])+ext)
	if _, err := os.Stat(dst); err == nil {
		return dst, nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if _, err := os.Stat(dst); err == nil {
		return dst, nil
	}
	img, err := imaging.Open(src, imaging.AutoOrientation(true))
	if err != nil {
		return "", err
	}
	if width < img.Bounds().Dx() {
		img = imaging.Resize(img, width, 0, imaging.Lanczos)
	}
	tmp, err := os.CreateTemp(m.cacheDir, ".tmp-*"+ext)
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	if ext == ".png" {
		err = imaging.Encode(tmp, img, imaging.PNG)
	} else {
		err = imaging.Encode(tmp, img, imaging.JPEG, imaging.JPEGQuality(82))
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return "", err
	}
	if err := os.Rename(tmp.Name(), dst); err != nil {
		return "", err
	}
	return dst, nil
}

// Info calcola srcset e dimensioni per un'immagine referenziata come /media/file.jpg.
// Accetta anche media/file.jpg, forma usata da Obsidian con "percorso assoluto nel vault".
func (m *Media) Info(publicPath string) (ImageInfo, bool) {
	name, ok := strings.CutPrefix(publicPath, "/media/")
	if !ok {
		name, ok = strings.CutPrefix(publicPath, "media/")
	}
	if !ok || name == "" || strings.Contains(name, "/") || !filepath.IsLocal(name) {
		return ImageInfo{}, false
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg", ".png":
	default:
		return ImageInfo{}, false
	}
	f, err := os.Open(filepath.Join(m.srcDir, name))
	if err != nil {
		return ImageInfo{}, false
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil || cfg.Width == 0 || cfg.Height == 0 {
		return ImageInfo{}, false
	}

	widths := make([]int, 0, len(imageWidths))
	for _, w := range imageWidths {
		if w <= cfg.Width {
			widths = append(widths, w)
		}
	}
	if len(widths) == 0 {
		widths = []int{cfg.Width}
	}

	escaped := url.PathEscape(name)
	srcset := make([]string, 0, len(widths))
	for _, w := range widths {
		srcset = append(srcset, fmt.Sprintf("/media/%d/%s %dw", w, escaped, w))
	}
	largest := widths[len(widths)-1]
	return ImageInfo{
		Src:    fmt.Sprintf("/media/%d/%s", largest, escaped),
		Srcset: strings.Join(srcset, ", "),
		Widths: widths,
		Width:  largest,
		Height: int(math.Round(float64(cfg.Height) * float64(largest) / float64(cfg.Width))),
	}, true
}
