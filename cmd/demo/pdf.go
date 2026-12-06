package main

import (
	"bytes"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// invoicePDF is a one-page A4 invoice, enough to attach, so the preview's chip has something real to
// open. Written by hand, with the two Helvetica fonts every PDF reader has, so the demo needs nothing
// beyond the module.
func invoicePDF(e InvoiceEmail) []byte {
	const (
		left, right = 56.0, 539.0 // margins on a 595pt-wide page
		top         = 842.0
	)
	ink := rgb("#182231")
	muted := rgb("#667387")
	rule := rgb("#e7eaee")
	accent := rgb(e.Business.LinkColour)
	band := rgb(e.Business.NeutralColour)

	total := e.Invoice.Total
	excl := math.Round(total/1.15*100) / 100
	gst := math.Round((total-excl)*100) / 100

	var p pdfPage
	// The band: the email's masthead colour, the business's name and what this is.
	p.rect(0, top-110, 595, 110, band)
	p.text(left, top-62, "F2", 24, rgb("#ffffff"), e.Business.Name)
	p.text(left, top-82, "F1", 10, rgb("#c9d1dc"), e.Business.Email)
	p.textRight(right, top-62, "F2", 11, rgb("#ffffff"), "TAX INVOICE")

	// Who it's to, and the invoice's facts.
	y := top - 160
	p.text(left, y, "F1", 9, muted, "Bill to")
	p.text(left, y-16, "F2", 12, ink, e.Names)
	for i, kv := range [][2]string{
		{"Invoice", e.Invoice.Number},
		{"Issued", e.Invoice.Due.AddDate(0, 0, -20).Format("2 January 2006")},
		{"Due", e.Invoice.Due.Format("2 January 2006")},
	} {
		row := y - float64(i)*18
		p.text(360, row, "F1", 9, muted, kv[0])
		p.textRight(right, row, "F2", 10, ink, kv[1])
	}

	// The lines: one item, then GST and the total.
	y = top - 270
	p.text(left, y, "F2", 9, accent, "Description")
	p.textRight(right, y, "F2", 9, accent, "Amount")
	p.line(left, y-8, right, y-8, 1, accent)
	y -= 28
	p.text(left, y, "F1", 11, ink, "Design and development, "+e.Invoice.Period)
	p.textRight(right, y, "F1", 11, ink, dollars(excl))
	p.line(left, y-12, right, y-12, 0.75, rule)
	y -= 34
	p.text(330, y, "F1", 10, muted, "Subtotal (excl. GST)")
	p.textRight(right, y, "F1", 10, ink, dollars(excl))
	y -= 18
	p.text(330, y, "F1", 10, muted, "GST 15%")
	p.textRight(right, y, "F1", 10, ink, dollars(gst))
	p.line(330, y-10, right, y-10, 1, ink)
	y -= 30
	p.text(330, y, "F2", 12, ink, "Total NZD")
	p.textRight(right, y, "F2", 14, ink, dollars(total))

	// How to pay.
	y -= 70
	p.rect(left, y-58, right-left, 74, rgb("#f2f4f6"))
	p.text(left+16, y-4, "F2", 9, accent, "Pay to")
	p.text(left+16, y-22, "F1", 10, ink, e.Business.Name)
	p.text(left+16, y-38, "F1", 10, ink, "12-3456-0123456-00")
	p.text(300, y-22, "F1", 10, muted, "Reference")
	p.text(300, y-38, "F2", 10, ink, e.Invoice.Number)

	p.line(left, 76, right, 76, 0.75, rule)
	p.text(left, 60, "F1", 8, muted, "Made by the go-mjml-templates demo. Not a real invoice.")

	return p.pdf()
}

// pdfPage collects a content stream: rectangles, lines and text in PDF's own operators.
type pdfPage struct{ b strings.Builder }

func (p *pdfPage) rect(x, y, w, h float64, fill string) {
	fmt.Fprintf(&p.b, "%s rg %s %s %s %s re f\n", fill, num(x), num(y), num(w), num(h))
}

func (p *pdfPage) line(x1, y1, x2, y2, width float64, colour string) {
	fmt.Fprintf(&p.b, "%s RG %s w %s %s m %s %s l S\n", colour, num(width), num(x1), num(y1), num(x2), num(y2))
}

func (p *pdfPage) text(x, y float64, font string, size float64, colour, s string) {
	fmt.Fprintf(&p.b, "BT %s rg /%s %s Tf %s %s Td (%s) Tj ET\n", colour, font, num(size), num(x), num(y), pdfText(s))
}

// textRight ends the text at x. The width is estimated from Helvetica's metrics.
func (p *pdfPage) textRight(x, y float64, font string, size float64, colour, s string) {
	p.text(x-textWidth(s, size), y, font, size, colour, s)
}

func (p *pdfPage) pdf() []byte {
	content := p.b.String()
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 4 0 R /F2 5 0 R >> >> /Contents 6 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(content), content),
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

// helvetica is the advance width, in 1/1000 of the font size, of the characters a right-aligned
// value uses. Anything else counts as a digit's width: close enough for a demo's dates and names.
var helvetica = map[rune]float64{
	' ': 278, ',': 278, '.': 278, '-': 333, '%': 889, '$': 556,
	'J': 500, 'F': 611, 'M': 833, 'A': 667, 'S': 667, 'O': 778, 'N': 722, 'D': 722,
	'T': 611, 'X': 667, 'I': 278, 'V': 667, 'C': 722, 'E': 667, 'Z': 611,
	'a': 556, 'b': 556, 'c': 500, 'e': 556, 'g': 556, 'h': 556, 'i': 222, 'l': 222,
	'm': 833, 'n': 556, 'o': 556, 'p': 556, 'r': 333, 's': 500, 't': 278, 'u': 556,
	'v': 500, 'y': 500,
}

func textWidth(s string, size float64) float64 {
	var w float64
	for _, r := range s {
		if v, ok := helvetica[r]; ok {
			w += v
		} else {
			w += 556
		}
	}
	return w * size / 1000
}

// rgb is a "#rrggbb" colour as PDF's "r g b", or ink if it can't be read.
func rgb(hex string) string {
	hex = strings.TrimPrefix(hex, "#")
	v, err := strconv.ParseUint(hex, 16, 32)
	if len(hex) != 6 || err != nil {
		return "0.094 0.133 0.192"
	}
	part := func(shift uint) string { return num(math.Round(float64(v>>shift&0xff)/255*1000) / 1000) }
	return part(16) + " " + part(8) + " " + part(0)
}

func num(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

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
