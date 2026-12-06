package preview

import (
	"fmt"
	"html"
	"regexp"
	"strings"
	"time"
)

// An InboxRow is one message in the Inbox tab's mock mail client.
type InboxRow struct {
	Sender, Subject, Snippet, When string
}

var (
	// MJML's <mj-preview> comes out as a hidden div at the top of the body.
	previewDiv = regexp.MustCompile(`<div style="display:none;[^"]*">([^<]*)</div>`)
	blockEnd   = regexp.MustCompile(`</(?:div|p|td|th|table|h\d)>|<br\s*/?>`)
	anyTag     = regexp.MustCompile(`<[^>]*>`)
)

// inboxLine is what an inbox shows after the subject: the <mj-preview>, then the body's own words,
// which a client runs on into when the preview is short. A preview padded with invisible
// characters (to stop the body leaking in) leaves the client nothing to run on into.
func inboxLine(rendered string) string {
	body := rendered
	if i := strings.Index(rendered, "<body"); i >= 0 {
		body = rendered[i+len("<body"):]
	}
	preview := ""
	if m := previewDiv.FindStringSubmatchIndex(body); m != nil {
		preview = html.UnescapeString(body[m[2]:m[3]])
		body = body[:m[0]] + body[m[1]:]
	}
	body = blockEnd.ReplaceAllString(body, " ") // a block ends a word; an inline tag doesn't
	words := strings.Join(strings.Fields(html.UnescapeString(anyTag.ReplaceAllString("<body"+body, ""))), " ")
	if strings.Contains(preview, "‌") {
		return strings.TrimSpace(strings.NewReplacer("͏", "", "‌", "").Replace(preview))
	}
	line := []rune(strings.TrimSpace(strings.TrimSpace(preview) + " " + words))
	if len(line) > 200 {
		line = line[:200]
	}
	return string(line)
}

// neighbours is generic placeholder mail for the Inbox tab, dated back from now so it never looks stale.
func neighbours(now time.Time) []InboxRow {
	midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	earlier := now.Add(-min(2*time.Hour, now.Sub(midnight)/2))
	day := func(back int) string { return now.AddDate(0, 0, -back).Format("Jan 2") }
	return []InboxRow{
		{"Harbour Hardware", "Your order has shipped", "Good news, your parcel is on its way.", earlier.Format("3:04 PM")},
		{"Mum", "Sunday lunch?", "Are you free this weekend? Dad wants to try the new place by the wharf.", day(2)},
		{"City Council", "Rates instalment notice", "Your next instalment is due soon. Pay online.", day(4)},
		{"GitHub", "Pull request merged", "Your pull request was merged into main by a collaborator.", day(6)},
		{"Spark Mobile", "Your bill is ready", "Your latest bill is now available in the app.", day(9)},
	}
}

// sizeLabel is a file size as Django's filesizeformat writes it: "512 bytes", "1.5 KB".
func sizeLabel(n int64) string {
	const nbsp = " "
	if n < 1024 {
		if n == 1 {
			return "1" + nbsp + "byte"
		}
		return fmt.Sprintf("%d%sbytes", n, nbsp)
	}
	size := float64(n)
	for _, unit := range []string{"KB", "MB", "GB", "TB"} {
		size /= 1024
		if size < 1024 || unit == "TB" {
			return fmt.Sprintf("%.1f%s%s", size, nbsp, unit)
		}
	}
	panic("unreachable")
}
