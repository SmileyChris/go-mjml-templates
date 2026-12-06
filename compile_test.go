package mjmltemplate

import (
	"os"
	"strings"
	"testing"
)

func TestNumericEntities(t *testing.T) {
	cases := map[string]string{
		"a&nbsp;b&zwnj;&mdash;": "a&#160;b&#8204;&#8212;",
		// gomjml turns &lt; and &gt; in a tag's content back into < and >, real markup, but
		// leaves a numeric reference as written; so only &amp; stays named.
		"&amp;&lt;&gt;&quot;&apos;": "&amp;&#60;&#62;&#34;&#39;",
		"&#39;&#x27;":               "&#39;&#x27;",
		"&notanentity;":             "&notanentity;",
		"AT&T":                      "AT&T",
	}
	for in, want := range cases {
		if got := numericEntities(in); got != want {
			t.Errorf("numericEntities(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestGomjmlCompilesTheInvoice(t *testing.T) {
	src, err := os.ReadFile("testdata/invoice.mjml")
	if err != nil {
		t.Fatal(err)
	}
	html, err := Gomjml().Compile(shield(string(src)))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Kia ora Sam,",
		"border-radius:8px 8px 0 0",
		"fonts.googleapis.com/css2?family=Manrope",
		"<!--[if mso | IE]>",
		"<title>Tactful invoice INV-0042",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("compiled invoice is missing %q", want)
		}
	}
}

func TestGomjmlReportsBadMJML(t *testing.T) {
	if _, err := Gomjml().Compile("<mjml><mj-body><mj-section>"); err == nil {
		t.Error("expected an error for unclosed MJML")
	}
}

func TestShieldKeepsEscapedMarkupEscapedThroughTheCompiler(t *testing.T) {
	in := "&lt;&#60;&#x3C;&#060;|&gt;&#62;&#x3e;|&amp;&#38;&#x26;|&nbsp;|"
	shielded := shield(in)
	for _, ref := range []string{"&lt;", "&#60;", "&gt;", "&amp;", "&#38;", "&nbsp;"} {
		if strings.Contains(shielded, ref) {
			t.Errorf("shield left %s in %q", ref, shielded)
		}
	}
	want := "&lt;&lt;&lt;&lt;|&gt;&gt;&gt;|&amp;&amp;&amp;|&#160;|���"
	if got := unshield(shielded); got != want {
		t.Errorf("unshield(shield(x)) = %q, want %q", got, want)
	}
}
