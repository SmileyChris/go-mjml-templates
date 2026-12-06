package mjmltemplate

import (
	"crypto/tls"
	"net/http/httptest"
	"testing"
)

func TestAbsolutiseRewritesARootRelativeHref(t *testing.T) {
	for _, base := range []string{"https://x.nz", "https://x.nz/"} {
		got := Absolutise(`<a href="/i/abc/">x</a>`, base)
		if want := `<a href="https://x.nz/i/abc/">x</a>`; got != want {
			t.Errorf("base %q: got %q, want %q", base, got, want)
		}
	}
}

func TestAbsolutiseResolvesAPathRelativeURLAgainstTheRoot(t *testing.T) {
	got := Absolutise(`<img src="images/a.png">`, "https://x.nz")
	if want := `<img src="https://x.nz/images/a.png">`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestAbsolutiseLeavesNonRelativeURLsAlone(t *testing.T) {
	for _, url := range []string{"https://a", "mailto:a@b", "tel:1", "data:image/png;base64,x", "//cdn/x", "#top", "", "HTTPS://A"} {
		in := `<a href="` + url + `">x</a>`
		if got := Absolutise(in, "https://x.nz"); got != in {
			t.Errorf("%q: got %q", url, got)
		}
	}
}

func TestAbsolutiseRewritesSrcAndBackgroundToo(t *testing.T) {
	got := Absolutise(`<img src="/a.png"><td background="/b.png">`, "https://x.nz")
	if want := `<img src="https://x.nz/a.png"><td background="https://x.nz/b.png">`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestAbsolutiseRewritesCSSURLValuesQuotedOrBare(t *testing.T) {
	cases := map[string]string{
		`url(/a.png)`:       `url(https://x.nz/a.png)`,
		`url('/a.png')`:     `url('https://x.nz/a.png')`,
		`url("/a.png")`:     `url("https://x.nz/a.png")`,
		`url( /a.png )`:     `url(https://x.nz/a.png)`,
		`url(data:x)`:       `url(data:x)`,
		`url('https://y/')`: `url('https://y/')`,
	}
	for in, want := range cases {
		if got := Absolutise(in, "https://x.nz"); got != want {
			t.Errorf("%s: got %q, want %q", in, got, want)
		}
	}
}

func TestAbsolutiseWithoutABaseChangesNothing(t *testing.T) {
	in := `<a href="/a">x</a>`
	if got := Absolutise(in, ""); got != in {
		t.Errorf("got %q", got)
	}
}

func TestBaseURLFromRequest(t *testing.T) {
	r := httptest.NewRequest("GET", "http://x.nz/a/b", nil)
	if got := BaseURLFromRequest(r); got != "http://x.nz" {
		t.Errorf("plain: got %q", got)
	}
	// Behind a proxy the header is not trusted: pass WithBaseURL instead.
	r.Header.Set("X-Forwarded-Proto", "https")
	if got := BaseURLFromRequest(r); got != "http://x.nz" {
		t.Errorf("forwarded header should be ignored: got %q", got)
	}
	r.TLS = &tls.ConnectionState{}
	if got := BaseURLFromRequest(r); got != "https://x.nz" {
		t.Errorf("tls: got %q", got)
	}
}
