package fragmentsgo

import (
	"strings"
	"testing"
)

// bluemonday's AllowImages restricts alt and title to a Paragraph pattern
// that rejects ?, :, & and other punctuation common in real sentences; the
// whole attribute was dropped. Full-sentence alt texts must survive, with
// the HTML writer escaping them.
func TestRenderKeepsAltPunctuation(t *testing.T) {
	p := NewMarkdownParser(SanitizerRelaxedTrustedAuthor)
	cases := []struct {
		name, in, want string
	}{
		{"question mark", `<img src="/a.jpg" alt="Was steht in Venedig, was in München?">`, `alt="Was steht in Venedig, was in München?"`},
		{"colon", `<img src="/a.jpg" alt="Hitler: Aufstieg in München">`, `alt="Hitler: Aufstieg in München"`},
		{"ampersand entity", `<img src="/a.jpg" alt="König Ludwig II. &amp; seine Vorgänger">`, `alt="König Ludwig II. &amp; seine Vorgänger"`},
		{"quotation marks", `<img src="/a.jpg" alt="Die &quot;Scheißbachklamm&quot; in München">`, `alt="Die &#34;Scheißbachklamm&#34; in München"`},
		{"percent and plus", `<img src="/a.jpg" alt="100 % München &amp; Venedig + mehr">`, `alt="100 % München &amp; Venedig + mehr"`},
		{"title with question mark", `<img src="/a.jpg" alt="Bild" title="Wer war das?">`, `title="Wer war das?"`},
		{"empty alt still allowed", `<img src="/a.jpg" alt="">`, `alt=""`},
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

// Allowing any text in alt must not let markup through.
func TestRenderEscapesAltMarkup(t *testing.T) {
	p := NewMarkdownParser(SanitizerRelaxedTrustedAuthor)
	out, err := p.Render([]byte(`<img src="/a.jpg" alt="Bild <script>alert(1)</script> &quot;zu&quot;">`))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "<script>") {
		t.Errorf("alt markup was not escaped: %q", out)
	}
	if !strings.Contains(out, "&lt;script&gt;") {
		t.Errorf("escaped alt text missing: %q", out)
	}
}
