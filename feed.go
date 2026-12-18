package main

import (
	"encoding/xml"
	"net/http"
	"time"
)

type sitemapURL struct {
	Loc  string       `xml:"loc"`
	Alts []sitemapAlt `xml:"xhtml:link"`
}

type sitemapAlt struct {
	Rel      string `xml:"rel,attr"`
	Hreflang string `xml:"hreflang,attr"`
	Href     string `xml:"href,attr"`
}

type sitemapRoot struct {
	XMLName xml.Name     `xml:"urlset"`
	Xmlns   string       `xml:"xmlns,attr"`
	Xhtml   string       `xml:"xmlns:xhtml,attr"`
	URLs    []sitemapURL `xml:"url"`
}

func (s *Site) sitemap(w http.ResponseWriter, r *http.Request) {
	entry := func(lang, section, slug string, alts []string) sitemapURL {
		u := sitemapURL{Loc: s.abs(s.path(lang, section, slug))}
		for _, l := range alts {
			u.Alts = append(u.Alts, sitemapAlt{
				Rel:      "alternate",
				Hreflang: l,
				Href:     s.abs(s.path(l, section, slug)),
			})
		}
		return u
	}

	urls := []sitemapURL{
		entry("it", "home", "", []string{"it", "en"}),
		entry("it", "progetti", "", []string{"it", "en"}),
		entry("it", "pensieri", "", []string{"it", "en"}),
		entry("it", "giornale", "", []string{"it", "en"}),
		entry("it", "contatti", "", []string{"it", "en"}),
	}

	for _, section := range []string{"progetti", "pensieri", "giornale"} {
		seen := map[string]bool{}
		for _, lang := range []string{"it", "en"} {
			for _, post := range s.content.List(lang, section) {
				if seen[post.Key] {
					continue
				}
				u := sitemapURL{Loc: s.abs(post.URL)}
				for _, l := range []string{"it", "en"} {
					if tr := s.content.GetKey(l, section, post.Key); tr != nil {
						u.Alts = append(u.Alts, sitemapAlt{Rel: "alternate", Hreflang: l, Href: s.abs(tr.URL)})
					}
				}
				urls = append(urls, u)
				seen[post.Key] = true
			}
		}
	}

	for _, def := range sitePages {
		u := sitemapURL{}
		for _, l := range []string{"it", "en"} {
			if s.content.GetKey(l, "pagine", def.Key) == nil {
				continue
			}
			loc := s.abs(pageURL(l, def.Key))
			if u.Loc == "" {
				u.Loc = loc
			}
			u.Alts = append(u.Alts, sitemapAlt{Rel: "alternate", Hreflang: l, Href: loc})
		}
		if u.Loc != "" {
			urls = append(urls, u)
		}
	}

	root := sitemapRoot{
		Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9",
		Xhtml: "http://www.w3.org/1999/xhtml",
		URLs:  urls,
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	_, _ = w.Write([]byte(xml.Header))
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	_ = enc.Encode(root)
}

type rssAlt struct {
	URL string `xml:"url,attr"`
}

type rssRoot struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	Description string    `xml:"description"`
	Language    string    `xml:"language"`
	Items       []rssItem `xml:"item"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	PubDate     string `xml:"pubDate"`
	Description string `xml:"description"`
}

func (s *Site) rss(lang string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		section := "pensieri"
		title := s.cfg.Name + " — Pensieri"
		desc := "Pensieri e opinioni di " + s.cfg.Name
		if lang == "en" {
			title = s.cfg.Name + " — Thoughts"
			desc = "Thoughts and opinions by " + s.cfg.Name
		}
		ch := rssChannel{
			Title:       title,
			Link:        s.abs(sectionPath(lang, section)),
			Description: desc,
			Language:    lang,
		}
		for _, post := range s.content.List(lang, section) {
			ch.Items = append(ch.Items, rssItem{
				Title:       post.Title,
				Link:        s.abs(post.URL),
				GUID:        s.abs(post.URL),
				PubDate:     rssDate(post.Date),
				Description: post.Summary,
			})
		}
		w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
		_, _ = w.Write([]byte(xml.Header))
		enc := xml.NewEncoder(w)
		enc.Indent("", "  ")
		_ = enc.Encode(rssRoot{Version: "2.0", Channel: ch})
	}
}

func rssDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC1123Z)
}

func otherLang(lang string) string {
	if lang == "en" {
		return "it"
	}
	return "en"
}
