package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func get(t *testing.T, path string) (int, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	newHandler("http://localhost:8080").ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	return rec.Code, rec.Body.String()
}

func TestThePreviewPageShowsTheInvoiceEmail(t *testing.T) {
	code, body := get(t, "/")
	if code != http.StatusOK || !strings.Contains(body, `class="mjml-preview"`) || !strings.Contains(body, "Paperplane invoice INV-0042") {
		t.Fatalf("%d %.300s", code, body)
	}
}

func TestTheFormHasBusinessAndNoteOnly(t *testing.T) {
	_, body := get(t, "/")
	for _, want := range []string{`name="business"`, `<textarea name="note"`} {
		if !strings.Contains(body, want) {
			t.Errorf("form is missing %s", want)
		}
	}
	for _, gone := range []string{"<button", `name="names"`, `name="total"`, `name="links"`} {
		if strings.Contains(body, gone) {
			t.Errorf("form still has %s", gone)
		}
	}
}

func TestThePreviewFragmentIsServedForTheLiveUpdate(t *testing.T) {
	code, body := get(t, "/preview?business=Acme")
	if code != http.StatusOK || strings.Contains(body, "<!doctype") || !strings.HasPrefix(body, `<div class="mjml-preview"`) {
		t.Fatalf("%d %.120s", code, body)
	}
	if !strings.Contains(body, "Acme invoice INV-0042") {
		t.Error("business not used")
	}
}

func get2(t *testing.T, path string) string { _, b := get(t, path); return b }

func TestValuesStayEscaped(t *testing.T) {
	q := url.Values{"note": {"<script>alert(1)</script>\n\" onmouseover=\"alert(2)"}, "business": {"Smith & Co"}}
	if body := get2(t, "/?"+q.Encode()); strings.Contains(body, "<script>alert(1)") || !strings.Contains(body, "Smith &amp; Co invoice INV-0042") {
		t.Error("page: script live or business missing")
	}
	html := get2(t, "/email.html?"+q.Encode())
	if strings.Contains(html, "<script>alert(1)") || strings.Contains(html, `" onmouseover="`) {
		t.Error("value live in the email HTML")
	}
}

func TestAMultilineNoteKeepsItsLinesAndParagraphs(t *testing.T) {
	q := url.Values{"note": {"Line one\r\nLine two\r\n\r\nSecond paragraph"}}
	html := get2(t, "/email.html?"+q.Encode())
	if !strings.Contains(html, "Line one<br>Line two") {
		t.Error("single newline is not a <br>")
	}
	if !strings.Contains(html, ">Second paragraph</p>") {
		t.Error("blank line does not start a paragraph")
	}
	if text := get2(t, "/email.txt?"+q.Encode()); !strings.Contains(text, "Line one\nLine two\n\nSecond paragraph") {
		t.Errorf("text part: %q", text)
	}
}

func TestTheRawPartsAreServedWithAbsoluteLinks(t *testing.T) {
	if code, html := get(t, "/email.html"); code != http.StatusOK || !strings.HasPrefix(html, "<!doctype html>") {
		t.Errorf("html: %d %.60s", code, html)
	}
	if _, text := get(t, "/email.txt"); !strings.Contains(text, "View online: http://localhost:8080/i/8f2c/") {
		t.Error(text)
	}
}

func TestAnAddressInTheNoteIsALinkInTheEmail(t *testing.T) {
	q := url.Values{"note": {"See https://x.test/a?b=1&c=2. Or javascript:alert(1)"}}
	html := get2(t, "/email.html?"+q.Encode())
	if !strings.Contains(html, `<a href="https://x.test/a?b=1&amp;c=2" style="color:#1d6fa5">x.test/a?b=1&amp;c=2</a>.`) {
		t.Error("bare address not linked, or the full stop was taken into it")
	}
	if strings.Contains(html, `href="javascript:`) {
		t.Error("javascript: linked")
	}
	// The preview keeps it disarmed, showing where it points.
	if shown := get2(t, "/preview?links=1&"+q.Encode()); !strings.Contains(shown, "data-mp-href=&#34;https://x.test/a?b=1&amp;amp;c=2&#34; title=&#34;https://x.test/a?b=1&amp;amp;c=2&#34;") {
		t.Error("the link is not disarmed in the HTML tab")
	}
}

func TestTheDefaultNoteHasALink(t *testing.T) {
	if html := get2(t, "/email.html"); !strings.Contains(html, `<a href="https://booking.example.com/" style="color:#1d6fa5">booking.example.com/</a>`) {
		t.Error("the default note's address is not a link")
	}
}

func TestTheInvoicePDFIsServedAndItsChipLinksToIt(t *testing.T) {
	rec := httptest.NewRecorder()
	newHandler("http://localhost:8080").ServeHTTP(rec, httptest.NewRequest("GET", "/INV-0042.pdf?business=Acme", nil))
	pdf := rec.Body.String()
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/pdf" {
		t.Fatalf("%d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	if !strings.HasPrefix(pdf, "%PDF-1.4") || !strings.HasSuffix(strings.TrimSpace(pdf), "%%EOF") || !strings.Contains(pdf, "(Acme)") {
		t.Errorf("not the invoice PDF: %.200q", pdf)
	}
	// The xref table points at each object.
	if !strings.Contains(pdf, "xref") || !strings.Contains(pdf, "startxref") {
		t.Error("no xref")
	}
	_, body := get(t, "/?business=Acme")
	if !strings.Contains(body, `<a href="/INV-0042.pdf?business=Acme" target="_blank" rel="noopener" title="application/pdf">INV-0042.pdf`) {
		t.Error("the chip doesn't link to the PDF")
	}
}

func TestThePDFEscapesItsText(t *testing.T) {
	if got := pdfText(`a (b) \c`); got != `a \(b\) \\c` {
		t.Errorf("%q", got)
	}
}

func TestTheNoteTakesMarkup(t *testing.T) {
	q := url.Values{"note": {"*Thanks* for `INV-0042`, [see the guide](https://x.test/guide)"}}
	html := get2(t, "/email.html?"+q.Encode())
	for _, want := range []string{"<strong>Thanks</strong>", ">INV-0042</code>", `<a href="https://x.test/guide" style="color:#1d6fa5">see the guide</a>`} {
		if !strings.Contains(html, want) {
			t.Errorf("HTML is missing %s", want)
		}
	}
	if text := get2(t, "/email.txt?"+q.Encode()); !strings.Contains(text, "Thanks for INV-0042, see the guide (https://x.test/guide)") {
		t.Errorf("text: %s", text)
	}
}

func TestThePDFIsLaidOutLikeAnInvoice(t *testing.T) {
	pdf := string(invoicePDF(form{Business: "Acme", Note: ""}.email()))
	for _, want := range []string{
		"0.094 0.133 0.192 rg", // the navy band, from the business's neutral colour
		"(TAX INVOICE)", "(Bill to)", "(Sam)", "(Invoice)", "(INV-0042)", "(Due)",
		"(Description)", "(Amount)", "(Design and development, November 2026)",
		"($1,073.48)", "(GST 15%)", "($161.02)", "(Total NZD)", "($1,234.50)",
		"(Pay to)", "(12-3456-0123456-00)",
		"/Helvetica-Bold",
	} {
		if !strings.Contains(pdf, want) {
			t.Errorf("PDF is missing %s", want)
		}
	}
}

func TestTextWidthRightAlignsAmounts(t *testing.T) {
	// Helvetica: digits and $ are 556/1000 of the size, , and . 278.
	if got := textWidth("$1,234.50", 10); got != (556*7+278*2)*10/1000.0 {
		t.Errorf("%v", got)
	}
}
