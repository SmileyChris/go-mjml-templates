package mjmltemplate

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// Relative URLs are no use in an email: nothing resolves them once the message leaves.

var (
	attrURL = regexp.MustCompile(`\b(href|src|background)="([^"]*)"`)
	// RE2 has no backreferences, so each quoting is its own alternative.
	cssURL = regexp.MustCompile(`url\(\s*(?:'([^']*)'|"([^"]*)"|([^'")\s]*))\s*\)`)
	// A scheme, a protocol-relative host, a bare fragment or nothing at all: already as absolute
	// as it is going to get, or not a location to resolve.
	skipURL = regexp.MustCompile(`(?i)^(?:[a-z][a-z0-9+.-]*:|//|#|$)`)
)

// Absolutise rewrites every relative href, src, background and CSS url() in html against base.
// With no base it returns html unchanged.
func Absolutise(html, base string) string {
	if base == "" {
		return html
	}
	root, err := url.Parse(strings.TrimRight(base, "/") + "/")
	if err != nil {
		return html
	}
	resolve := func(u string) (string, bool) {
		if skipURL.MatchString(u) {
			return u, false
		}
		ref, err := url.Parse(u)
		if err != nil {
			return u, false
		}
		return root.ResolveReference(ref).String(), true
	}
	html = attrURL.ReplaceAllStringFunc(html, func(m string) string {
		parts := attrURL.FindStringSubmatch(m)
		if abs, ok := resolve(parts[2]); ok {
			return parts[1] + `="` + abs + `"`
		}
		return m
	})
	return cssURL.ReplaceAllStringFunc(html, func(m string) string {
		parts := cssURL.FindStringSubmatch(m)
		quote, u := "", parts[3]
		switch {
		case strings.Contains(m, "'"):
			quote, u = "'", parts[1]
		case strings.Contains(m, `"`):
			quote, u = `"`, parts[2]
		}
		if abs, ok := resolve(u); ok {
			return "url(" + quote + abs + quote + ")"
		}
		return m
	})
}

// BaseURLFromRequest is the scheme and host the request came in on: https when it arrived over
// TLS, else http. It does not trust X-Forwarded-Proto; behind a proxy, give the set WithBaseURL.
func BaseURLFromRequest(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}
