package mjmltemplate

import (
	"os"
	"strings"
	"testing"
)

func TestNumericEntities(t *testing.T) {
	cases := map[string]string{
		"a&nbsp;b&zwnj;&mdash;": "a&#160;b&#8204;&#8212;",
		// The five XML knows, and numeric references, are left for the parser.
		"&amp;&lt;&gt;&quot;&apos;&#39;&#x27;": "&amp;&lt;&gt;&quot;&apos;&#39;&#x27;",
		"&notanentity;":                         "&notanentity;",
		"AT&T":                                  "AT&T",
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
	html, err := Gomjml().Compile(numericEntities(string(src)))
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
