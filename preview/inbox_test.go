package preview

import (
	"strings"
	"testing"
	"time"

	mjmltemplate "github.com/SmileyChris/go-mjml-templates"
)

func compiled(t *testing.T, preview string) string {
	t.Helper()
	src := `<mjml><mj-head><mj-title>Hi</mj-title>` + preview + `</mj-head><mj-body><mj-section><mj-column><mj-text>Hello <b>there</b>.</mj-text><mj-text>Second line.</mj-text></mj-column></mj-section></mj-body></mjml>`
	s, err := mjmltemplate.New().Parse("a.mjml", src, "x")
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.Render("a.mjml", nil)
	if err != nil {
		t.Fatal(err)
	}
	return p.HTML
}

func TestInboxLineIsThePreviewThenTheBodyWords(t *testing.T) {
	line := inboxLine(compiled(t, "<mj-preview>Your receipt</mj-preview>"))
	if !strings.HasPrefix(line, "Your receipt Hello there. Second line.") {
		t.Errorf("%q", line)
	}
}

func TestInboxLineWithoutAPreviewIsTheBodyWords(t *testing.T) {
	if line := inboxLine(compiled(t, "")); line != "Hello there. Second line." {
		t.Errorf("%q", line)
	}
}

func TestInboxLineStopsAtAPaddedPreview(t *testing.T) {
	padded := "Your receipt" + strings.Repeat("&zwnj;&#847;", 20)
	if line := inboxLine(compiled(t, "<mj-preview>"+padded+"</mj-preview>")); line != "Your receipt" {
		t.Errorf("%q", line)
	}
}

func TestInboxLineIsAtMost200Characters(t *testing.T) {
	long := strings.Repeat("word ", 100)
	if line := inboxLine("<body><div>" + long + "</div></body>"); len([]rune(line)) > 200 {
		t.Errorf("%d characters", len([]rune(line)))
	}
}

func TestSizeLabel(t *testing.T) {
	cases := map[int64]string{1: "1 byte", 512: "512 bytes", 1536: "1.5 KB", 2048: "2.0 KB", 3 * 1024 * 1024: "3.0 MB", 5 << 30: "5.0 GB"}
	for n, want := range cases {
		if got := sizeLabel(n); got != want {
			t.Errorf("sizeLabel(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestNeighboursAreDatedBackFromNow(t *testing.T) {
	now := time.Date(2026, 12, 7, 9, 0, 0, 0, time.Local)
	rows := neighbours(now)
	if len(rows) != 5 || rows[0].Sender != "Harbour Hardware" || rows[1].Subject != "Sunday lunch?" {
		t.Fatalf("%+v", rows)
	}
	if rows[0].When != "7:00 AM" || rows[1].When != "Dec 5" || rows[4].When != "Nov 28" {
		t.Errorf("whens %q %q %q", rows[0].When, rows[1].When, rows[4].When)
	}
	// Just after midnight, the first row is half the time since midnight back, not 2 hours.
	if got := neighbours(time.Date(2026, 12, 7, 0, 40, 0, 0, time.Local))[0].When; got != "12:20 AM" {
		t.Errorf("after midnight: %q", got)
	}
}
