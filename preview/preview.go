// Package preview shows an email before it goes: its HTML, its plain text, and a row in an inbox.
//
// Nothing here is wired up for you: no route, no handler. Your own handler builds the message
// (mjmltemplate's Render, plus who it is from and to), decides who may see it, and writes Page's
// result, or puts Fragment's in a page of its own.
package preview

import (
	"bytes"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"errors"
	"html"
	"html/template"
	"net/mail"
	"regexp"
	"slices"
	"strings"
	"time"
)

// An Attachment is listed by name, type and size; the preview doesn't carry the file.
type Attachment struct {
	Name string
	Type string // MIME type, e.g. "application/pdf"
	Size int64  // bytes
}

// A Message is what would be sent: build it from the same Parts and addresses the sender uses.
type Message struct {
	From        string // "Name <address>" or a bare address
	To, Bcc     []string
	Subject     string
	HTML, Text  string
	Attachments []Attachment
}

// Options adjust a preview. The zero value is the full preview: every tab, placeholder inbox mail.
type Options struct {
	// AttachmentURLs maps an attachment's name to a URL that links its chip. Only "/", "http://"
	// and "https://" URLs are linked.
	AttachmentURLs map[string]string
	// Inbox is the Inbox tab's other mail, shown under the message. nil is a few blurred
	// placeholder rows; non-nil and empty leaves the Inbox tab off.
	Inbox []InboxRow
	// Tab is the one open: "inbox", "html" or "text". "" (or one the message lacks) is the first.
	Tab string
	// Tabs limits which tabs are offered, in their fixed order. nil offers all; non-nil and empty
	// offers none, just the open view. An "html" a text-only message lacks becomes its "text".
	Tabs []string
	// Links makes the links in the HTML and text live, opening in a new tab. Off, a click does
	// nothing and hovering shows where it points: a preview should not spend a one-time token.
	Links bool
	// CSS is added after the fragment's own styles, usually to set its --mjml-* properties.
	CSS template.CSS
	// Template is your own copy of Templates() with blocks redefined.
	Template *template.Template
	// Data is extra values for your Template. The preview's own keys win over a clashing one.
	Data map[string]any
	// Now is the time the message row shows. Zero is time.Now().
	Now time.Time
}

// ErrEmpty is returned for a message with neither an HTML nor a text body.
var ErrEmpty = errors.New("preview: the message has neither an HTML nor a text body to preview")

//go:embed templates/*.html
var files embed.FS

var funcs = template.FuncMap{
	"join": strings.Join,
	"has":  func(list []string, item string) bool { return slices.Contains(list, item) },
}

var (
	// shared runs every preview without its own Template. pristine is never executed, because
	// html/template won't Clone a set that has been: Templates() clones it.
	shared   = template.Must(template.New("preview").Funcs(funcs).ParseFS(files, "templates/*.html"))
	pristine = template.Must(template.New("preview").Funcs(funcs).ParseFS(files, "templates/*.html"))
)

// Templates returns a fresh copy of the packaged "fragment" and "page" templates. Redefine any of
// their blocks on it and pass it as Options.Template. The fragment's blocks: style, envelope,
// tab_label, tab_aside, panel_html, panel_text, inbox_row, inbox_others. The page's: head, content.
func Templates() *template.Template {
	return template.Must(pristine.Clone())
}

var (
	anchorHref = regexp.MustCompile(`(<a\b[^>]*?)\shref="([^"]*)"`)
	// An address in already-escaped text: it stops at a space or the next escaped character but &amp;.
	textURL = regexp.MustCompile(`https?://(?:[^\s<&]|&amp;)+`)
)

// disarmedLook keeps a link that has lost its href looking like one. :where() gives it no weight,
// so the email's own a { ... } rules and inline styles still win, as they do over a browser's.
const disarmedLook = `<style>:where(a[data-mp-href]) { color: LinkText; text-decoration: underline; cursor: help; }</style>`

// disarm takes the href off every link, keeping where it points in data-mp-href and in a title to
// hover. Not href="#": a srcdoc frame resolves even that against the host page, so a click would
// load the host page in the frame.
func disarm(email string) string {
	email = anchorHref.ReplaceAllString(email, `$1 data-mp-href="$2" title="$2"`)
	if i := strings.Index(email, "<head>"); i >= 0 {
		return email[:i+len("<head>")] + disarmedLook + email[i+len("<head>"):]
	}
	return disarmedLook + email
}

const newTab = ` target="_blank" rel="noopener"`

type chip struct{ Name, Type, Size, URL string }

// Fragment is the preview of m as markup to put in a page of your own.
func Fragment(m Message, o Options) (template.HTML, error) {
	data, err := fragmentData(m, o)
	if err != nil {
		return "", err
	}
	return execute(o.Template, "fragment", data)
}

// Page is Fragment as a whole HTML page, with an <h1> when heading isn't "".
func Page(m Message, heading string, o Options) (template.HTML, error) {
	fragment, err := Fragment(m, o)
	if err != nil {
		return "", err
	}
	return execute(o.Template, "page", map[string]any{"fragment": fragment, "heading": heading, "subject": m.Subject})
}

func execute(t *template.Template, name string, data any) (template.HTML, error) {
	if t == nil {
		t = shared
	}
	var b bytes.Buffer
	if err := t.ExecuteTemplate(&b, name, data); err != nil {
		return "", err
	}
	return template.HTML(b.String()), nil
}

func fragmentData(m Message, o Options) (map[string]any, error) {
	if strings.TrimSpace(m.HTML) == "" && strings.TrimSpace(m.Text) == "" {
		return nil, ErrEmpty
	}
	fromName, fromAddr := m.From, m.From
	if a, err := mail.ParseAddress(m.From); err == nil {
		fromAddr = a.Address
		if a.Name != "" {
			fromName = a.Name
		}
	}
	shown, text, sandbox := m.HTML, template.HTML(""), ""
	if o.Links {
		shown = strings.Replace(m.HTML, "<head>", `<head><base target="_blank">`, 1)
		text = template.HTML(textURL.ReplaceAllStringFunc(html.EscapeString(m.Text), func(u string) string {
			trimmed := strings.TrimRight(u, ".,;:!?)")
			return `<a href="` + trimmed + `"` + newTab + `>` + trimmed + `</a>` + u[len(trimmed):]
		}))
		sandbox = "allow-popups allow-popups-to-escape-sandbox"
	} else {
		shown = disarm(m.HTML)
		text = template.HTML(html.EscapeString(m.Text))
	}
	hasHTML, hasText := strings.TrimSpace(m.HTML) != "", strings.TrimSpace(m.Text) != ""
	hasInbox := o.Inbox == nil || len(o.Inbox) > 0
	tabs, opened, rowOpens := chooseTabs(hasInbox, hasHTML, hasText, o.Tab, o.Tabs)
	now := o.Now
	if now.IsZero() {
		now = time.Now()
	}
	others := o.Inbox
	if others == nil {
		others = neighbours(now)
	}
	var chips []chip
	for _, a := range m.Attachments {
		u := o.AttachmentURLs[a.Name]
		if !strings.HasPrefix(u, "/") && !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
			u = "" // nothing a preview should link: javascript:, data:, ...
		}
		chips = append(chips, chip{a.Name, a.Type, sizeLabel(a.Size), u})
	}
	snippetSource := m.HTML
	if !hasHTML {
		snippetSource = m.Text
	}
	data := map[string]any{}
	for k, v := range o.Data {
		data[k] = v
	}
	for k, v := range map[string]any{
		"message": m, "uid": uid(), "subject": m.Subject, "text": text, "html": shown,
		"sandbox": sandbox, "css": o.CSS, "from_email": m.From, "from_name": fromName,
		"from_addr": fromAddr, "to": m.To, "bcc": m.Bcc, "attachments": chips,
		"snippet": inboxLine(snippetSource), "inbox": others, "blur": o.Inbox == nil,
		"tabs": tabs, "bar": len(tabs) > 1, "opened": opened, "open_tab": rowOpens,
		"now": now.Format("3:04 PM"),
	} {
		data[k] = v
	}
	return data, nil
}

// uid is unique per preview, so two on one page don't share a radio group or an id.
func uid() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return "mp" + hex.EncodeToString(b)
}
