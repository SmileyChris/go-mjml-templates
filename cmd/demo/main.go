// Command demo shows the example invoice email in the preview page, with a form to change what goes
// into it: try a name with <script> or " in it and watch it stay text.
//
//	go run github.com/SmileyChris/go-mjml-templates/cmd/demo@latest
//	go run ./cmd/demo -addr :9000
package main

import (
	"embed"
	"flag"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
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

// form is the demo's inputs, with the example's values as defaults.
type form struct {
	Business, Names, Note, Total string
	Links                        bool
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
		Names:    value("names", "Sam"),
		Note:     value("note", "Thanks for a great month."),
		Total:    value("total", "1234.50"),
		Links:    q.Get("links") != "",
	}
}

func (f form) email() InvoiceEmail {
	total, _ := strconv.ParseFloat(f.Total, 64)
	return InvoiceEmail{
		Business: Business{
			Name: f.Business, Email: "accounts@paperplane.example", Greeting: "Kia ora", Signoff: "Ngā mihi",
			LinkColour: "#1d6fa5", NeutralColour: "#182231",
		},
		Invoice: Invoice{Number: "INV-0042", Period: "November 2026", Total: total, Due: time.Now().AddDate(0, 0, 20)},
		Names:   f.Names,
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
  form { display: grid; grid-template-columns: repeat(auto-fit, minmax(10rem, 1fr)); gap: .75rem; align-items: end; margin-bottom: 1rem; }
  label { display: grid; gap: .2rem; font-size: .85rem; color: #6b7280; }
  label.check { display: flex; gap: .4rem; align-items: center; }
  input[type=text] { font: inherit; padding: .4rem .5rem; border: 1px solid #d9dce1; border-radius: .4rem; background: #fff; color: #1f2933; }
  button { font: inherit; padding: .45rem .9rem; border: 0; border-radius: .4rem; background: #2563eb; color: #fff; cursor: pointer; }
  .raw { font-size: .85rem; margin-top: .75rem; }
  .raw a { color: #2563eb; }
  @media (prefers-color-scheme: dark) {
    :root { --mjml-text: #e5e7eb; --mjml-muted: #9ca3af; --mjml-card: #1f2937; --mjml-border: #374151; --mjml-bg: #111827; }
    body { color: #e5e7eb; }
    input[type=text] { background: #1f2937; color: #e5e7eb; border-color: #374151; }
  }
</style>
</head>
<body>
<main>
<h1>go-mjml-templates demo</h1>
<p>The example invoice email, rendered and previewed. Change what goes into it; try <code>&lt;script&gt;</code> or a <code>"</code>.</p>
<form>
  <label>Business<input type="text" name="business" value="{{.Form.Business}}"></label>
  <label>To<input type="text" name="names" value="{{.Form.Names}}"></label>
  <label>Note<input type="text" name="note" value="{{.Form.Note}}"></label>
  <label>Total<input type="text" name="total" value="{{.Form.Total}}" inputmode="decimal"></label>
  <label class="check"><input type="checkbox" name="links" value="1"{{if .Form.Links}} checked{{end}}> Live links</label>
  <button>Render</button>
</form>
{{if .Error}}<p role="alert">{{.Error}}</p>{{else}}{{.Fragment}}{{end}}
<div class="raw">The email on its own: <a href="/email.html?{{.Query}}">HTML</a> · <a href="/email.txt?{{.Query}}">text</a></div>
</main>
</body>
</html>`))

func newHandler(base string) http.Handler {
	emails := mjmltemplate.Must(mjmltemplate.New(
		mjmltemplate.WithBaseURL(base),
		mjmltemplate.WithFuncs(template.FuncMap{"dollars": dollars}),
	).ParseFS(emailFiles, "email/*"))
	render := func(r *http.Request) (form, mjmltemplate.Parts, error) {
		f := readForm(r)
		parts, err := emails.Render("email/invoice.mjml", f.email())
		return f, parts, err
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		f, parts, err := render(r)
		data := map[string]any{"Form": f, "Query": template.URL(r.URL.RawQuery)}
		if err != nil {
			data["Error"] = err.Error()
		} else {
			fragment, err := preview.Fragment(preview.Message{
				From:        f.Business + " <accounts@paperplane.example>",
				To:          []string{"sam@client.example"},
				Bcc:         []string{"accounts@paperplane.example"},
				Subject:     parts.Subject,
				HTML:        parts.HTML,
				Text:        parts.Text,
				Attachments: []preview.Attachment{{Name: "INV-0042.pdf", Type: "application/pdf", Size: 48213}},
			}, preview.Options{Links: f.Links})
			if err != nil {
				data["Error"] = err.Error()
			}
			data["Fragment"] = fragment
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page.Execute(w, data); err != nil {
			log.Print(err)
		}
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
