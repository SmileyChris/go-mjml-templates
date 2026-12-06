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
	if !strings.Contains(body, `<form`) {
		t.Error("no form to change the data")
	}
}

func TestTheFormChangesTheEmailAndItsValuesStayEscaped(t *testing.T) {
	q := url.Values{"names": {`<script>alert(1)</script>`}, "note": {`" onmouseover="alert(2)`}, "business": {"Smith & Co"}}
	_, body := get(t, "/?"+q.Encode())
	if strings.Contains(body, "<script>alert(1)") {
		t.Error("script live in the page")
	}
	if !strings.Contains(body, "Smith &amp; Co invoice INV-0042") {
		t.Error("business name not used in the subject")
	}
	// The email itself, as served raw, must keep the values inert too.
	_, html := get(t, "/email.html?"+q.Encode())
	if strings.Contains(html, "<script>alert(1)") || strings.Contains(html, `" onmouseover="`) {
		t.Error("value live in the email HTML")
	}
}

func TestTheRawPartsAreServed(t *testing.T) {
	if code, html := get(t, "/email.html"); code != http.StatusOK || !strings.HasPrefix(html, "<!doctype html>") {
		t.Errorf("html: %d %.60s", code, html)
	}
	if code, text := get(t, "/email.txt?names=Ann"); code != http.StatusOK || !strings.Contains(text, "Kia ora Ann,") {
		t.Errorf("text: %d %s", code, text)
	}
}

func TestLinksAreAbsoluteAgainstTheDemoAddress(t *testing.T) {
	if _, text := get(t, "/email.txt"); !strings.Contains(text, "View online: http://localhost:8080/i/8f2c/") {
		t.Error(text)
	}
}
