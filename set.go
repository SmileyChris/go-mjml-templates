// Package mjmltemplate renders email written as MJML in Go templates.
//
// A page is a .mjml file: an html/template first (layouts, partials, your own funcs, contextual
// escaping), then MJML, compiled to email HTML on render. Render hands back the three pieces of a
// message: the subject (from <mj-title> unless given), the HTML with every link made absolute,
// and the plain text from the page's .txt sibling, a text/template.
//
// Files whose base name starts with "_" are shared: layouts and partials, available to every
// page by their base name ({{template "_base.mjml" .}}, {{template "_greeting.txt" .}}).
package mjmltemplate

import (
	"bytes"
	"errors"
	"fmt"
	stdhtml "html"
	htmltemplate "html/template"
	"io"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"
	texttemplate "text/template"
	"text/template/parse"
)

// Parts is a rendered email: what a mailer needs to build the message.
type Parts struct {
	Subject string
	Text    string
	HTML    string
}

// ErrNoSubject is returned by Render when no subject was given and the page has no <mj-title>.
var ErrNoSubject = errors.New("no subject given and no <mj-title> in the template")

type config struct {
	funcs    htmltemplate.FuncMap
	base     string
	compiler Compiler
	fallback func(html string) (string, error)
}

// An Option configures a Set.
type Option func(*config)

// WithFuncs adds template funcs to both the .mjml (html/template) and .txt (text/template) files.
func WithFuncs(funcs htmltemplate.FuncMap) Option {
	return func(c *config) {
		for k, v := range funcs {
			c.funcs[k] = v
		}
	}
}

// WithBaseURL is the scheme and host links are made absolute against, e.g. "https://example.com".
// Without one (and no BaseURL at render), links are left as written.
func WithBaseURL(base string) Option { return func(c *config) { c.base = base } }

// WithCompiler replaces the default MJML compiler, Gomjml.
func WithCompiler(compiler Compiler) Option { return func(c *config) { c.compiler = compiler } }

// WithTextFallback makes the plain text from the HTML for a page that has no .txt sibling.
// Without one, such a page is a parse error.
func WithTextFallback(fallback func(html string) (string, error)) Option {
	return func(c *config) { c.fallback = fallback }
}

type renderConfig struct {
	subject string
	base    string
	hasBase bool
}

// A RenderOption adjusts one Render.
type RenderOption func(*renderConfig)

// Subject sets the subject, instead of taking it from <mj-title>.
func Subject(subject string) RenderOption { return func(r *renderConfig) { r.subject = subject } }

// BaseURL sets the base for this render, over the set's WithBaseURL. "" leaves links relative.
func BaseURL(base string) RenderOption {
	return func(r *renderConfig) { r.base, r.hasBase = base, true }
}

type source struct {
	mjml    string
	text    string
	hasText bool
}

type compiled struct {
	html *htmltemplate.Template // never executed: every render clones it
	text *texttemplate.Template // nil when the page has no sibling
}

// A Set is a group of email pages and the layouts and partials they share. It is safe for
// concurrent Render calls once parsing is done.
type Set struct {
	config
	sharedHTML map[string]string // base name -> source
	sharedText map[string]string
	pages      map[string]source // page name -> sources
	built      map[string]compiled
}

// New returns an empty Set.
func New(opts ...Option) *Set {
	s := &Set{
		config:     config{funcs: htmltemplate.FuncMap{}, compiler: Gomjml()},
		sharedHTML: map[string]string{},
		sharedText: map[string]string{},
		pages:      map[string]source{},
	}
	for _, opt := range opts {
		opt(&s.config)
	}
	return s
}

// Must panics if err is not nil, for a Set parsed at start-up.
func Must(s *Set, err error) *Set {
	if err != nil {
		panic(err)
	}
	return s
}

// ParseFS adds the files matching patterns (fs.Glob patterns). A page is named by its path as
// matched ("email/invoice.mjml"); its text sibling is the same path ending in .txt.
func (s *Set) ParseFS(fsys fs.FS, patterns ...string) (*Set, error) {
	var names []string
	for _, pattern := range patterns {
		matches, err := fs.Glob(fsys, pattern)
		if err != nil {
			return nil, err
		}
		names = append(names, matches...)
	}
	texts := map[string]string{}
	var pages []string
	for _, name := range names {
		ext := path.Ext(name)
		if ext != ".mjml" && ext != ".txt" {
			continue
		}
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, err
		}
		base := path.Base(name)
		switch {
		case strings.HasPrefix(base, "_") && ext == ".mjml":
			s.sharedHTML[base] = string(data)
		case strings.HasPrefix(base, "_"):
			s.sharedText[base] = string(data)
		case ext == ".mjml":
			s.pages[name] = source{mjml: string(data)}
			pages = append(pages, name)
		default:
			texts[name] = string(data)
		}
	}
	for _, name := range pages {
		if text, ok := texts[strings.TrimSuffix(name, ".mjml")+".txt"]; ok {
			s.pages[name] = source{mjml: s.pages[name].mjml, text: text, hasText: true}
		}
	}
	return s, s.build()
}

// Parse adds one page from strings. text is its plain-text template; "" means it has none.
func (s *Set) Parse(name, mjml, text string) (*Set, error) {
	s.pages[name] = source{mjml: mjml, text: text, hasText: text != ""}
	return s, s.build()
}

// Names lists the pages, sorted: for a test that every email renders.
func (s *Set) Names() []string {
	names := make([]string, 0, len(s.pages))
	for name := range s.pages {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// build parses every page with the shared files, so a later ParseFS's partials reach earlier pages.
func (s *Set) build() error {
	funcs := htmltemplate.FuncMap{"mjmlBase": func() string { return "" }}
	for k, v := range s.funcs {
		funcs[k] = v
	}
	built := map[string]compiled{}
	for _, name := range s.Names() {
		src := s.pages[name]
		if !src.hasText && s.fallback == nil {
			return fmt.Errorf("mjmltemplate: %s has no %s and no WithTextFallback was given",
				name, strings.TrimSuffix(path.Base(name), ".mjml")+".txt")
		}
		h := htmltemplate.New(name).Funcs(funcs)
		for _, base := range sortedKeys(s.sharedHTML) {
			if _, err := h.New(base).Parse(s.sharedHTML[base]); err != nil {
				return fmt.Errorf("mjmltemplate: %s: %w", base, err)
			}
		}
		if _, err := h.Parse(src.mjml); err != nil {
			return fmt.Errorf("mjmltemplate: %s: %w", name, err)
		}
		var trees []*parse.Tree
		for _, t := range h.Templates() {
			trees = append(trees, t.Tree)
		}
		if err := checkCalls(name, trees, func(n string) bool { return h.Lookup(n) != nil }); err != nil {
			return err
		}
		// html/template only escapes, and so only finds an escaping error, on the first Execute.
		// A trial run on a clone (the original stays clonable) finds it now; an error from the
		// missing data is expected, and only an escaping error counts.
		if trial, err := h.Clone(); err == nil {
			var escErr *htmltemplate.Error
			if err := trial.Execute(io.Discard, nil); errors.As(err, &escErr) {
				return fmt.Errorf("mjmltemplate: %w", err)
			}
		}
		c := compiled{html: h}
		if src.hasText {
			textName := strings.TrimSuffix(name, ".mjml") + ".txt"
			t := texttemplate.New(textName).Funcs(texttemplate.FuncMap(funcs))
			for _, base := range sortedKeys(s.sharedText) {
				if _, err := t.New(base).Parse(s.sharedText[base]); err != nil {
					return fmt.Errorf("mjmltemplate: %s: %w", base, err)
				}
			}
			if _, err := t.Parse(src.text); err != nil {
				return fmt.Errorf("mjmltemplate: %s: %w", textName, err)
			}
			trees = trees[:0]
			for _, tt := range t.Templates() {
				trees = append(trees, tt.Tree)
			}
			if err := checkCalls(textName, trees, func(n string) bool { return t.Lookup(n) != nil }); err != nil {
				return err
			}
			c.text = t
		}
		built[name] = c
	}
	s.built = built
	return nil
}

// sortedKeys is the order shared files parse in: by name, so a later file's {{define}} replaces an
// earlier one's the same way on every build.
func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// checkCalls finds a {{template "x"}} naming a template that doesn't exist, which Go would
// otherwise only report when the page is executed: at send time, not at start-up.
func checkCalls(page string, trees []*parse.Tree, defined func(string) bool) error {
	var missing string
	var walk func(parse.Node)
	walk = func(n parse.Node) {
		switch n := n.(type) {
		case *parse.ListNode:
			if n != nil {
				for _, c := range n.Nodes {
					walk(c)
				}
			}
		case *parse.TemplateNode:
			if missing == "" && !defined(n.Name) {
				missing = n.Name
			}
		case *parse.IfNode:
			walk(n.List)
			walk(n.ElseList)
		case *parse.RangeNode:
			walk(n.List)
			walk(n.ElseList)
		case *parse.WithNode:
			walk(n.List)
			walk(n.ElseList)
		}
	}
	for _, tree := range trees {
		if tree != nil && tree.Root != nil {
			walk(tree.Root)
		}
	}
	if missing != "" {
		err := fmt.Errorf("mjmltemplate: %s calls template %q, which isn't defined", page, missing)
		if strings.HasPrefix(missing, "_") {
			err = fmt.Errorf("%w (a //go:embed of a directory leaves out files starting with \"_\": "+
				"embed dir/* or all:dir instead)", err)
		}
		return err
	}
	return nil
}

var htmlUnescape = stdhtml.UnescapeString

var titleTag = regexp.MustCompile(`(?s)<title>(.*?)</title>`)

// Render renders the named page with data.
func (s *Set) Render(name string, data any, opts ...RenderOption) (Parts, error) {
	page, ok := s.built[name]
	if !ok {
		return Parts{}, fmt.Errorf("mjmltemplate: no page named %q", name)
	}
	rc := renderConfig{}
	for _, opt := range opts {
		opt(&rc)
	}
	base := s.base
	if rc.hasBase {
		base = rc.base
	}
	base = strings.TrimRight(base, "/")
	funcs := htmltemplate.FuncMap{"mjmlBase": func() string { return base }}

	h, err := page.html.Clone()
	if err != nil {
		return Parts{}, fmt.Errorf("mjmltemplate: %s: %w", name, err)
	}
	var mjml bytes.Buffer
	if err := h.Funcs(funcs).Execute(&mjml, data); err != nil {
		return Parts{}, fmt.Errorf("mjmltemplate: %w", err)
	}
	html, err := s.compiler.Compile(shield(mjml.String()))
	if err != nil {
		return Parts{}, fmt.Errorf("mjmltemplate: %s: compiling the MJML: %w", name, err)
	}
	html = Absolutise(unshield(html), base)

	subject := rc.subject
	if subject == "" {
		if m := titleTag.FindStringSubmatch(html); m != nil {
			subject = htmlUnescape(m[1])
		}
	}
	// One line, so a value in it can't start a header of its own.
	subject = strings.Join(strings.Fields(subject), " ")
	if subject == "" {
		return Parts{}, fmt.Errorf("mjmltemplate: %s: %w", name, ErrNoSubject)
	}

	var text string
	if page.text != nil {
		t, err := page.text.Clone()
		if err != nil {
			return Parts{}, fmt.Errorf("mjmltemplate: %s: %w", name, err)
		}
		var b bytes.Buffer
		if err := t.Funcs(texttemplate.FuncMap(funcs)).Execute(&b, data); err != nil {
			return Parts{}, fmt.Errorf("mjmltemplate: %w", err)
		}
		text = b.String()
	} else if text, err = s.fallback(html); err != nil {
		return Parts{}, fmt.Errorf("mjmltemplate: %s: the text fallback: %w", name, err)
	}
	return Parts{Subject: subject, Text: text, HTML: html}, nil
}
