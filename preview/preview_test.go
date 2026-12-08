package preview

import (
	"errors"
	"html/template"
	"regexp"
	"slices"
	"strings"
	"testing"
)

type tabState struct {
	name string
	open bool
}

var radio = regexp.MustCompile(`<input type="radio"[^>]*data-tab="(\w+)"( checked)?>`)

func tabsOf(body string) []tabState {
	var out []tabState
	for _, m := range radio.FindAllStringSubmatch(body, -1) {
		out = append(out, tabState{m[1], m[2] != ""})
	}
	return out
}

func namesOf(body string) []string {
	var out []string
	for _, s := range tabsOf(body) {
		out = append(out, s.name)
	}
	return out
}

func openOf(body string) string {
	for _, s := range tabsOf(body) {
		if s.open {
			return s.name
		}
	}
	return ""
}

func rowTarget(body string) string {
	if m := regexp.MustCompile(`<label class="mp-row" for="[^"]*-(\w+)">`).FindStringSubmatch(body); m != nil {
		return m[1]
	}
	return ""
}

func msg() Message {
	return Message{
		From: "a@b.test", To: []string{"c@d.test"}, Subject: "Mine", Text: "t",
		HTML: "<html><head></head><body>x</body></html>",
	}
}

func render(t *testing.T, m Message, o Options) string {
	t.Helper()
	out, err := Fragment(m, o)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func pre(body string) string {
	return strings.SplitN(strings.SplitN(body, "<pre>", 2)[1], "</pre>", 2)[0]
}

func TestAFragmentIsMarkupNotADocument(t *testing.T) {
	body := render(t, msg(), Options{})
	if strings.Contains(body, "<html") || !strings.HasPrefix(body, `<div class="mjml-preview"`) {
		t.Errorf("not a fragment: %.80s", body)
	}
}

func TestTheMessageIsReadFromItselfAndEscaped(t *testing.T) {
	m := msg()
	m.Subject, m.To, m.Bcc = "<b>Hi</b> & co", []string{"x@y.test", "z@y.test"}, []string{"me@y.test"}
	body := render(t, m, Options{})
	for _, want := range []string{"&lt;b&gt;Hi&lt;/b&gt; &amp; co", "x@y.test, z@y.test", "<dt>Bcc</dt><dd>me@y.test</dd>", "a@b.test"} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestAnHTMLOnlyMessageHasNoTextTab(t *testing.T) {
	m := msg()
	m.Text, m.HTML = "", "<p>only html</p>"
	body := render(t, m, Options{})
	if slices.Contains(namesOf(body), "text") || !strings.Contains(body, "&lt;p&gt;only html&lt;/p&gt;") || strings.Contains(body, "<pre>") {
		t.Errorf("tabs %v", namesOf(body))
	}
}

func TestATextOnlyMessageWithoutTheInboxIsOneTabAndTheRowIsHidden(t *testing.T) {
	m := msg()
	m.Text, m.HTML = "just text", ""
	body := render(t, m, Options{Inbox: []InboxRow{}})
	if !strings.Contains(body, "<pre>just text</pre>") || !slices.Equal(tabsOf(body), []tabState{{"text", true}}) {
		t.Errorf("tabs %v", tabsOf(body))
	}
	if !strings.Contains(body, `class="mp-tabs mp-single"`) {
		t.Error("tab row not hidden")
	}
}

func TestTabsAreInboxHTMLTextWithTheFirstOpenByDefault(t *testing.T) {
	want := []tabState{{"inbox", true}, {"html", false}, {"text", false}}
	if got := tabsOf(render(t, msg(), Options{})); !slices.Equal(got, want) {
		t.Errorf("%v", got)
	}
	if got := openOf(render(t, msg(), Options{Tab: "text", Tabs: []string{"text", "html"}})); got != "text" {
		t.Errorf("open %q", got)
	}
}

func TestAttachmentsShowNameTypeAndSizeAndLinkOnlyWhenGivenAURL(t *testing.T) {
	m := msg()
	m.Attachments = []Attachment{{"inv.pdf", "application/pdf", 2048}, {"notes.txt", "text/plain", 5}}
	body := render(t, m, Options{AttachmentURLs: map[string]string{"inv.pdf": "/inv.pdf", "notes.txt": "javascript:alert(1)"}})
	if !strings.Contains(body, `<a href="/inv.pdf" target="_blank" rel="noopener" title="application/pdf">inv.pdf · 2.0`+" "+`KB</a>`) {
		t.Error("pdf chip is not a link")
	}
	if !strings.Contains(body, "<span") || !strings.Contains(body, "notes.txt") || strings.Contains(body, "javascript:") {
		t.Error("notes chip should be plain, with no javascript: link")
	}
}

func TestTheInboxHasBlurredPlaceholderNeighboursByDefaultAfterTheMessage(t *testing.T) {
	body := render(t, msg(), Options{})
	if strings.Index(body, "Mine") > strings.Index(body, "Harbour Hardware") || !strings.Contains(body, "Sunday lunch?") {
		t.Error("placeholders missing or before the message")
	}
	if !strings.Contains(body, "mp-p-inbox mp-blur") {
		t.Error("placeholders not blurred")
	}
}

func TestYourOwnInboxRowsReplaceThePlaceholdersUnblurred(t *testing.T) {
	body := render(t, msg(), Options{Inbox: []InboxRow{{"Zed", "Lunch?", "Sunday", "Sep 27"}}})
	if strings.Index(body, "Mine") > strings.Index(body, "Lunch?") || !strings.Contains(body, "Sep 27") || strings.Contains(body, "Harbour Hardware") {
		t.Error("own rows not used")
	}
	if strings.Contains(body, "mp-p-inbox mp-blur") {
		t.Error("own rows blurred")
	}
}

func TestAnEmptyInboxTurnsTheTabOff(t *testing.T) {
	body := render(t, msg(), Options{Inbox: []InboxRow{}})
	after := body[strings.LastIndex(body, "</style>"):]
	if slices.Contains(namesOf(body), "inbox") || strings.Contains(after, "mp-p-inbox") {
		t.Error("inbox still there")
	}
}

func TestTheMessageRowOpensTheHTMLViewOrTheTextWithoutHTML(t *testing.T) {
	if got := rowTarget(render(t, msg(), Options{})); got != "html" {
		t.Errorf("%q", got)
	}
	m := msg()
	m.HTML = ""
	if got := rowTarget(render(t, m, Options{})); got != "text" {
		t.Errorf("%q", got)
	}
	body := render(t, msg(), Options{Tabs: []string{"inbox"}})
	if rowTarget(body) != "" || !strings.Contains(body, `<div class="mp-row">`) {
		t.Error("row links to a tab that is not there")
	}
}

func linked() Message {
	m := msg()
	m.Text = "See https://x.test/a?b=1&c=2 now"
	m.HTML = `<html><head></head><body><a href="https://x.test/go">Go</a></body></html>`
	return m
}

func TestLinksAreOffByDefaultButStillShowWhereTheyPoint(t *testing.T) {
	body := render(t, linked(), Options{})
	// No href at all: a frame's srcdoc resolves even "#" against the host page, so a click would
	// load that page in the frame.
	if !strings.Contains(body, "data-mp-href=&#34;https://x.test/go&#34; title=&#34;https://x.test/go&#34;") {
		t.Errorf("link not disarmed: %s", body[strings.Index(body, "srcdoc"):][:200])
	}
	srcdoc := body[strings.Index(body, "srcdoc="):]
	srcdoc = srcdoc[:strings.Index(srcdoc, "></iframe>")]
	if strings.Contains(srcdoc, " href=") {
		t.Error("a disarmed link still has an href")
	}
	if !strings.Contains(srcdoc, ":where(a[data-mp-href])") {
		t.Error("disarmed links lost their link look")
	}
	if strings.Contains(body, `href="https://x.test/go"`) || strings.Contains(body, "&lt;base") {
		t.Error("live link or base")
	}
	if !strings.Contains(body, `sandbox=""`) || strings.Contains(pre(body), "<a ") {
		t.Error("sandbox or text links")
	}
}

func TestLinksOnMakesThemLiveInANewTabInBothParts(t *testing.T) {
	body := render(t, linked(), Options{Links: true})
	if !strings.Contains(body, "href=&#34;https://x.test/go&#34;") || !strings.Contains(body, "&lt;base target=&#34;_blank&#34;&gt;") {
		t.Error("html links not live")
	}
	if !strings.Contains(pre(body), `href="https://x.test/a?b=1&amp;c=2"`) || !strings.Contains(pre(body), `target="_blank" rel="noopener"`) {
		t.Errorf("text links not live: %s", pre(body))
	}
	if !strings.Contains(body, `sandbox="allow-popups allow-popups-to-escape-sandbox"`) {
		t.Error("sandbox")
	}
}

func TestAScriptInTheTextStaysInertWithLinksOn(t *testing.T) {
	m := msg()
	m.Text = "<script>alert(1)</script> http://a.test"
	if strings.Contains(pre(render(t, m, Options{Links: true})), "<script>") {
		t.Error("script live")
	}
}

func TestAMessageWithNoBodyAtAllIsAnError(t *testing.T) {
	m := msg()
	m.Text, m.HTML = " ", ""
	if _, err := Fragment(m, Options{}); !errors.Is(err, ErrEmpty) {
		t.Errorf("err = %v", err)
	}
}

func TestEverythingIsScopedAndThePublicPropertiesHaveFallbacks(t *testing.T) {
	body := render(t, msg(), Options{})
	styles := strings.SplitN(strings.SplitN(body, "<style>", 2)[1], "</style>", 2)[0]
	for _, line := range strings.Split(styles, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, ".") && strings.Contains(line, "{") && !strings.HasPrefix(line, ".mjml-preview") {
			t.Errorf("unscoped: %s", line)
		}
	}
	if !strings.Contains(styles, "--_accent: var(--mjml-accent, #2563eb)") {
		t.Error("no fallback")
	}
}

func TestCSSIsAddedAfterTheFragmentsOwnStyles(t *testing.T) {
	body := render(t, msg(), Options{CSS: ":root { --mjml-accent: #c026d3; }"})
	if strings.Index(body, "--_accent: var(--mjml-accent, #2563eb)") > strings.Index(body, "--mjml-accent: #c026d3") {
		t.Error("css not after")
	}
}

func TestTwoPreviewsOnOnePageDoNotShareIDsOrRadioGroups(t *testing.T) {
	one, two := render(t, msg(), Options{}), render(t, msg(), Options{})
	for _, attr := range []string{"id", "name"} {
		re := regexp.MustCompile(`\b` + attr + `="([^"]+)"`)
		seen := map[string]bool{}
		for _, m := range re.FindAllStringSubmatch(one, -1) {
			seen[m[1]] = true
		}
		for _, m := range re.FindAllStringSubmatch(two, -1) {
			if seen[m[1]] {
				t.Errorf("%s %q shared", attr, m[1])
			}
		}
	}
}

func TestTheEnvelopeIsClosedOnTheInboxTab(t *testing.T) {
	if !strings.Contains(render(t, msg(), Options{}), "input[data-tab=inbox]:checked) .mp-envelope { grid-template-rows: 0fr; }") {
		t.Error("missing rule")
	}
}

func TestTheInboxRowCarriesTheAttachments(t *testing.T) {
	m := msg()
	m.Attachments = []Attachment{{"inv.pdf", "application/pdf", 100}}
	row := strings.SplitN(strings.SplitN(render(t, m, Options{}), `class="mp-panel mp-p-inbox`, 2)[1], "mp-older", 2)[0]
	if !strings.Contains(row, `<em title="application/pdf">inv.pdf · 100`+" "+`bytes</em>`) {
		t.Error(row)
	}
}

func TestThePageWrapsTheFragmentAndHasNoHeadingUnlessOneIsGiven(t *testing.T) {
	page, err := Page(msg(), "", Options{})
	if err != nil {
		t.Fatal(err)
	}
	s := string(page)
	if !strings.HasPrefix(s, "<!doctype html>") || !strings.Contains(s, `class="mjml-preview"`) || strings.Contains(s, "<h1>") {
		t.Errorf("%.200s", s)
	}
	if !strings.Contains(s, "<title>Preview: Mine</title>") {
		t.Error("title")
	}
	page, _ = Page(msg(), "Staff preview", Options{})
	if !strings.Contains(string(page), "<h1>Staff preview</h1>") {
		t.Error("heading")
	}
}

func TestThePagePassesTheOptionsThrough(t *testing.T) {
	page, err := Page(msg(), "", Options{Tab: "text", Inbox: []InboxRow{}, CSS: ":root { --x: 1; }"})
	if err != nil {
		t.Fatal(err)
	}
	if got := tabsOf(string(page)); !slices.Equal(got, []tabState{{"html", false}, {"text", true}}) || !strings.Contains(string(page), "--x: 1") {
		t.Errorf("%v", got)
	}
}

func TestYourOwnTemplateFillsTheFragmentsBlocksWithExtraData(t *testing.T) {
	mine := template.Must(Templates().Parse(
		`{{define "tab_aside"}}<span>{{.note}} / {{.from_addr}}</span>{{end}}` +
			`{{define "inbox_others"}}<i>OLDER</i>{{end}}` +
			`{{define "panel_text"}}<pre>{{.message.Subject}}</pre>{{end}}`))
	out := render(t, msg(), Options{Template: mine, Data: map[string]any{"note": "Nothing is sent"}})
	for _, want := range []string{"<span>Nothing is sent / a@b.test</span>", "<i>OLDER</i>", "<pre>Mine</pre>", `class="mp-row`, "mp-envelope"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestAPageOverrideCanFillItsHead(t *testing.T) {
	mine := template.Must(Templates().Parse(`{{define "head"}}<style>.mine { color: red }</style>{{end}}`))
	page, err := Page(msg(), "", Options{Template: mine})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(page), ".mine { color: red }") || !strings.Contains(string(page), "<title>Preview: Mine</title>") {
		t.Error("head not filled")
	}
}

func TestABrokenOverrideIsAnError(t *testing.T) {
	broken := template.Must(Templates().Parse(`{{define "tab_aside"}}{{template "missing" .}}{{end}}`))
	if _, err := Fragment(msg(), Options{Template: broken}); err == nil {
		t.Error("no error")
	}
}

func TestThePreviewsOwnVariablesWinOverExtraData(t *testing.T) {
	if !strings.Contains(render(t, msg(), Options{Data: map[string]any{"subject": "Spoofed"}}), `mp-subject">Mine<`) {
		t.Error("spoofed")
	}
}

func TestTheFrameHasNoScriptsAndNeverTheSameOrigin(t *testing.T) {
	if !strings.Contains(render(t, msg(), Options{}), `sandbox=""`) {
		t.Error("closed sandbox")
	}
	live := render(t, msg(), Options{Links: true})
	if strings.Contains(live, "allow-scripts") || strings.Contains(live, "allow-same-origin") {
		t.Error("open sandbox")
	}
}

func TestTemplatesReturnsAFreshCopyEachTime(t *testing.T) {
	template.Must(Templates().Parse(`{{define "tab_aside"}}CHANGED{{end}}`))
	if strings.Contains(render(t, msg(), Options{}), "CHANGED") {
		t.Error("Templates() handed out the shared set")
	}
}

func TestMobileWidthToggleIsOfferedOnlyWhenAnHTMLTabIsPresent(t *testing.T) {
	withHTML := render(t, msg(), Options{})
	if !strings.Contains(withHTML, `class="mp-narrow"`) || !strings.Contains(withHTML, `class="mp-width"`) {
		t.Error("mobile toggle missing when HTML tab is present")
	}
	textOnly := msg()
	textOnly.HTML = ""
	withoutHTML := render(t, textOnly, Options{})
	after := withoutHTML[strings.LastIndex(withoutHTML, "</style>"):]
	if strings.Contains(after, `class="mp-narrow"`) || strings.Contains(after, `class="mp-width"`) {
		t.Error("mobile toggle rendered without an HTML tab")
	}
}
