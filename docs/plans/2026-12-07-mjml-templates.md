# mjml-templates (Go) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A Go port of `django-mjml-templates`: email written as MJML in Go templates, rendered to a subject, HTML and plain text with absolute links, plus the same preview page (Inbox / HTML / Text tabs).

**Architecture:** One module, `github.com/SmileyChris/go-mjml-templates`, no PocketBase dependency. The root package `mjmltemplate` parses a `fs.FS` of `.mjml` pages, `_`-prefixed partials and `.txt` siblings; `Render` runs `html/template` → numeric entities → gomjml → absolutise → subject from `<title>` → text from the `.txt` sibling. The `preview` subpackage takes a plain `preview.Message` and returns the preview markup. Consumers (Smilehaus, Rental Cart) turn `Parts` into their own mail message.

**Tech Stack:** Go 1.24+, `html/template`, `text/template`, `github.com/preslavrachev/gomjml` v0.16.0. Tests: standard `testing`, `testing/fstest`.

**Spec:** The Python package is the spec. Read before starting:
`~/dev/packages/django-mjml-templates/README.md`, `docs/reference/api.md`, `docs/reference/preview.md`,
`docs/how-to/write-a-layout.md`, `docs/how-to/absolute-urls.md`, `docs/how-to/customise-preview.md`,
and the source in `mjml_templates/` (`django.py`, `absolute.py`, `preview.py`, `templates/mjml_templates/*.html`)
with its tests in `tests/`. Where this plan and the Python differ, the plan's **Deviations** win.

## Global Constraints

- Module path `github.com/SmileyChris/go-mjml-templates`; root package name `mjmltemplate`; subpackage `preview` (package `preview`). Local checkout `~/dev/packages/mjml-templates`.
- `go 1.24` in `go.mod` (gomjml's floor; Smilehaus and Rental Cart are on 1.27). Only dependency: `github.com/preslavrachev/gomjml v0.16.0`.
- No PocketBase, no `net/smtp`, no mail-sending code in the module.
- html2text is **not** ported. A page with no `.txt` sibling is a parse error unless the caller gave `WithTextFallback`.
- Doc comments and README in the Python package's voice: plain sentences, say what it does, no marketing.
- Commits: `feat:`, `fix:`, `docs:`, `chore:` prefixes, one sentence on what a user of the library sees.
- Don't create the GitHub repo or push without asking Chris first (outward-facing).

## Deviations from the Python package

| Python | Go | Why |
|---|---|---|
| Django engine swap; any `.mjml` via `get_template` | `mjmltemplate.New(opts...).ParseFS(fsys, patterns...)` returns a `*Set`; `set.Render(name, data, ropts...)` | No global template engine in Go |
| `{% extends %}` / `{% block %}` | Partials and layouts are files whose base name starts with `_`; every page's set includes all of them. A page `{{define}}`s blocks and ends with `{{template "_base.mjml" .}}`; the layout uses `{{block "content" .}}{{end}}` | Go's inheritance idiom |
| `mjml_base` context variable | `{{mjmlBase}}` template func, in both `.mjml` and `.txt` | Go data is `any`, can't inject a key |
| `request` / `MJML_BASE_URL` / Sites | `WithBaseURL(u)` set option, `BaseURL(u)` render option (wins), and `BaseURLFromRequest(r *http.Request) string` | No settings or Sites framework |
| html2text fallback | `WithTextFallback(func(html string) (string, error))`; none by default | Deferred; this is the hook to grow into |
| `render_email` → `EmailMultiAlternatives` | Only `Parts{Subject, Text, HTML}` | Mail types belong to the consumer |
| `preview_fragment(message: EmailMessage, ...)` | `preview.Fragment(m preview.Message, o preview.Options)` | No shared Go email type |
| Template override by name lookup | `preview.Templates()` returns a fresh clone; redefine blocks on it and pass it as `Options.Template` | html/template sets are values, not a search path |
| `inbox=True/list/falsey`, `tabs=None/list/()` | `Inbox []InboxRow`: nil = placeholders, non-nil empty = no Inbox tab. `Tabs []string`: nil = all, non-nil empty = none | Go has no tri-state args; nil vs empty is the idiom |

Found while checking the compiler on invoicing's real `invoice.mjml` (2026-12-07): gomjml rejects HTML named entities (`&zwnj;`, `&nbsp;`: "invalid character entity") because it parses XML. Render must turn every named entity except `&amp; &lt; &gt; &quot; &apos;` into a numeric one before compiling. With that, gomjml's output matched mrml's visible text and styles, keeps the `<!--[if mso]>` conditional comments, and took ~0.5 ms. (mjml-go was dropped: ~120 ms per render and its validator rejects `class` on `mj-table`.)

## Review Focus

1. **A user-supplied value lands in an attribute or `<mj-style>`.** `href="{{.Link}}"` with `javascript:alert(1)` must not stay live (html/template gives `#ZgotmplZ`); a `<script>` in a text value must come out escaped. Test in Task 3.
2. **The subject carries `&`, quotes or a newline** (`Smith & Jones`, a name with `'`). The subject must read `Smith & Jones`, never `&amp;`, and must have no CR/LF (header injection; Rental Cart already guards this). Test in Task 3.
3. **A template uses `&nbsp;`, `&mdash;` or `&zwnj;` literally** (invoicing's preview padding does). It must compile, not fail. Test in Task 1.
4. **Rendering the same page twice, or from several goroutines.** html/template refuses to `Clone` after `Execute`, so the per-render clone must come from a never-executed copy, and concurrent renders with different base URLs must not leak into each other. Test in Task 3 (`go test -race`).
5. **A partial or `.txt` sibling is missing or misnamed.** It must fail at `ParseFS` (boot or test), not at send time. Test in Task 3.

---

## File Structure

```
mjml-templates/
  go.mod  LICENSE (MIT)  README.md  CHANGELOG.md
  compile.go        Compiler interface, gomjml default, entity normalising
  absolute.go       Absolutise, BaseURLFromRequest
  set.go            New, Options, ParseFS, Parse, Must, Names, Render, Parts
  *_test.go         one per file above; testdata/ for fixtures
  example_test.go   the invoicing layout + invoice email, ported, as a runnable Example
  preview/
    tabs.go         which tabs show, which is open, what the row opens (pure)
    inbox.go        inbox snippet line, placeholder neighbours, size formatting
    preview.go      Message, Attachment, InboxRow, Options, Fragment, Page, Templates
    templates/fragment.html  templates/page.html   (embedded)
    *_test.go
  docs/  (Task 7)
```

---

### Task 1: Module, compiler and entity normalising

**Files:**
- Create: `go.mod`, `LICENSE`, `compile.go`, `compile_test.go`, `testdata/invoice.mjml`
- Commit this plan too.

**Interfaces:**
- Produces: `type Compiler interface { Compile(mjml string) (string, error) }`; `func Gomjml() Compiler`; `func numericEntities(s string) string` (unexported).

- [ ] **Step 1:** `git init`, `go mod init github.com/SmileyChris/go-mjml-templates`, set `go 1.24`, `go get github.com/preslavrachev/gomjml@v0.16.0`. MIT `LICENSE` copied from the Python repo.
- [ ] **Step 2: Fixture.** `testdata/invoice.mjml` is already there: invoicing's invoice email rendered to raw MJML with its named entities intact (sample business "Tactful", invoice INV-0042, recipient "Sam").
- [ ] **Step 3: Failing tests** in `compile_test.go`:
  - `TestNumericEntities`: `"a&nbsp;b&zwnj;&mdash;"` → `"a&#160;b&#8204;&#8212;"`; `"&amp;&lt;&gt;&quot;&apos;&#39;&#x27;"` unchanged; `"&notanentity;"` unchanged; `"AT&T"` unchanged.
  - `TestGomjmlCompilesTheInvoice`: `Gomjml().Compile(numericEntities(fixture))` has no error and the output contains `Kia ora Sam,`, `border-radius:8px 8px 0 0`, `fonts.googleapis.com/css2?family=Manrope`, `<!--[if mso | IE]>`, and `<title>Tactful invoice INV-0042`.
  - `TestGomjmlReportsBadMJML`: `Compile("<mjml><mj-body><mj-section>")` returns an error.
- [ ] **Step 4:** Run `go test ./...`. Expected: FAIL, undefined names.
- [ ] **Step 5:** Implement. `numericEntities`: regex `&([A-Za-z][A-Za-z0-9]*);`, keep the five XML names, otherwise `html.UnescapeString(match)`; if that returns the match unchanged keep it, else emit `&#N;` per rune. `Gomjml()` wraps `mjml.Render(src)`, with no options.
- [ ] **Step 6:** `go test ./...` passes, then `go vet ./...`.
- [ ] **Step 7:** Commit: `chore: module, the gomjml compiler and named entities made numeric so it can parse them`.

### Task 2: Absolute URLs

**Files:** Create `absolute.go`, `absolute_test.go`.

**Interfaces:**
- Produces: `func Absolutise(html, base string) string`; `func BaseURLFromRequest(r *http.Request) string`.

- [ ] **Step 1: Failing tests** ported from `tests/test_absolute.py`, the cases that apply:
  - `href="/i/abc/"` with base `https://x.nz` → `href="https://x.nz/i/abc/"`; base with a trailing slash gives the same result.
  - Left alone (table test): `https://a`, `mailto:a@b`, `tel:1`, `data:image/png;base64,x`, `//cdn/x`, `#top`, `""`.
  - `src` and `background` rewritten too.
  - CSS `url(/a.png)`, `url('/a.png')` and `url("/a.png")` rewritten, keeping the quotes.
  - A relative `images/a.png` resolves against the root: `https://x.nz/images/a.png`.
  - `Absolutise(s, "")` returns `s` unchanged.
  - `BaseURLFromRequest`: `httptest.NewRequest("GET", "http://x.nz/a/b", nil)` → `http://x.nz`; with `r.TLS` set → `https://x.nz`; `X-Forwarded-Proto: https` is **ignored** (document it: behind a proxy, pass `WithBaseURL`).
- [ ] **Step 2:** Run. Expected: FAIL.
- [ ] **Step 3:** Implement with `net/url` `ResolveReference`. RE2 has no backreferences, so the CSS regex is `url\(\s*(?:'([^']*)'|"([^"]*)"|([^'")\s]*))\s*\)`, not Python's `\1`. The skip rule is Python's `_SKIP`: `^(?:[a-z][a-z0-9+.-]*:|//|#|$)`, case-insensitive.
- [ ] **Step 4:** Tests pass.
- [ ] **Step 5:** Commit: `feat: links in the email HTML are made absolute against a base URL`.

### Task 3: The template set and Render

**Files:** Create `set.go`, `set_test.go`, `testdata/` pages as needed (or `fstest.MapFS` inline).

**Interfaces:**
- Consumes: `Compiler`, `Gomjml()`, `numericEntities`, `Absolutise`.
- Produces:
  ```go
  type Parts struct{ Subject, Text, HTML string }
  type Option func(*config)
  func WithFuncs(template.FuncMap) Option              // to both .mjml (html/template) and .txt (text/template)
  func WithBaseURL(string) Option
  func WithCompiler(Compiler) Option
  func WithTextFallback(func(html string) (string, error)) Option
  type RenderOption func(*renderConfig)
  func Subject(string) RenderOption
  func BaseURL(string) RenderOption
  func New(opts ...Option) *Set
  func (s *Set) ParseFS(fsys fs.FS, patterns ...string) (*Set, error)
  func (s *Set) Parse(name, mjml, text string) (*Set, error)   // the from_string equivalent; text "" = no sibling
  func Must(s *Set, err error) *Set
  func (s *Set) Names() []string                               // pages, sorted; for catalogue tests
  func (s *Set) Render(name string, data any, opts ...RenderOption) (Parts, error)
  var ErrNoSubject = errors.New(...)
  ```
- Rules: a matched file whose base name starts with `_` is shared (`.mjml` partials in the HTML set, `.txt` partials in the text set). Every other `.mjml` is a page, named by its path as matched (`email/invoice.mjml`). Its sibling is the same path with `.txt`. Shared files parse before pages, whatever order the patterns match in. `{{mjmlBase}}` is predefined in both sets.

- [ ] **Step 1: Failing tests** (ported from `tests/test_backend.py` and `test_absolute.py`, plus Review Focus 1, 2, 4, 5):
  - `TestRenderCompilesTheTemplateThenTheMJML`: a page with `{{.Name}}` renders HTML containing the name inside gomjml's table markup.
  - `TestSubjectFromTheTitle`; `TestSubjectOptionWins`; `TestNoSubjectIsAnError` (`errors.Is(err, ErrNoSubject)`).
  - `TestSubjectIsUnescapedAndOnOneLine`: title `{{.Who}}` with `Who: "Smith & O'Neil\r\nBcc: x@y"` → Subject `Smith & O'Neil Bcc: x@y` (CR/LF collapsed to a space, trimmed).
  - `TestTextComesFromTheSibling`, rendered with text/template, so `Smith & O'Neil` appears raw.
  - `TestAPageWithoutASiblingFailsToParse`; `TestTextFallbackIsUsedWhenGiven` (a fallback returning `"T:"+html[:5]`).
  - `TestLayoutAndPartials`: `_base.mjml` with `{{block "content" .}}{{end}}` plus `_greeting.mjml`; the page defines `content`, includes `{{template "_greeting.mjml" .}}`, and ends with `{{template "_base.mjml" .}}`. `_greeting.txt` is used by `invoice.txt` the same way.
  - `TestMissingPartialFailsToParse`: a page calling `{{template "_nope.mjml" .}}` fails at `ParseFS`, not at Render. (html/template only checks this on Execute, so ParseFS must execute or check each page. A trial `Execute` into `io.Discard` on a clone with nil data is one option; walking the parse tree for `TemplateNode` names is another. Pick one and note why.)
  - `TestLinksAreAbsolute`: `WithBaseURL("https://x.nz")` turns `/a` into `https://x.nz/a` in the HTML; `{{mjmlBase}}/a` in the `.txt` gives `https://x.nz/a`; `BaseURL("https://y.nz")` at render wins; with neither, links stay relative and `{{mjmlBase}}` is `""`.
  - `TestUnsafeValuesAreEscaped`: `href="{{.Link}}"` on `mj-button` with `javascript:alert(1)` doesn't produce `javascript:` in the HTML; `{{.Text}}` holding `<script>x</script>` comes out escaped.
  - `TestNamedEntitiesInTemplatesCompile`: a page with `&nbsp;&mdash;` renders without error.
  - `TestRenderTwiceAndConcurrently`: render one page twice (no "cannot Clone after executed"), then 20 goroutines with alternating `BaseURL("https://a.nz")` / `BaseURL("https://b.nz")`, each seeing only its own host. Run with `-race`.
  - `TestUnknownPage`: `Render("nope.mjml", ...)` errors, naming the page.
  - `TestNamesListsPagesNotPartials`.
  - `TestParseFromStrings`: `Parse("hello.mjml", mjmlSrc, txtSrc)` then `Render("hello.mjml", ...)` works.
- [ ] **Step 2:** `go test -race ./...`. Expected: FAIL.
- [ ] **Step 3:** Implement in `set.go`. Keep a never-executed template per page (HTML and text). Each Render clones both, binds `mjmlBase` with `.Funcs`, executes, then: `numericEntities` → `Compile` → `Absolutise(base)` → subject (option, else the first `<title>…</title>` through `html.UnescapeString`, whitespace runs collapsed to one space, trimmed) → text (the sibling, else the fallback). Effective base: the render option, else the set option, else `""`.
- [ ] **Step 4:** `go test -race ./...` passes.
- [ ] **Step 5:** Commit: `feat: a set of MJML email templates renders a page to its subject, HTML and plain text`.

### Task 4: Preview logic (pure parts)

**Files:** Create `preview/tabs.go`, `preview/inbox.go`, `preview/tabs_test.go`, `preview/inbox_test.go`.

**Interfaces:**
- Produces (unexported, used by Task 5):
  - `func chooseTabs(hasInbox, hasHTML, hasText bool, tab string, tabs []string) (shown []string, opened, rowOpens string)`: Python's `shown_tabs`, `opened` and `open_tab` logic in `preview_fragment`, exactly, with `tabs == nil` as Python's `None`.
  - `func inboxLine(rendered string) string`: Python's `_inbox_line`.
  - `func neighbours(now time.Time) []InboxRow`: Python's `_neighbours`, same five rows and copy.
  - `func sizeLabel(n int64) string`: Django's `filesizeformat`.
  - `type InboxRow struct{ Sender, Subject, Snippet, When string }` (exported; Task 5 uses it in `Options`).

- [ ] **Step 1: Failing table tests**, ported case by case from `tests/test_preview.py` (the tests listed under tabs, inbox line and placeholders): `test_inbox_line_*`, `test_tabs_are_inbox_html_text_with_the_first_open_by_default`, `test_tab_chooses_the_open_one_without_reordering_and_falls_back`, `test_tabs_limits_*`, `test_empty_tabs_*`, `test_tabs_that_leave_nothing_fall_back_to_the_text_not_the_inbox`, `test_html_asked_for_on_a_text_only_message_gives_its_text`, `test_the_message_row_*`. Keep each Python test's name as a subtest name. `sizeLabel`: `1` → `1 byte`, `512` → `512 bytes`, `1536` → `1.5 KB`, `3*1024*1024` → `3.0 MB`. `neighbours` at 09:00 on 2026-12-07 local: first row's `When` is `7:00 AM` (the Python rule: back by `min(2h, half the time since midnight)`), second is `Dec 5`.
- [ ] **Step 2:** Run. Expected: FAIL.
- [ ] **Step 3:** Implement. The Python source is the reference; port it line for line. Go regexes for `_PREVIEW_DIV`, `_BLOCK_END` and `_ANCHOR_HREF` carry over unchanged (no backreferences).
- [ ] **Step 4:** Pass.
- [ ] **Step 5:** Commit: `feat: the preview works out its tabs, the inbox line and placeholder mail`.

### Task 5: Preview markup: Fragment, Page and overrides

**Files:** Create `preview/preview.go`, `preview/templates/fragment.html`, `preview/templates/page.html`, `preview/preview_test.go`.

**Interfaces:**
- Consumes: Task 4's functions and `InboxRow`.
- Produces:
  ```go
  type Attachment struct{ Name, Type string; Size int64 }
  type Message struct {
      From string; To, Bcc []string
      Subject, HTML, Text string
      Attachments []Attachment
  }
  type Options struct {
      AttachmentURLs map[string]string
      Inbox   []InboxRow          // nil: placeholders (blurred); non-nil empty: no Inbox tab
      Tab     string
      Tabs    []string            // nil: all; non-nil empty: none (just the open view)
      Links   bool
      CSS     template.CSS
      Template *template.Template // from Templates(), with blocks redefined
      Data    map[string]any      // extra values for an override; the preview's own keys win
      Now     time.Time           // zero: time.Now()
  }
  func Fragment(m Message, o Options) (template.HTML, error)
  func Page(m Message, heading string, o Options) (template.HTML, error)
  func Templates() *template.Template   // fresh clone of the packaged "fragment" and "page"
  var ErrEmpty = errors.New(...)          // neither HTML nor text
  ```
- Template data is a `map[string]any` with the keys Python passes (`uid`, `subject`, `text`, `html`, `sandbox`, `css`, `from_email`, `from_name`, `to`, `bcc`, `attachments`, `snippet`, `inbox`, `blur`, `tabs`, `bar`, `opened`, `open_tab`, `now`), so an override reads them as `{{.subject}}`.

- [ ] **Step 1: Port the templates.** Translate `fragment.html` and `preview.html` to Go template syntax: every `{% block x %}` becomes `{{block "x" .}}…{{end}}` with the same names (`style`, `envelope`, `tab_label`, `tab_aside`, `panel_html`, `panel_text`, `inbox_row`, `inbox_others`), the CSS copied verbatim. `srcdoc="{{.html}}"`: html/template escapes the attribute, which replaces Django's `force_escape`. `{% now "g:i A" %}` becomes the `now` value formatted `3:04 PM`.
- [ ] **Step 2: Failing tests**, ported from the rest of `tests/test_preview.py`: fragment is markup, not a document (no `<html`); envelope escapes From/To/subject; attachments show name, type and size and link only for `/`, `http://` or `https://` URLs (a `javascript:` URL gives no link); placeholder rows blurred, your own rows not; `Inbox: []InboxRow{}` drops the tab; links off rewrites `href` to `#` with the target in `title`; links on adds `<base target="_blank">` in the frame, linkifies URLs in the text with `target="_blank" rel="noopener"`, and a `<script>` in the text stays inert; `ErrEmpty`; scoped CSS and `--mjml-*` fallbacks present; `CSS` comes after the fragment's own `<style>`; two fragments get different `uid`s; the inbox row carries attachment chips; `Page` wraps the fragment and has an `<h1>` only when `heading != ""`; an override from `Templates()` that redefines `tab_aside` shows its own text and an `.extra` from `Data`; `Data["subject"]` doesn't beat the real subject; the frame's `sandbox` never contains `allow-same-origin` or `allow-scripts`.
- [ ] **Step 3:** Run. Expected: FAIL.
- [ ] **Step 4:** Implement `preview.go`: embed `templates/*.html`, parse once into a package-level never-executed set, and clone per call (and in `Templates()`). Linkify the text (Django's `urlize`) with a simple `https?://\S+` regex on the escaped text, trailing `.,;:!?)` left outside the link; this is a preview, so exactness isn't needed.
- [ ] **Step 5:** `go test -race ./...` passes.
- [ ] **Step 6:** Commit: `feat: the email preview page, with Inbox, HTML and Text tabs, ported from django-mjml-templates`.

### Task 6: The worked example

**Files:** Create `example_test.go`, `testdata/example/_base.mjml`, `_greeting.mjml`, `invoice.mjml`, `invoice.txt`, `_greeting.txt`.

**Interfaces:** Consumes the whole public API.

- [ ] **Step 1:** Port invoicing's `billing/templates/billing/email/base.mjml`, `_greeting.*` and `invoice.*` (in `~/dev/tactful/invoicing`) to Go templates, data as a struct `struct{ Business, Invoice, Link, Names string... }` trimmed to the fields those templates use. Leave out the `billing_extras` filters it doesn't need. Keep `|dollars` as a `WithFuncs` func, to show the option in use.
- [ ] **Step 2:** `ExampleSet_Render` renders it with `WithBaseURL("https://invoices.example.nz")` and prints `parts.Subject` and the first lines of `parts.Text`, with an `// Output:` block. `ExampleFragment` in `preview` renders a preview of a hand-built `Message`, printing only that it has no error.
- [ ] **Step 3:** `go test ./...` passes; `go doc -all . | head -80` reads cleanly.
- [ ] **Step 4:** Commit: `docs: a runnable example of a branded layout and an invoice email`.

### Task 7: README, docs and release

**Files:** Create `README.md`, `CHANGELOG.md`, `docs/` (Markdown, no site generator).

- [ ] **Step 1:** README in the Python README's shape: one-line pitch; install (`go get github.com/SmileyChris/go-mjml-templates`); write an email (layout + page); render it; hand `Parts` to your mailer (a 6-line PocketBase `mailer.Message` snippet as the example); preview it. Link to the Python package as the sibling.
- [ ] **Step 2:** `docs/`: port `how-to/write-a-layout`, `absolute-urls`, `preview-an-email`, `customise-preview`, `test-an-email` (catalogue test with `Names()`, as in Rental Cart's `email_catalogue_test.go`), `reference/api`, `reference/preview`, `explanation/how-a-render-works`. Rewrite for Go; drop `send-from-a-task` and anything about Sites. Add `explanation/plain-text.md`: why there is no html2text yet, and how `WithTextFallback` takes one.
- [ ] **Step 3:** `CHANGELOG.md` with `0.1.0`. `go vet ./... && go test -race ./...` clean.
- [ ] **Step 4:** Commit: `docs: README, how-tos and reference for the Go port`.
- [ ] **Step 5:** **Ask Chris** before `gh repo create SmileyChris/go-mjml-templates --public`, pushing, and tagging `v0.1.0`. Smilehaus's Docker build needs a tagged module, not a `replace`.

---

## Not in this plan

Adopting it in Smilehaus (DESIGN.md layout, the reminder, digest, approval and passkey emails, a preview route next to `/outbox`, rendering the sign-in code email into `users.OTP.EmailTemplate`) and Rental Cart (moving its ~20 hand-written templates to MJML) are separate follow-up plans, written once v0.1.0 is tagged.
