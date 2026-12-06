# API reference

```go
import mjmltemplate "github.com/SmileyChris/go-mjml-templates"
```

## Making a set

```go
func New(opts ...Option) *Set
func (s *Set) ParseFS(fsys fs.FS, patterns ...string) (*Set, error)
func (s *Set) Parse(name, mjml, text string) (*Set, error)
func Must(s *Set, err error) *Set
func (s *Set) Names() []string
```

`ParseFS` adds every `.mjml` and `.txt` file matching the `fs.Glob` patterns; other files are
ignored. A file whose base name starts with `_` is shared by every page under that base name. Any
other `.mjml` is a page, named by its path as matched. Its plain text is the same path ending `.txt`.

`Parse` adds one page from strings; `text` is its plain-text template, `""` for none.

Both check every page before returning: a template error, a `{{template "x"}}` naming one that
doesn't exist, or a page with no `.txt` and no text fallback is an error here, not at render.
Call them again to add more; shared files added later reach earlier pages.

`Names` lists the pages, sorted.

## Options

| Option | Meaning |
|---|---|
| `WithBaseURL(base)` | Make links absolute against `base`, e.g. `"https://example.com"` |
| `WithFuncs(template.FuncMap)` | Funcs for both the `.mjml` and `.txt` templates |
| `WithTextFallback(func(html string) (string, error))` | Make the text from the HTML for pages with no `.txt`, e.g. `plaintext.FromHTML` |
| `WithCompiler(Compiler)` | Replace the MJML compiler (default `Gomjml()`) |

## Rendering

```go
func (s *Set) Render(name string, data any, opts ...RenderOption) (Parts, error)

type Parts struct{ Subject, Text, HTML string }
```

| Render option | Meaning |
|---|---|
| `Subject(s)` | The subject, instead of `<mj-title>` |
| `BaseURL(base)` | The base for this render, over `WithBaseURL`; `""` leaves links relative |

`Render` is safe to call from many goroutines.

## The subject

`Subject(...)` if given, else the rendered `<mj-title>`, unescaped, else `ErrNoSubject`. Either way
it is put on one line, with runs of spaces and line breaks made one space, so a value in it can't
start a mail header of its own.

## Template funcs

`{{mjmlBase}}` is in every `.mjml` and `.txt`: the base URL of this render, no trailing slash, or
`""`. Your own come from `WithFuncs`.

## Absolute URLs

```go
func Absolutise(html, base string) string
```

`href`, `src`, `background` and CSS `url()` are rewritten against the base. Anything with a scheme
(`https:`, `mailto:`, `tel:`, `data:`), a protocol-relative `//host/…`, a bare `#fragment` or an
empty value is left alone.

## The compiler

```go
type Compiler interface{ Compile(mjml string) (string, error) }
func Gomjml() Compiler
```

Whatever the compiler, `Render` prepares its input the same way: see
[how a render works](../explanation/how-a-render-works.md).

## Plain text from the HTML

```go
import "github.com/SmileyChris/go-mjml-templates/plaintext"

func FromHTML(html string) (string, error)
```

The email's words as plain text, for `WithTextFallback`. What becomes of tables, buttons, links and
headings is in [the plain-text part](../explanation/plain-text.md). `""` for an email with no words.
