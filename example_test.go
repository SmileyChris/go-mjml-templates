package mjmltemplate_test

import (
	"embed"
	"fmt"
	stdhtml "html"
	"html/template"
	"regexp"
	"strings"
	"time"

	mjmltemplate "github.com/SmileyChris/go-mjml-templates"
)

//go:embed cmd/demo/email/*
var emails embed.FS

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
	Names    string // who the greeting is to
	Note     string // a personal message after the greeting
	Link     string // the invoice's page, relative: made absolute on render
}

// dollars writes 1234.5 as "$1,234.50".
func dollars(amount float64) string {
	s := fmt.Sprintf("%.2f", amount)
	whole, cents := s[:len(s)-3], s[len(s)-3:]
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "," + whole[i:]
	}
	return "$" + whole + cents
}

var blankLine = regexp.MustCompile(`\n\s*\n`)

// paragraphs is a note as HTML: escaped, a blank line starting a paragraph and a single newline a <br>.
func paragraphs(note string) template.HTML {
	var b strings.Builder
	for i, para := range blankLine.Split(strings.TrimSpace(note), -1) {
		margin := "0"
		if i > 0 {
			margin = "14px 0 0"
		}
		fmt.Fprintf(&b, `<p style="margin: %s">%s</p>`, margin, strings.ReplaceAll(stdhtml.EscapeString(para), "\n", "<br>"))
	}
	return template.HTML(b.String())
}

func ExampleSet_Render() {
	set := mjmltemplate.Must(mjmltemplate.New(
		mjmltemplate.WithBaseURL("https://invoices.example.nz"),
		mjmltemplate.WithFuncs(template.FuncMap{"dollars": dollars, "paragraphs": paragraphs}),
	).ParseFS(emails, "cmd/demo/email/*"))

	parts, err := set.Render("cmd/demo/email/invoice.mjml", InvoiceEmail{
		Business: Business{
			Name: "Paperplane", Email: "accounts@paperplane.example", Greeting: "Kia ora", Signoff: "Ngā mihi",
			LinkColour: "#1d6fa5", NeutralColour: "#182231",
		},
		Invoice: Invoice{Number: "INV-0042", Period: "November 2026", Total: 1234.5, Due: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)},
		Names:   "Sam",
		Note:    "Thanks for a great month.",
		Link:    "/i/8f2c/",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(parts.Subject)
	fmt.Println("---")
	fmt.Print(parts.Text)
	// Output:
	// Paperplane invoice INV-0042 — November 2026
	// ---
	// Kia ora Sam,
	//
	// Thanks for a great month.
	//
	// Invoice INV-0042 for November 2026 is attached.
	//
	// Total: $1,234.50 NZD, due 20 December 2026.
	// View online: https://invoices.example.nz/i/8f2c/
	//
	// Ngā mihi,
	// Paperplane
}
