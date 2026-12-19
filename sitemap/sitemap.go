// Package sitemap builds sitemap.xml documents from page URLs.
package sitemap

import (
	"encoding/xml"
	"strings"
	"time"
)

// URLSet is the rendered sitemap document.
type URLSet struct {
	XMLName xml.Name `xml:"urlset"`
	XMLNS   string   `xml:"xmlns,attr"`
	URLs    []entry  `xml:"url"`
}

type entry struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"`
}

// Builder assembles a sitemap.
type Builder struct {
	siteURL string
	set     URLSet
}

// New creates a builder; siteURL prefixes every location.
func New(siteURL string) *Builder {
	return &Builder{siteURL: strings.TrimRight(siteURL, "/"), set: URLSet{XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9"}}
}

// Add appends a path (or absolute URL) to the sitemap.
func (b *Builder) Add(path string) *Builder {
	return b.AddWithLastMod(path, time.Time{})
}

// AddWithLastMod appends a path (or absolute URL) with its last
// modification date (W3C date, YYYY-MM-DD); a zero time omits lastmod.
func (b *Builder) AddWithLastMod(path string, lastMod time.Time) *Builder {
	loc := path
	if !strings.HasPrefix(path, "http://") && !strings.HasPrefix(path, "https://") {
		if !strings.HasPrefix(path, "/") {
			path = "/" + path
		}
		loc = b.siteURL + path
	}
	e := entry{Loc: loc}
	if !lastMod.IsZero() {
		e.LastMod = lastMod.UTC().Format("2006-01-02")
	}
	b.set.URLs = append(b.set.URLs, e)
	return b
}

// AddAll appends multiple paths.
func (b *Builder) AddAll(paths []string) *Builder {
	for _, path := range paths {
		b.Add(path)
	}
	return b
}

// Build returns the assembled URL set.
func (b *Builder) Build() *URLSet {
	return &b.set
}

// Bytes renders the sitemap including the XML header.
func (b *Builder) Bytes() ([]byte, error) {
	data, err := xml.MarshalIndent(&b.set, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), data...), nil
}
