package mjmltemplate

import (
	"errors"
	"fmt"
	"html/template"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
)

// page wraps an MJML body in a whole document with the given title.
func page(title, body string) string {
	return `<mjml><mj-head><mj-title>` + title + `</mj-title></mj-head><mj-body><mj-section><mj-column>` +
		body + `</mj-column></mj-section></mj-body></mjml>`
}

func files(m map[string]string) fstest.MapFS {
	fsys := fstest.MapFS{}
	for name, body := range m {
		fsys[name] = &fstest.MapFile{Data: []byte(body)}
	}
	return fsys
}

func mustSet(t *testing.T, m map[string]string, opts ...Option) *Set {
	t.Helper()
	s, err := New(opts...).ParseFS(files(m), "*")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func mustRender(t *testing.T, s *Set, name string, data any, opts ...RenderOption) Parts {
	t.Helper()
	p, err := s.Render(name, data, opts...)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

type who struct{ Name string }

func TestRenderCompilesTheTemplateThenTheMJML(t *testing.T) {
	s := mustSet(t, map[string]string{
		"hi.mjml": page("Hi", `<mj-text>Hello {{.Name}}</mj-text>`),
		"hi.txt":  "Hello {{.Name}}",
	})
	p := mustRender(t, s, "hi.mjml", who{"Sam"})
	if !strings.Contains(p.HTML, "Hello Sam") || !strings.Contains(p.HTML, "<table") {
		t.Errorf("HTML is not compiled MJML with the name in it:\n%s", p.HTML)
	}
	if strings.Contains(p.HTML, "<mj-text") {
		t.Error("HTML still has MJML tags")
	}
}

func TestSubjectFromTheTitle(t *testing.T) {
	s := mustSet(t, map[string]string{"a.mjml": page("Welcome, {{.Name}}", ""), "a.txt": "x"})
	if got := mustRender(t, s, "a.mjml", who{"Sam"}).Subject; got != "Welcome, Sam" {
		t.Errorf("subject %q", got)
	}
}

func TestSubjectOptionWins(t *testing.T) {
	s := mustSet(t, map[string]string{"a.mjml": page("From the title", ""), "a.txt": "x"})
	if got := mustRender(t, s, "a.mjml", nil, Subject("Given")).Subject; got != "Given" {
		t.Errorf("subject %q", got)
	}
}

func TestNoSubjectIsAnError(t *testing.T) {
	s := mustSet(t, map[string]string{"a.mjml": `<mjml><mj-body></mj-body></mjml>`, "a.txt": "x"})
	if _, err := s.Render("a.mjml", nil); !errors.Is(err, ErrNoSubject) {
		t.Errorf("err = %v, want ErrNoSubject", err)
	}
}

func TestSubjectIsUnescapedAndOnOneLine(t *testing.T) {
	s := mustSet(t, map[string]string{"a.mjml": page("{{.Name}}", ""), "a.txt": "x"})
	got := mustRender(t, s, "a.mjml", who{"Smith & O'Neil\r\nBcc: x@y"}).Subject
	if want := "Smith & O'Neil Bcc: x@y"; got != want {
		t.Errorf("subject %q, want %q", got, want)
	}
}

func TestTextComesFromTheSibling(t *testing.T) {
	s := mustSet(t, map[string]string{"a.mjml": page("S", ""), "a.txt": "Hi {{.Name}}"})
	if got := mustRender(t, s, "a.mjml", who{"Smith & O'Neil"}).Text; got != "Hi Smith & O'Neil" {
		t.Errorf("text %q", got)
	}
}

func TestAPageWithoutASiblingFailsToParse(t *testing.T) {
	_, err := New().ParseFS(files(map[string]string{"a.mjml": page("S", "")}), "*")
	if err == nil || !strings.Contains(err.Error(), "a.txt") {
		t.Errorf("err = %v, want one naming a.txt", err)
	}
}

func TestTextFallbackIsUsedWhenGiven(t *testing.T) {
	fallback := func(html string) (string, error) { return "T:" + html[:5], nil }
	s := mustSet(t, map[string]string{"a.mjml": page("S", "")}, WithTextFallback(fallback))
	if got := mustRender(t, s, "a.mjml", nil).Text; !strings.HasPrefix(got, "T:<") {
		t.Errorf("text %q", got)
	}
}

func TestLayoutAndPartials(t *testing.T) {
	s := mustSet(t, map[string]string{
		"_base.mjml":     `<mjml><mj-head><mj-title>{{block "subject" .}}{{end}}</mj-title></mj-head><mj-body><mj-section><mj-column>{{block "content" .}}{{end}}</mj-column></mj-section></mj-body></mjml>`,
		"_greeting.mjml": `<mj-text>Kia ora {{.Name}},</mj-text>`,
		"_greeting.txt":  `Kia ora {{.Name}},`,
		"invoice.mjml":   `{{define "subject"}}Invoice for {{.Name}}{{end}}{{define "content"}}{{template "_greeting.mjml" .}}<mj-text>Attached.</mj-text>{{end}}{{template "_base.mjml" .}}`,
		"invoice.txt":    `{{template "_greeting.txt" .}} Attached.`,
	})
	if got := s.Names(); len(got) != 1 || got[0] != "invoice.mjml" {
		t.Errorf("Names() = %v", got)
	}
	p := mustRender(t, s, "invoice.mjml", who{"Sam"})
	if p.Subject != "Invoice for Sam" || !strings.Contains(p.HTML, "Kia ora Sam,") || !strings.Contains(p.HTML, "Attached.") {
		t.Errorf("layout not applied: %q\n%s", p.Subject, p.HTML)
	}
	if p.Text != "Kia ora Sam, Attached." {
		t.Errorf("text %q", p.Text)
	}
}

func TestPagesInFoldersKeepTheirPath(t *testing.T) {
	s, err := New().ParseFS(files(map[string]string{
		"email/_g.mjml": `<mj-text>g</mj-text>`, "email/a.mjml": page("S", `{{template "_g.mjml" .}}`), "email/a.txt": "x",
	}), "email/*")
	if err != nil {
		t.Fatal(err)
	}
	mustRender(t, s, "email/a.mjml", nil)
}

func TestMissingPartialFailsToParse(t *testing.T) {
	_, err := New().ParseFS(files(map[string]string{
		"a.mjml": page("S", `{{template "_nope.mjml" .}}`), "a.txt": "x",
	}), "*")
	if err == nil || !strings.Contains(err.Error(), "_nope.mjml") {
		t.Errorf("err = %v, want one naming _nope.mjml", err)
	}
	// //go:embed of a directory skips files starting with "_": the error says how to keep them.
	if err == nil || !strings.Contains(err.Error(), "//go:embed") {
		t.Errorf("err = %v, want a hint about //go:embed", err)
	}
	_, err = New().ParseFS(files(map[string]string{
		"a.mjml": page("S", ""), "a.txt": `{{if true}}{{template "_nope.txt" .}}{{end}}`,
	}), "*")
	if err == nil || !strings.Contains(err.Error(), "_nope.txt") {
		t.Errorf("err = %v, want one naming _nope.txt", err)
	}
}

func TestLinksAreAbsolute(t *testing.T) {
	m := map[string]string{
		"a.mjml": page("S", `<mj-button href="/a">Go</mj-button><mj-text>{{mjmlBase}}</mj-text>`),
		"a.txt":  "{{mjmlBase}}/a",
	}
	p := mustRender(t, mustSet(t, m, WithBaseURL("https://x.nz")), "a.mjml", nil)
	if !strings.Contains(p.HTML, `href="https://x.nz/a"`) || p.Text != "https://x.nz/a" {
		t.Errorf("set base not applied: %q\n%s", p.Text, p.HTML)
	}
	p = mustRender(t, mustSet(t, m, WithBaseURL("https://x.nz")), "a.mjml", nil, BaseURL("https://y.nz"))
	if !strings.Contains(p.HTML, `href="https://y.nz/a"`) || p.Text != "https://y.nz/a" {
		t.Errorf("render base should win: %q", p.Text)
	}
	p = mustRender(t, mustSet(t, m), "a.mjml", nil)
	if !strings.Contains(p.HTML, `href="/a"`) || p.Text != "/a" {
		t.Errorf("no base should leave links relative: %q", p.Text)
	}
}

func TestUnsafeValuesAreEscaped(t *testing.T) {
	s := mustSet(t, map[string]string{
		"a.mjml": page("S", `<mj-button href="{{.Link}}">{{.Text}}</mj-button><mj-text>{{.Text}}</mj-text><mj-table><tr><td>{{.Text}}</td></tr></mj-table><mj-image src="/a.png" alt="{{.Quote}}" />`),
		"a.txt":  "x",
	})
	p := mustRender(t, s, "a.mjml", map[string]string{
		"Link": "javascript:alert(1)", "Text": "<script>x</script>", "Quote": `" onload="alert(1)`,
	})
	if strings.Contains(p.HTML, "javascript:") {
		t.Error("javascript: URL survived")
	}
	if strings.Contains(p.HTML, "<script>") || strings.Contains(p.HTML, "</script>") {
		t.Errorf("script tag was not escaped:\n%s", p.HTML)
	}
	if strings.Contains(p.HTML, `" onload="`) {
		t.Error("a quote broke out of an attribute")
	}
}

func TestNamedEntitiesInTemplatesCompile(t *testing.T) {
	s := mustSet(t, map[string]string{"a.mjml": page("S", `<mj-text>a&nbsp;b&mdash;c&zwnj;</mj-text>`), "a.txt": "x"})
	mustRender(t, s, "a.mjml", nil)
}

func TestWithFuncsReachesBothParts(t *testing.T) {
	funcs := template.FuncMap{"shout": strings.ToUpper}
	s := mustSet(t, map[string]string{"a.mjml": page("{{shout .Name}}", ""), "a.txt": "{{shout .Name}}"}, WithFuncs(funcs))
	p := mustRender(t, s, "a.mjml", who{"sam"})
	if p.Subject != "SAM" || p.Text != "SAM" {
		t.Errorf("%q %q", p.Subject, p.Text)
	}
}

func TestRenderTwiceAndConcurrently(t *testing.T) {
	s := mustSet(t, map[string]string{"a.mjml": page("S", `<mj-button href="/a">Go</mj-button>`), "a.txt": "{{mjmlBase}}"})
	mustRender(t, s, "a.mjml", nil)
	mustRender(t, s, "a.mjml", nil)
	var wg sync.WaitGroup
	errs := make(chan error, 20)
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			base := fmt.Sprintf("https://%c.nz", 'a'+i%2)
			p, err := s.Render("a.mjml", nil, BaseURL(base))
			if err == nil && (p.Text != base || !strings.Contains(p.HTML, base+"/a")) {
				err = fmt.Errorf("render with %s got %q", base, p.Text)
			}
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Error(err)
		}
	}
}

func TestUnknownPage(t *testing.T) {
	s := mustSet(t, map[string]string{"a.mjml": page("S", ""), "a.txt": "x"})
	if _, err := s.Render("nope.mjml", nil); err == nil || !strings.Contains(err.Error(), "nope.mjml") {
		t.Errorf("err = %v", err)
	}
}

func TestParseFromStrings(t *testing.T) {
	s, err := New().Parse("hello.mjml", page("Hello {{.Name}}", ""), "Hello {{.Name}}")
	if err != nil {
		t.Fatal(err)
	}
	p := mustRender(t, s, "hello.mjml", who{"Sam"})
	if p.Subject != "Hello Sam" || p.Text != "Hello Sam" {
		t.Errorf("%q %q", p.Subject, p.Text)
	}
	if _, err := New().Parse("bare.mjml", page("S", ""), ""); err == nil {
		t.Error("a string page with no text and no fallback should fail")
	}
}

func TestMustPanicsOnAnError(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Must did not panic")
		}
	}()
	Must(New().ParseFS(files(map[string]string{"a.mjml": page("S", "")}), "*"))
}

func TestQuotesStayInsideAttributes(t *testing.T) {
	bodies := []string{
		`<mj-button><span title="{{.V}}">x</span></mj-button>`,
		`<mj-table><tr><td><a title="{{.V}}">x</a></td></tr></mj-table>`,
		`<mj-text color="{{.V}}">x</mj-text>`,
		`<mj-button background-color="{{.V}}">x</mj-button>`,
		`<mj-text><span title="{{.V}}">x</span></mj-text>`,
	}
	for _, body := range bodies {
		for _, v := range []string{`" onmouseover="alert(1)`, `' onmouseover='alert(1)`} {
			s := mustSet(t, map[string]string{"a.mjml": page("S", body), "a.txt": "x"})
			p := mustRender(t, s, "a.mjml", map[string]string{"V": v})
			if strings.Contains(p.HTML, `" onmouseover="`) || strings.Contains(p.HTML, `' onmouseover='`) {
				t.Errorf("%s with %s: a quote broke out of the attribute", body, v)
			}
		}
	}
	section := `<mjml><mj-head><mj-title>S</mj-title></mj-head><mj-body><mj-section background-color="{{.V}}"><mj-column css-class="{{.V}}"><mj-text>x</mj-text></mj-column></mj-section></mj-body></mjml>`
	s := mustSet(t, map[string]string{"a.mjml": section, "a.txt": "x"})
	if p := mustRender(t, s, "a.mjml", map[string]string{"V": `" onmouseover="alert(1)`}); strings.Contains(p.HTML, `" onmouseover="`) {
		t.Error("section/column attribute: a quote broke out")
	}
}

func TestSharedFilesParseInNameOrder(t *testing.T) {
	// A later shared file's {{define}} replaces an earlier one's, every time.
	for range 50 {
		s := mustSet(t, map[string]string{
			"_base.mjml":    page("S", `<mj-text>{{block "footer" .}}BASE{{end}}</mj-text>`),
			"_branded.mjml": `{{define "footer"}}BRAND{{end}}{{template "_base.mjml" .}}`,
			"a.mjml":        `{{template "_branded.mjml" .}}`,
			"a.txt":         "x",
		})
		if p := mustRender(t, s, "a.mjml", nil); !strings.Contains(p.HTML, "BRAND") {
			t.Fatal("the base's footer won")
		}
	}
}

func TestControlCharactersDontBreakTheRender(t *testing.T) {
	s := mustSet(t, map[string]string{"a.mjml": page("S", `<mj-text>{{.V}}</mj-text><mj-button>{{.V}}</mj-button>`), "a.txt": "x"})
	if _, err := s.Render("a.mjml", map[string]string{"V": "a\x01b\vc\x1fd￾e\tf"}); err != nil {
		t.Error(err)
	}
}

func TestEscapingErrorsFailAtParse(t *testing.T) {
	_, err := New().ParseFS(files(map[string]string{"a.mjml": page("S", `{{if .X}}<a href="/a{{end}}">x</a>`), "a.txt": "x"}), "*")
	if err == nil {
		t.Error("an html/template escaping error should fail at ParseFS")
	}
	// A page that only fails on its data still parses.
	if _, err := New().ParseFS(files(map[string]string{"a.mjml": page("S", `{{.X.Y}}`), "a.txt": "x"}), "*"); err != nil {
		t.Errorf("data-dependent page failed to parse: %v", err)
	}
}
