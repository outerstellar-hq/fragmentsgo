package sitemap

import (
	"strings"
	"testing"
	"time"
)

func TestBytesWritesLastModOnlyWhenSet(t *testing.T) {
	data, err := New("https://example.com/").
		AddWithLastMod("/tours/a", time.Date(2026, 12, 19, 23, 30, 0, 0, time.UTC)).
		Add("b").
		Bytes()
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{
		"<loc>https://example.com/tours/a</loc>",
		"<lastmod>2026-12-19</lastmod>",
		"<loc>https://example.com/b</loc>",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("sitemap lacks %q:\n%s", want, text)
		}
	}
	if strings.Count(text, "<lastmod>") != 1 {
		t.Errorf("want exactly one lastmod:\n%s", text)
	}
}
