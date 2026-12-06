// Command demo shows the example invoice email in the preview page, re-rendered as you change the
// business name or the note: try <script> or " in one and watch it stay text.
//
//	go run github.com/SmileyChris/go-mjml-templates/cmd/demo@latest
//	go run ./cmd/demo -addr :9000
package main

import (
	"embed"
	"flag"
	"fmt"
	stdhtml "html"
	"html/template"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	mjmltemplate "github.com/SmileyChris/go-mjml-templates"
	"github.com/SmileyChris/go-mjml-templates/preview"
)

//go:embed email/*
var emailFiles embed.FS

type Business struct {
	Name, Email, Greeting, Signoff string
	LinkColour, NeutralColour      string
	LogoURL                        string
}

type Invoice struct {
	Number, Period string
	Total          float64
	Due            time.Time
}

type InvoiceEmail struct {
	Business Business
	Invoice  Invoice
	Names    string
	Note     string
	Link     string
}

// dollars writes 1234.5 as "$1,234.50".
func dollars(amount float64) string {
	s := fmt.Sprintf("%.2f", amount)
	whole, cents := s[:len(s)-3], s[len(s)-3:]
	neg := strings.HasPrefix(whole, "-")
	whole = strings.TrimPrefix(whole, "-")
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "," + whole[i:]
	}
	if neg {
		whole = "-" + whole
	}
	return "$" + whole + cents
}

var blankLine = regexp.MustCompile(`\n\s*\n`)

// bareURL is an http(s) address in a note, less trailing punctuation, as invoicing finds them.
var bareURL = regexp.MustCompile(`https?://[^\s<>"'\x60]*[^\s<>"'\x60.,;:!?)\]]`)

// linked is text escaped, with each bare address in it made a link.
func linked(text string) string {
	var b strings.Builder
	at := 0
	for _, m := range bareURL.FindAllStringIndex(text, -1) {
		url := stdhtml.EscapeString(text[m[0]:m[1]])
		b.WriteString(stdhtml.EscapeString(text[at:m[0]]))
		fmt.Fprintf(&b, `<a href="%s">%s</a>`, url, url)
		at = m[1]
	}
	b.WriteString(stdhtml.EscapeString(text[at:]))
	return b.String()
}

// paragraphs is a note as HTML: escaped, a blank line starting a paragraph, a single newline a <br>,
// and a bare address a link.
func paragraphs(note string) template.HTML {
	var b strings.Builder
	for i, para := range blankLine.Split(strings.TrimSpace(note), -1) {
		margin := "0"
		if i > 0 {
			margin = "14px 0 0"
		}
		fmt.Fprintf(&b, `<p style="margin: %s">%s</p>`, margin, strings.ReplaceAll(linked(para), "\n", "<br>"))
	}
	return template.HTML(b.String())
}

// form is the demo's inputs, with the example's values as defaults.
type form struct {
	Business, Note string
}

func readForm(r *http.Request) form {
	q := r.URL.Query()
	value := func(key, fallback string) string {
		if _, ok := q[key]; ok {
			return q.Get(key)
		}
		return fallback
	}
	return form{
		Business: value("business", "Paperplane"),
		// A textarea sends CRLF line breaks.
		Note: strings.ReplaceAll(value("note", "Thanks for a great month.\n\nThe new booking page is live at https://booking.example.com/"), "\r\n", "\n"),
	}
}

func (f form) email() InvoiceEmail {
	return InvoiceEmail{
		Business: Business{
			Name: f.Business, Email: "accounts@paperplane.example", Greeting: "Kia ora", Signoff: "Ngā mihi",
			LinkColour: "#1d6fa5", NeutralColour: "#182231",
		},
		Invoice: Invoice{Number: "INV-0042", Period: "November 2026", Total: 1234.5, Due: time.Now().AddDate(0, 0, 20)},
		Names:   "Sam",
		Note:    f.Note,
		Link:    "/i/8f2c/",
	}
}

var page = template.Must(template.New("page").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>go-mjml-templates demo</title>
<style>
  :root { --mjml-bg: #f3f4f6; }
  body { margin: 0; font: 15px/1.5 system-ui, sans-serif; color: #1f2933; background: var(--mjml-bg); }
  main { max-width: 52rem; margin: 0 auto; padding: 1.5rem 1rem; }
  h1 { font-size: 1.25rem; margin: 0 0 .25rem; }
  p { margin: 0 0 1rem; color: #6b7280; }
  form { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 2fr); gap: .75rem; align-items: start; margin-bottom: 1rem; }
  @media (max-width: 40rem) { form { grid-template-columns: minmax(0, 1fr); } }
  label { display: grid; gap: .2rem; font-size: .85rem; color: #6b7280; }
  input[type=text], textarea { font: inherit; padding: .4rem .5rem; border: 1px solid #d9dce1; border-radius: .4rem; background: #fff; color: #1f2933; }
  textarea { resize: vertical; min-height: 5.5rem; }
  .raw { font-size: .85rem; margin-top: .75rem; }
  .raw a { color: #2563eb; }
  @media (prefers-color-scheme: dark) {
    :root { --mjml-text: #e5e7eb; --mjml-muted: #9ca3af; --mjml-card: #1f2937; --mjml-border: #374151; --mjml-bg: #111827; }
    body { color: #e5e7eb; }
    input[type=text], textarea { background: #1f2937; color: #e5e7eb; border-color: #374151; }
  }
</style>
</head>
<body>
<main>
<h1>go-mjml-templates demo</h1>
<p>The example invoice email, rendered and previewed. Change what goes into it; try <code>&lt;script&gt;</code> or a <code>"</code>.</p>
<form>
  <label>Business<input type="text" name="business" value="{{.Form.Business}}"></label>
  <label>Note<textarea name="note" rows="4">{{.Form.Note}}</textarea></label>
</form>
<div id="preview" aria-live="polite">{{if .Error}}<p role="alert">{{.Error}}</p>{{else}}{{.Fragment}}{{end}}</div>
<div class="raw">The email on its own: <a href="/email.html?{{.Query}}">HTML</a> · <a href="/email.txt?{{.Query}}">text</a></div>
</main>
<script>
// Re-render as you type: fetch the new preview, keep the open tab, and keep the address and the
// raw links in step with the form.
const form = document.querySelector("form");
const out = document.getElementById("preview");
let timer, latest = 0;
async function update() {
  const query = new URLSearchParams(new FormData(form)).toString();
  const mine = ++latest;
  const response = await fetch("/preview?" + query);
  const body = await response.text();
  if (mine !== latest) return; // a newer render has started
  const open = out.querySelector("input[type=radio]:checked")?.dataset.tab;
  if (response.ok) {
    out.innerHTML = body;
    const again = open && out.querySelector('input[type=radio][data-tab="' + open + '"]');
    if (again) again.checked = true;
  } else {
    out.replaceChildren(Object.assign(document.createElement("p"), { role: "alert", textContent: body }));
  }
  history.replaceState(null, "", "/?" + query);
  document.querySelectorAll(".raw a").forEach(a => { a.search = "?" + query; });
}
form.addEventListener("input", () => { clearTimeout(timer); timer = setTimeout(update, 250); });
form.addEventListener("submit", event => { event.preventDefault(); update(); });
</script>
</body>
</html>`))

// pdfURL is the attached PDF, made from the same form values as the email.
func pdfURL(r *http.Request) string {
	if r.URL.RawQuery == "" {
		return "/INV-0042.pdf"
	}
	return "/INV-0042.pdf?" + r.URL.RawQuery
}

func newHandler(base string) http.Handler {
	emails := mjmltemplate.Must(mjmltemplate.New(
		mjmltemplate.WithBaseURL(base),
		mjmltemplate.WithFuncs(template.FuncMap{"dollars": dollars, "paragraphs": paragraphs}),
	).ParseFS(emailFiles, "email/*"))
	render := func(r *http.Request) (form, mjmltemplate.Parts, error) {
		f := readForm(r)
		parts, err := emails.Render("email/invoice.mjml", f.email())
		return f, parts, err
	}

	fragment := func(r *http.Request) (template.HTML, error) {
		f, parts, err := render(r)
		if err != nil {
			return "", err
		}
		return preview.Fragment(preview.Message{
			From:        f.Business + " <accounts@paperplane.example>",
			To:          []string{"sam@client.example"},
			Bcc:         []string{"accounts@paperplane.example"},
			Subject:     parts.Subject,
			HTML:        parts.HTML,
			Text:        parts.Text,
			Attachments: []preview.Attachment{{Name: "INV-0042.pdf", Type: "application/pdf", Size: int64(len(invoicePDF(f.email())))}},
		}, preview.Options{AttachmentURLs: map[string]string{"INV-0042.pdf": pdfURL(r)}})
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		data := map[string]any{"Form": readForm(r), "Query": template.URL(r.URL.RawQuery)}
		if html, err := fragment(r); err != nil {
			data["Error"] = err.Error()
		} else {
			data["Fragment"] = html
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page.Execute(w, data); err != nil {
			log.Print(err)
		}
	})
	mux.HandleFunc("GET /preview", func(w http.ResponseWriter, r *http.Request) {
		html, err := fragment(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, html)
	})
	mux.HandleFunc("GET /INV-0042.pdf", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", `inline; filename="INV-0042.pdf"`)
		w.Write(invoicePDF(readForm(r).email()))
	})
	mux.HandleFunc("GET /email.html", func(w http.ResponseWriter, r *http.Request) {
		_, parts, err := render(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, parts.HTML)
	})
	mux.HandleFunc("GET /email.txt", func(w http.ResponseWriter, r *http.Request) {
		_, parts, err := render(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "Subject: %s\n\n%s", parts.Subject, parts.Text)
	})
	return mux
}

func main() {
	addr := flag.String("addr", "localhost:8080", "address to listen on")
	flag.Parse()
	base := "http://" + *addr
	log.Printf("go-mjml-templates demo on %s", base)
	log.Fatal(http.ListenAndServe(*addr, newHandler(base)))
}
