package note

import (
	"html/template"
	"testing"
)

const a = `style="color:#174b64"`

func TestBoldCodeAndLinksAndNothingElse(t *testing.T) {
	n := "*Thanks* for `INV-*1*` <b>x</b>\nBye"
	want := `<p style="margin:0"><strong>Thanks</strong> for ` + codeStyle + `INV-*1*</code> &lt;b&gt;x&lt;/b&gt;<br>Bye</p>`
	if got := string(HTML(n, "#174b64")); got != want {
		t.Errorf("HTML:\n got %s\nwant %s", got, want)
	}
	if got := Text(n); got != "Thanks for INV-*1* <b>x</b>\nBye" {
		t.Errorf("Text: %q", got)
	}
}

func TestBlankLinesStartParagraphs(t *testing.T) {
	want := `<p style="margin:0 0 14px">One</p><p style="margin:0">Two</p>`
	if got := string(HTML("One\n\n\nTwo", "#174b64")); got != want {
		t.Errorf("got %s", got)
	}
	if got := string(HTML("  \n ", "#174b64")); got != "" {
		t.Errorf("blank note: %q", got)
	}
}

func TestWordLinksTakeOnlyHTTPAndMailto(t *testing.T) {
	n := "[the *plan*](https://x.nz/?a=1&b=2) [bad](javascript:alert(1)) [mail](mailto:a@b.nz)"
	want := `<p style="margin:0"><a href="https://x.nz/?a=1&amp;b=2" ` + a + `>the *plan*</a> [bad](javascript:alert(1)) <a href="mailto:a@b.nz" ` + a + `>mail</a></p>`
	if got := string(HTML(n, "#174b64")); got != want {
		t.Errorf("HTML:\n got %s\nwant %s", got, want)
	}
	if got := Text(n); got != "the *plan* (https://x.nz/?a=1&b=2) [bad](javascript:alert(1)) mail (mailto:a@b.nz)" {
		t.Errorf("Text: %q", got)
	}
	if got := Text("[https://x.nz](https://x.nz)"); got != "https://x.nz" {
		t.Errorf("words that are the address: %q", got)
	}
}

func TestBareAddressesAreLinkedWithoutTheirScheme(t *testing.T) {
	n := "See 'https://x.nz/pay?a=1&b=2'. Or https://x.nz/a."
	want := `<p style="margin:0">See &#39;<a href="https://x.nz/pay?a=1&amp;b=2" ` + a + `>x.nz/pay?a=1&amp;b=2</a>&#39;. Or <a href="https://x.nz/a" ` + a + `>x.nz/a</a>.</p>`
	if got := string(HTML(n, "#174b64")); got != want {
		t.Errorf("HTML:\n got %s\nwant %s", got, want)
	}
	if got := Text(n); got != n {
		t.Errorf("Text: %q", got)
	}
}

func TestTheLinkColourIsEscaped(t *testing.T) {
	if got := string(HTML("https://x.nz", `red" onclick="x`)); got != `<p style="margin:0"><a href="https://x.nz" style="color:red&#34; onclick=&#34;x">x.nz</a></p>` {
		t.Errorf("%s", got)
	}
}

func TestPlainKeepsLineBreaksWithoutMarkup(t *testing.T) {
	in := "*literal* `code` https://x.nz <b>x</b>\r\nLine 2\n\nLine 4"
	want := `*literal* ` + "`code`" + ` https://x.nz &lt;b&gt;x&lt;/b&gt;<br>Line 2<br><br>Line 4`
	if got := string(Plain(in)); got != want {
		t.Errorf("Plain:\n got %s\nwant %s", got, want)
	}
	if got := string(Plain("")); got != "" {
		t.Errorf("empty Plain: %q", got)
	}
}

func TestFuncsForATemplateSet(t *testing.T) {
	f := Funcs()
	html, ok := f["noteHTML"].(func(string, string) template.HTML)
	if !ok || html("*a*", "#000") != `<p style="margin:0"><strong>a</strong></p>` {
		t.Error("noteHTML")
	}
	if plain, ok := f["notePlain"].(func(string) template.HTML); !ok || plain("*a*\nb") != `*a*<br>b` {
		t.Error("notePlain")
	}
	if text, ok := f["noteText"].(func(string) string); !ok || text("*a*") != "a" {
		t.Error("noteText")
	}
}
