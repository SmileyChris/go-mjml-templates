package plaintext

import (
	"strings"
	"testing"

	mjmltemplate "github.com/SmileyChris/go-mjml-templates"
)

// text renders an MJML body through the real pipeline, then makes its plain text.
func text(t *testing.T, body string) string {
	t.Helper()
	src := `<mjml><mj-head><mj-title>S</mj-title></mj-head><mj-body><mj-section><mj-column>` + body + `</mj-column></mj-section></mj-body></mjml>`
	s, err := mjmltemplate.New().Parse("t.mjml", src, "x")
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.Render("t.mjml", nil)
	if err != nil {
		t.Fatal(err)
	}
	return from(t, p.HTML)
}

func from(t *testing.T, html string) string {
	t.Helper()
	out, err := FromHTML(html)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func check(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s\n(got %q)", got, want, got)
	}
}

func TestLayoutTablesLeaveNoTableBehind(t *testing.T) {
	check(t, text(t, "<mj-text>Kia ora Ann,</mj-text><mj-text>Your invoice is attached.</mj-text>"),
		"Kia ora Ann,\n\nYour invoice is attached.\n")
}

func TestARealTableIsStillATable(t *testing.T) {
	check(t, text(t, "<mj-table><tr><th>Item</th><th>Amount</th></tr><tr><td>Hosting</td><td>$50.00</td></tr></mj-table>"),
		"| Item    | Amount |\n|---------|--------|\n| Hosting | $50.00 |\n")
}

func TestATablesColumnsLineUpWhateverTheCellWidths(t *testing.T) {
	out := text(t, "<mj-table><tr><th>Item</th><th>Amount</th></tr><tr><td>Extra seats x2</td><td>$30.00</td></tr><tr><td>Pro</td><td>$99.00</td></tr></mj-table>")
	widths := map[int]bool{}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		widths[len([]rune(line))] = true
	}
	if len(widths) != 1 {
		t.Errorf("rows differ in width:\n%s", out)
	}
}

func TestATableWithoutAHeaderRowHasNoRule(t *testing.T) {
	check(t, text(t, "<mj-table><tr><td>Total</td><td>$1,234.50</td></tr><tr><td>Due</td><td>20 December</td></tr></mj-table>"),
		"| Total | $1,234.50   |\n| Due   | 20 December |\n")
}

func TestBoldAndItalicArePlainWordsNotMarkdown(t *testing.T) {
	check(t, text(t, "<mj-text>Receipt <strong>#10482</strong>, <em>paid</em> and <b>filed</b>.</mj-text>"),
		"Receipt #10482, paid and filed.\n")
}

func TestAButtonIsItsLabelAndURL(t *testing.T) {
	check(t, text(t, `<mj-button href="https://x.test/i/1">View <b>your</b> invoice</mj-button>`),
		"View your invoice: https://x.test/i/1\n")
}

func TestAnInlineLinkIsItsLabelAndURLInParens(t *testing.T) {
	check(t, text(t, `<mj-text>see <a href="https://x.test/">here</a> for more</mj-text>`),
		"see here (https://x.test/) for more\n")
}

func TestALinksURLIsNotBackslashEscaped(t *testing.T) {
	check(t, text(t, `<mj-text><a href="https://x.test/a_(b)">docs [v2]</a></mj-text>`),
		"docs [v2] (https://x.test/a_(b))\n")
}

func TestALinkWhoseLabelIsItsAddressIsJustTheAddress(t *testing.T) {
	check(t, text(t, `<mj-text><a href="https://x.test/">https://x.test/</a></mj-text>`), "https://x.test/\n")
	check(t, text(t, `<mj-text><a href="mailto:hi@x.test">hi@x.test</a></mj-text>`), "hi@x.test\n")
	check(t, text(t, `<mj-text><a href="tel:+64211234567">+64211234567</a></mj-text>`), "+64211234567\n")
}

func TestAMailtoLinkWithAnotherLabelKeepsTheAddress(t *testing.T) {
	check(t, text(t, `<mj-text><a href="mailto:hi@x.test">email us</a></mj-text>`), "email us (mailto:hi@x.test)\n")
}

func TestALinkWithNoLabelOrNoDestinationIsNotAURLOnItsOwn(t *testing.T) {
	check(t, text(t, `<mj-text>a<a href="https://x.test/"> </a>b</mj-text>`), "ab\n")
	check(t, text(t, `<mj-text><a href="#top">back to top</a></mj-text>`), "back to top\n")
	check(t, text(t, `<mj-text><a>no href</a></mj-text>`), "no href\n")
}

func TestNamedEntitiesKeepTheirCharacters(t *testing.T) {
	check(t, text(t, "<mj-text>caf&eacute; &copy; 2026 &mdash; M&amacr;ori &hellip;</mj-text>"), "café © 2026 — Māori …\n")
}

func TestNoTrailingSpaces(t *testing.T) {
	check(t, text(t, "<mj-text>Ngā mihi, <br>Chris</mj-text>"), "Ngā mihi,\nChris\n")
}

func TestEscapedCharactersInAButtonOrTextComeOutPlain(t *testing.T) {
	check(t, text(t, `<mj-text>Terms &amp; conditions</mj-text><mj-button href="https://x.test/t">Ann&#39;s terms &amp; conditions</mj-button>`),
		"Terms & conditions\n\nAnn's terms & conditions: https://x.test/t\n")
}

func TestALineThatLooksLikeAMarkdownListIsNotEscaped(t *testing.T) {
	for _, line := range []string{"1. First", "12. Twelve", "- Dash", "+ Plus"} {
		check(t, from(t, "<p>"+line+"</p>"), line+"\n")
	}
}

func TestHeadingsAreUnderlinedForH1AndH2AndPlainBelow(t *testing.T) {
	check(t, from(t, "<h1>Your <em>invoice</em></h1><h2>Payment</h2><h3>Notes</h3><p>Body</p>"),
		"Your invoice\n============\n\nPayment\n-------\n\nNotes\n\nBody\n")
}

func TestTheTwoShallowestHeadingLevelsUsedAreTheOnesUnderlined(t *testing.T) {
	check(t, from(t, "<h2>Invoice</h2><h3>Payment</h3><h4>Notes</h4><p>Body</p>"),
		"Invoice\n=======\n\nPayment\n-------\n\nNotes\n\nBody\n")
}

func TestALoneHeadingLevelIsUnderlinedWhateverItIs(t *testing.T) {
	check(t, from(t, "<h3>Thanks</h3><p>Body</p>"), "Thanks\n======\n\nBody\n")
}

func TestAHeadingWithNoWordsTakesNoLevelAndPrintsNothing(t *testing.T) {
	check(t, from(t, `<h1><img src="https://x.test/logo.png" alt=""></h1><h2>Invoice</h2><h3>Payment</h3>`),
		"Invoice\n=======\n\nPayment\n-------\n")
}

// Not in the Python package: the hidden preview line (<mj-preview>) and other display:none
// content isn't text a reader sees, so it isn't in the text either.
func TestHiddenContentIsLeftOut(t *testing.T) {
	src := `<mjml><mj-head><mj-title>S</mj-title><mj-preview>Hidden preview&nbsp;&zwnj;</mj-preview></mj-head><mj-body><mj-section><mj-column><mj-text>Shown</mj-text></mj-column></mj-section></mj-body></mjml>`
	s, err := mjmltemplate.New().Parse("t.mjml", src, "x")
	if err != nil {
		t.Fatal(err)
	}
	p, _ := s.Render("t.mjml", nil)
	check(t, from(t, p.HTML), "Shown\n")
}

func TestListsAndRules(t *testing.T) {
	check(t, from(t, "<ul><li>One</li><li>Two</li></ul><hr><ol><li>First</li><li>Second</li></ol>"),
		"- One\n- Two\n\n----\n\n1. First\n2. Second\n")
}

func TestItIsAFallbackForASet(t *testing.T) {
	s, err := mjmltemplate.New(mjmltemplate.WithTextFallback(FromHTML)).Parse("t.mjml",
		`<mjml><mj-head><mj-title>S</mj-title></mj-head><mj-body><mj-section><mj-column><mj-text>Hi</mj-text></mj-column></mj-section></mj-body></mjml>`, "")
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.Render("t.mjml", nil)
	if err != nil || p.Text != "Hi\n" {
		t.Errorf("%q %v", p.Text, err)
	}
}

func TestNoWordsIsNoText(t *testing.T) {
	check(t, from(t, ""), "")
	check(t, from(t, `<div style="display: none">x</div><img src="a.png" alt="Logo">`), "")
}

func TestARaggedTableIsPaddedOut(t *testing.T) {
	check(t, from(t, "<table><tr><th>A</th><th>B</th></tr><tr><td>1</td></tr></table>"),
		"| A | B |\n|---|---|\n| 1 |   |\n")
}

func TestATableInsideALayoutCellIsStillATable(t *testing.T) {
	check(t, from(t, `<table role="presentation"><tr><td><p>Before</p><table><tr><td>a</td><td>b</td></tr></table></td></tr></table>`),
		"Before\n\n| a | b |\n")
}

func TestALinkLabelledWithItsAddressLessTheSchemeIsTheAddress(t *testing.T) {
	check(t, from(t, `<p>Go to <a href="https://booking.example.com/">booking.example.com</a> now</p>`),
		"Go to https://booking.example.com/ now\n")
}

func TestAButtonWithNowhereToGoIsItsLabel(t *testing.T) {
	check(t, from(t, `<table role="presentation"><tr><td><a href="#">Nothing</a></td></tr></table>`), "Nothing\n")
}

func TestANestedListIsIndentedUnderItsItem(t *testing.T) {
	check(t, from(t, `<ol start="3"><li>Three<ul><li>a</li><li>b</li></ul></li><li>Four</li></ol>`),
		"3. Three\n   - a\n   - b\n4. Four\n")
}

func TestPreformattedTextKeepsItsSpacing(t *testing.T) {
	check(t, from(t, "<p>Run</p><pre>\ngo  test\n  ./...\n</pre>"), "Run\n\ngo  test\n  ./...\n")
}
