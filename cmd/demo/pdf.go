package main

import (
	"bytes"
	"fmt"
	"strings"
)

// invoicePDF is a one-page PDF of the invoice: just enough to attach, so the preview's chip has
// something real to open. Written by hand so the demo needs nothing beyond the module.
func invoicePDF(e InvoiceEmail) []byte {
	type line struct {
		size   int
		y      int
		text   string
		colour string // "r g b" fill
	}
	lines := []line{
		{22, 770, e.Business.Name, "0.094 0.133 0.192"},
		{11, 750, e.Business.Email, "0.4 0.45 0.53"},
		{16, 700, "Tax invoice " + e.Invoice.Number, "0.094 0.133 0.192"},
		{11, 680, e.Invoice.Period, "0.4 0.45 0.53"},
		{11, 640, "To: " + e.Names, "0.094 0.133 0.192"},
		{11, 610, "Total: " + dollars(e.Invoice.Total) + " NZD", "0.094 0.133 0.192"},
		{11, 592, "Due: " + e.Invoice.Due.Format("2 January 2006"), "0.094 0.133 0.192"},
		{9, 60, "Made by the go-mjml-templates demo. Not a real invoice.", "0.4 0.45 0.53"},
	}
	var content strings.Builder
	for _, l := range lines {
		fmt.Fprintf(&content, "BT %s rg /F1 %d Tf 56 %d Td (%s) Tj ET\n", l.colour, l.size, l.y, pdfText(l.text))
	}

	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", content.Len(), content.String()),
	}
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objects))
	for i, obj := range objects {
		offsets[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, obj)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, off := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	return b.Bytes()
}

// pdfText is s as a PDF string's contents: brackets and backslashes escaped, and each character in
// WinAnsi (Latin-1, plus the dashes), with "?" for one it can't show.
func pdfText(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '(' || r == ')' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '—':
			b.WriteString(`\227`)
		case r == '–':
			b.WriteString(`\226`)
		case r >= 32 && r < 127:
			b.WriteRune(r)
		case r >= 160 && r < 256:
			fmt.Fprintf(&b, `\%03o`, r)
		default:
			b.WriteByte('?')
		}
	}
	return b.String()
}
