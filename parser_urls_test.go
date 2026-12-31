package fragmentsgo

import (
	"strings"
	"testing"
)

// Raw HTML with spaces in image and link URLs used to fail the sanitizer's
// URL check: the src or href was dropped. Authors write such paths, so the
// parser percent-encodes the whitespace instead.
func TestRenderKeepsURLsWithSpaces(t *testing.T) {
	p := NewMarkdownParser(SanitizerRelaxedTrustedAuthor)
	cases := []struct {
		name, in, want string
	}{
		{"image src", `<img src="/images/a b.jpg" alt="Bild">`, `<img src="/images/a%20b.jpg" alt="Bild">`},
		{"several spaces", `<img src="/images/a  b.jpg" alt="x">`, `<img src="/images/a%20%20b.jpg" alt="x">`},
		{"single-quoted src", `<img src='/images/a b.jpg' alt="x">`, `/images/a%20b.jpg`},
		{"link href", `<a href="/docs/a b.pdf">Plan</a>`, `href="/docs/a%20b.pdf"`},
		{"tab and newline removed like browsers do", "<img src=\"/images/a\tb\nc.jpg\" alt=\"x\">", `src="/images/abc.jpg"`},
		{"line break inside file name", "<img src=\"/images/redz\r\n_olympia.jpg\" alt=\"x\">", `src="/images/redz_olympia.jpg"`},
		{"line break before closing quote", "<img src=\"/images/a.jpg\n\" alt=\"x\">", `src="/images/a.jpg"`},
		{"surrounding spaces trimmed", `<img src=" /images/a b.jpg " alt="x">`, `src="/images/a%20b.jpg"`},
		{"image with width attribute", `<img src="/images/a b.jpg" alt="x" width=80%/>`, `src="/images/a%20b.jpg"`},
	}
	for _, c := range cases {
		out, err := p.Render([]byte(c.in))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if !strings.Contains(out, c.want) {
			t.Errorf("%s: output %q lacks %q", c.name, out, c.want)
		}
	}
}

// URLs without whitespace keep their exact spelling, and text outside
// attributes is never touched.
func TestRenderLeavesOtherURLsAlone(t *testing.T) {
	p := NewMarkdownParser(SanitizerRelaxedTrustedAuthor)
	cases := []struct {
		name, in, want string
	}{
		{"plus sign", `<img src="/images/a+b.jpg" alt="x">`, `src="/images/a+b.jpg"`},
		{"encoded space", `<img src="/images/a%20b.jpg" alt="x">`, `src="/images/a%20b.jpg"`},
		{"umlaut", `<img src="/images/ä.jpg" alt="x">`, `src="/images/%C3%A4.jpg"`},
		{"markdown image with angle brackets", `![alt text](</images/a b.jpg>)`, `src="/images/a%20b.jpg"`},
		{"query string", `<a href="/suche?q=a b">Suche</a>`, `q=a%20b`},
		{"text with spaces", `Ein Satz mit vielen Leerzeichen.`, `Ein Satz mit vielen Leerzeichen.`},
	}
	for _, c := range cases {
		out, err := p.Render([]byte(c.in))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if !strings.Contains(out, c.want) {
			t.Errorf("%s: output %q lacks %q", c.name, out, c.want)
		}
	}
	if out, _ := p.Render([]byte("data:image/png;base64,AAAA")); strings.Contains(out, "%20") {
		t.Errorf("data URI text was rewritten: %q", out)
	}
}
