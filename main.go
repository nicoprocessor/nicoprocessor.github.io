package main

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

// Modifica qui i dati del sito (oppure via variabili d'ambiente).
const (
	defaultName   = "Il tuo nome"
	defaultEmail  = "ciao@example.com"
	defaultGitHub = "https://github.com/nicoprocessor"
)

type siteInfo struct {
	Name   string
	Email  string
	GitHub string
}

type Config struct {
	siteInfo
	BaseURL string
	Drafts  bool
}

type Site struct {
	cfg     Config
	content *Content
	media   *Media
	tmpls   map[string]*template.Template
}

type labels struct {
	Projects       string
	Thoughts       string
	Journal        string
	Contact        string
	All            string
	LatestProjects string
	LatestThoughts string
	LatestJournal  string
	BackProjects   string
	BackThoughts   string
	BackJournal    string
	NoContent      string
	NotFound       string
	LangSwitch     string
	More           string
}

type pageData struct {
	Site        siteInfo
	Lang        string
	Home        string
	T           labels
	Title       string
	Description string
	Canonical   string
	RSS         string
	Nav         []navLink
	More        []navLink
	MoreActive  bool
	Alternates  []altLink
	LangSwitch  navLink
	Year        int
	Data        any
}

type navLink struct {
	Label  string
	URL    string
	Active bool
}

type altLink struct {
	Lang string
	URL  string
}

func labelsFor(lang string) labels {
	if lang == "en" {
		return labels{
			Projects:       "Projects",
			Thoughts:       "Thoughts",
			Journal:        "Journal",
			Contact:        "Contact",
			All:            "All",
			LatestProjects: "Selected projects",
			LatestThoughts: "Recent thoughts",
			LatestJournal:  "Journal",
			BackProjects:   "All projects",
			BackThoughts:   "All thoughts",
			BackJournal:    "All journal entries",
			NoContent:      "Nothing here yet.",
			NotFound:       "Page not found",
			LangSwitch:     "Italiano",
			More:           "More",
		}
	}
	return labels{
		Projects:       "Progetti",
		Thoughts:       "Pensieri",
		Journal:        "Giornale",
		Contact:        "Contattami",
		All:            "Tutti",
		LatestProjects: "Progetti scelti",
		LatestThoughts: "Pensieri recenti",
		LatestJournal:  "Giornale",
		BackProjects:   "Tutti i progetti",
		BackThoughts:   "Tutti i pensieri",
		BackJournal:    "Tutto il giornale",
		NoContent:      "Ancora niente qui.",
		NotFound:       "Pagina non trovata",
		LangSwitch:     "English",
		More:           "Altro",
	}
}

func homePath(lang string) string {
	if lang == "en" {
		return "/en"
	}
	return "/"
}

func contactPath(lang string) string {
	if lang == "en" {
		return "/en/contact"
	}
	return "/contattami"
}

func sectionPath(lang, section string) string {
	if lang == "en" {
		switch section {
		case "progetti":
			return "/en/projects"
		case "pensieri":
			return "/en/thoughts"
		case "giornale":
			return "/en/journal"
		}
		return "/en"
	}
	switch section {
	case "progetti", "pensieri", "giornale":
		return "/" + section
	}
	return "/"
}

// Pagine singole in content/<lang>/pagine/<Key>.md. Lo slug può cambiare per lingua.
type pageDef struct {
	Key string
	IT  string
	EN  string
}

var sitePages = []pageDef{
	{Key: "chi-sono", IT: "/chi-sono", EN: "/en/about"},
	{Key: "ora", IT: "/ora", EN: "/en/now"},
	{Key: "colophon", IT: "/colophon", EN: "/en/colophon"},
}

func pageURL(lang, key string) string {
	for _, p := range sitePages {
		if p.Key == key {
			if lang == "en" {
				return p.EN
			}
			return p.IT
		}
	}
	return homePath(lang)
}

func (s *Site) path(lang, section, slug string) string {
	switch section {
	case "home":
		return homePath(lang)
	case "contatti":
		return contactPath(lang)
	}
	p := sectionPath(lang, section)
	if slug != "" {
		return p + "/" + slug
	}
	return p
}

func (s *Site) abs(p string) string {
	base := strings.TrimRight(s.cfg.BaseURL, "/")
	if p == "/" {
		return base + "/"
	}
	return base + p
}

func (s *Site) newPage(lang, section, slug string) *pageData {
	t := labelsFor(lang)
	p := &pageData{
		Site: s.cfg.siteInfo,
		Lang: lang,
		Home: homePath(lang),
		T:    t,
		Year: time.Now().Year(),
		RSS:  sectionPath(lang, "pensieri") + "/rss.xml",
		Nav: []navLink{
			{Label: t.Projects, URL: sectionPath(lang, "progetti"), Active: section == "progetti"},
			{Label: t.Thoughts, URL: sectionPath(lang, "pensieri"), Active: section == "pensieri"},
			{Label: t.Journal, URL: sectionPath(lang, "giornale"), Active: section == "giornale"},
		},
	}
	for _, def := range sitePages {
		if post := s.content.GetKey(lang, "pagine", def.Key); post != nil {
			p.More = append(p.More, navLink{
				Label:  post.Title,
				URL:    pageURL(lang, def.Key),
				Active: section == "pagine" && slug == def.Key,
			})
		}
	}
	p.More = append(p.More, navLink{Label: t.Contact, URL: contactPath(lang), Active: section == "contatti"})
	p.MoreActive = section == "pagine" || section == "contatti"

	other := "en"
	if lang == "en" {
		other = "it"
	}

	if section == "pagine" {
		p.Canonical = s.abs(pageURL(lang, slug))
		p.Alternates = []altLink{{Lang: lang, URL: p.Canonical}}
		otherURL := s.abs(homePath(other))
		if s.content.GetKey(other, "pagine", slug) != nil {
			otherURL = s.abs(pageURL(other, slug))
			p.Alternates = append(p.Alternates, altLink{Lang: other, URL: otherURL})
		}
		p.LangSwitch = navLink{Label: t.LangSwitch, URL: otherURL}
		return p
	}

	p.Canonical = s.abs(s.path(lang, section, slug))
	p.Alternates = []altLink{{Lang: lang, URL: p.Canonical}}

	equivalent := slug == ""
	otherURL := s.abs(sectionPath(other, section))
	if slug == "" {
		otherURL = s.abs(s.path(other, section, ""))
	} else if post := s.content.Get(lang, section, slug); post != nil {
		if translated := s.content.GetKey(other, section, post.Key); translated != nil {
			equivalent = true
			otherURL = s.abs(s.path(other, section, translated.Slug))
		}
	}
	if equivalent {
		p.Alternates = append(p.Alternates, altLink{Lang: other, URL: otherURL})
	}
	p.LangSwitch = navLink{Label: t.LangSwitch, URL: otherURL}
	return p
}

func (s *Site) render(w http.ResponseWriter, status int, name string, p *pageData) {
	var buf bytes.Buffer
	if err := s.tmpls[name].ExecuteTemplate(&buf, "layout", p); err != nil {
		log.Printf("render %s: %v", name, err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

type homeData struct {
	Name               string
	Role               string
	Avatar             string
	AvatarSrcset       string
	Bio                template.HTML
	Tagline            string
	Email              string
	GitHub             string
	ProjectsURL        string
	ThoughtsURL        string
	JournalURL         string
	ContactURL         string
	Projects, Thoughts []*Post
	Journal            []*Post
}

func (s *Site) home(lang string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p := s.newPage(lang, "home", "")
		d := &homeData{
			Name:        s.cfg.Name,
			Email:       s.cfg.Email,
			GitHub:      s.cfg.GitHub,
			ProjectsURL: sectionPath(lang, "progetti"),
			ThoughtsURL: sectionPath(lang, "pensieri"),
			JournalURL:  sectionPath(lang, "giornale"),
			ContactURL:  contactPath(lang),
			Projects:    limit(s.content.List(lang, "progetti"), 3),
			Thoughts:    limit(s.content.List(lang, "pensieri"), 3),
			Journal:     limit(s.content.List(lang, "giornale"), 3),
		}
		if home := s.content.GetKey(lang, "pagine", "home"); home != nil {
			if home.Title != "" {
				d.Name = home.Title
			}
			d.Role = home.Role
			d.Bio = home.HTML
			if home.Avatar != "" {
				if info, ok := s.media.Info(home.Avatar); ok {
					d.Avatar = info.Src
					d.AvatarSrcset = info.Srcset
				}
			}
			if home.Summary != "" {
				p.Description = home.Summary
			}
		}
		if lang == "en" {
			p.Title = d.Name + " — personal site"
			if p.Description == "" {
				p.Description = "Projects, thoughts and opinions by " + d.Name + "."
			}
			d.Tagline = "I write software. This is where I keep projects and thoughts."
		} else {
			p.Title = d.Name + " — sito personale"
			if p.Description == "" {
				p.Description = "Progetti, pensieri e opinioni di " + d.Name + "."
			}
			d.Tagline = "Scrivo software. Qui raccolgo progetti e pensieri."
		}
		p.Data = d
		s.render(w, http.StatusOK, "home", p)
	}
}

type pageDataContent struct {
	Post *Post
}

func (s *Site) page(lang, key string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		post := s.content.GetKey(lang, "pagine", key)
		if post == nil {
			s.renderNotFound(w, r, lang)
			return
		}
		p := s.newPage(lang, "pagine", key)
		p.Title = post.Title + " — " + s.cfg.Name
		p.Description = post.Summary
		p.Data = &pageDataContent{Post: post}
		s.render(w, http.StatusOK, "page", p)
	}
}

type listData struct {
	Heading string
	Intro   string
	Posts   []*Post
}

func (s *Site) list(lang, section string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		t := labelsFor(lang)
		p := s.newPage(lang, section, "")
		d := &listData{Posts: s.content.List(lang, section)}
		switch section {
		case "progetti":
			d.Heading = t.Projects
		case "giornale":
			d.Heading = t.Journal
		default:
			d.Heading = t.Thoughts
		}
		if lang == "en" {
			switch section {
			case "progetti":
				d.Intro = "Things I built, with the occasional note about how."
			case "giornale":
				d.Intro = "Short notes, in order."
			default:
				d.Intro = "Notes, opinions and things I am still thinking through."
			}
			p.Title = d.Heading + " — " + s.cfg.Name
		} else {
			switch section {
			case "progetti":
				d.Intro = "Cose che ho costruito, con ogni tanto una nota su come."
			case "giornale":
				d.Intro = "Appunti brevi, in ordine."
			default:
				d.Intro = "Note, opinioni e cose che sto ancora pensando."
			}
			p.Title = d.Heading + " — " + s.cfg.Name
		}
		p.Description = d.Intro
		p.Data = d
		s.render(w, http.StatusOK, "list", p)
	}
}

type postData struct {
	Post      *Post
	BackURL   string
	BackLabel string
}

func (s *Site) post(lang, section string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slug := r.PathValue("slug")
		post := s.content.Get(lang, section, slug)
		if post == nil {
			s.renderNotFound(w, r, lang)
			return
		}
		t := labelsFor(lang)
		p := s.newPage(lang, section, slug)
		p.Title = post.Title + " — " + s.cfg.Name
		p.Description = post.Summary
		d := &postData{Post: post, BackURL: sectionPath(lang, section)}
		switch section {
		case "progetti":
			d.BackLabel = t.BackProjects
		case "giornale":
			d.BackLabel = t.BackJournal
		default:
			d.BackLabel = t.BackThoughts
		}
		p.Data = d
		s.render(w, http.StatusOK, "post", p)
	}
}

type contactData struct {
	Intro       string
	GitHubLabel string
}

func (s *Site) contact(lang string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p := s.newPage(lang, "contatti", "")
		d := &contactData{}
		if lang == "en" {
			p.Title = "Contact — " + s.cfg.Name
			p.Description = "How to reach " + s.cfg.Name + "."
			d.Intro = "The fastest way is email. I read everything, I answer when I can."
			d.GitHubLabel = "Elsewhere"
		} else {
			p.Title = "Contattami — " + s.cfg.Name
			p.Description = "Come raggiungere " + s.cfg.Name + "."
			d.Intro = "Il modo più veloce è l'email. Leggo tutto, rispondo quando posso."
			d.GitHubLabel = "Altrove"
		}
		p.Data = d
		s.render(w, http.StatusOK, "contatti", p)
	}
}

func (s *Site) renderNotFound(w http.ResponseWriter, r *http.Request, lang string) {
	t := labelsFor(lang)
	p := s.newPage(lang, "home", "")
	p.Title = t.NotFound + " — " + s.cfg.Name
	p.Description = t.NotFound
	p.Canonical = s.abs(r.URL.Path)
	p.Alternates = nil
	s.render(w, http.StatusNotFound, "404", p)
}

func (s *Site) notFound(w http.ResponseWriter, r *http.Request) {
	if p := r.URL.Path; p != "/" && strings.HasSuffix(p, "/") {
		http.Redirect(w, r, strings.TrimRight(p, "/"), http.StatusMovedPermanently)
		return
	}
	lang := "it"
	if strings.HasPrefix(r.URL.Path, "/en/") || r.URL.Path == "/en" {
		lang = "en"
	}
	s.renderNotFound(w, r, lang)
}

func (s *Site) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.home("it"))
	mux.HandleFunc("GET /en", s.home("en"))

	mux.HandleFunc("GET /progetti", s.list("it", "progetti"))
	mux.HandleFunc("GET /progetti/{slug}", s.post("it", "progetti"))
	mux.HandleFunc("GET /pensieri", s.list("it", "pensieri"))
	mux.HandleFunc("GET /pensieri/{slug}", s.post("it", "pensieri"))
	mux.HandleFunc("GET /giornale", s.list("it", "giornale"))
	mux.HandleFunc("GET /giornale/{slug}", s.post("it", "giornale"))
	mux.HandleFunc("GET /contattami", s.contact("it"))

	mux.HandleFunc("GET /en/projects", s.list("en", "progetti"))
	mux.HandleFunc("GET /en/projects/{slug}", s.post("en", "progetti"))
	mux.HandleFunc("GET /en/thoughts", s.list("en", "pensieri"))
	mux.HandleFunc("GET /en/thoughts/{slug}", s.post("en", "pensieri"))
	mux.HandleFunc("GET /en/journal", s.list("en", "giornale"))
	mux.HandleFunc("GET /en/journal/{slug}", s.post("en", "giornale"))
	mux.HandleFunc("GET /en/contact", s.contact("en"))

	for _, def := range sitePages {
		mux.HandleFunc("GET "+def.IT, s.page("it", def.Key))
		mux.HandleFunc("GET "+def.EN, s.page("en", def.Key))
	}

	mux.HandleFunc("GET /sitemap.xml", s.sitemap)
	mux.HandleFunc("GET /pensieri/rss.xml", s.rss("it"))
	mux.HandleFunc("GET /en/thoughts/rss.xml", s.rss("en"))

	mux.Handle("GET /media/", s.media)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	mux.HandleFunc("/", s.notFound)
	return withSecurityHeaders(mux)
}

func withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

func limit(posts []*Post, n int) []*Post {
	if len(posts) <= n {
		return posts
	}
	return posts[:n]
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func loadConfig() Config {
	base := os.Getenv("SITE_URL")
	if base == "" {
		base = "http://localhost:8080"
	}
	return Config{
		siteInfo: siteInfo{
			Name:   envOr("SITE_NAME", defaultName),
			Email:  envOr("SITE_EMAIL", defaultEmail),
			GitHub: envOr("SITE_GITHUB", defaultGitHub),
		},
		BaseURL: base,
		Drafts:  os.Getenv("DRAFTS") == "1",
	}
}

func (s *Site) loadTemplates() {
	s.tmpls = map[string]*template.Template{}
	for _, name := range []string{"home", "list", "post", "page", "contatti", "404"} {
		s.tmpls[name] = template.Must(template.ParseFiles("templates/layout.html", "templates/"+name+".html"))
	}
}

func main() {
	cfg := loadConfig()
	media, err := NewMedia("media", ".cache/media")
	if err != nil {
		log.Fatal(err)
	}
	site := &Site{
		cfg:     cfg,
		content: NewContent("content", media, cfg.Drafts),
		media:   media,
	}
	site.loadTemplates()

	if len(os.Args) > 1 && os.Args[1] == "build" {
		out := "dist"
		if len(os.Args) > 2 {
			out = os.Args[2]
		}
		if err := site.build(out); err != nil {
			log.Fatal(err)
		}
		log.Printf("build completata in %s (base %s)", out, cfg.BaseURL)
		return
	}

	addr := envOr("ADDR", ":8080")
	log.Printf("sito su http://localhost%s (base %s)", addr, cfg.BaseURL)
	srv := &http.Server{
		Addr:              addr,
		Handler:           site.routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}
