// Package plaintext makes an email's plain-text part from its HTML, for a page with no .txt
// sibling:
//
//	emails := mjmltemplate.New(mjmltemplate.WithTextFallback(plaintext.FromHTML))
//
// It reads the HTML the way a person reads the email. MJML lays everything out in tables marked
// role="presentation"; those are only layout, so their cells become paragraphs, and only a real
// table (an <mj-table>) prints as one, with its columns lined up. A button becomes "Label: url" on
// a line of its own, an inline link "label (url)", and a link whose label already is its address
// just the address. Hidden content (the <mj-preview> line) and images are left out, bold and
// italic are plain words, and the two shallowest heading levels used are underlined.
package plaintext

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// FromHTML is the plain text of an email's HTML: paragraphs separated by a blank line, no trailing
// spaces, ending in a single newline (or empty, if the email has no words).
func FromHTML(s string) (string, error) {
	doc, err := html.Parse(strings.NewReader(s))
	if err != nil {
		return "", err
	}
	c := converter{underline: underlines(doc)}
	var w writer
	c.walk(&w, doc)
	out := blankLines.ReplaceAllString(w.join("\n\n"), "\n\n")
	if out == "" {
		return "", nil
	}
	return out + "\n", nil
}

var blankLines = regexp.MustCompile(`\n{3,}`)

type converter struct {
	underline map[atom.Atom]rune // heading tag -> its underline character
}

func (c converter) walk(w *writer, n *html.Node) {
	switch n.Type {
	case html.TextNode:
		w.text(n.Data)
		return
	case html.DocumentNode:
		c.children(w, n)
		return
	case html.ElementNode:
	default:
		return // comments (Outlook's conditional tables among them) and doctypes
	}
	if hidden(n) {
		return
	}
	switch n.DataAtom {
	case atom.Head, atom.Script, atom.Style, atom.Template, atom.Noscript, atom.Img:
	case atom.Br:
		w.br()
	case atom.Hr:
		w.emit("----")
	case atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6:
		words := c.words(n)
		if words == "" {
			return
		}
		if mark, ok := c.underline[n.DataAtom]; ok {
			words += "\n" + strings.Repeat(string(mark), utf8.RuneCountInString(words))
		}
		w.emit(words)
	case atom.A:
		c.link(w, n)
	case atom.Table:
		if layout(n) {
			c.block(w, n)
		} else {
			c.table(w, n)
		}
	case atom.Ul, atom.Ol:
		c.list(w, n)
	case atom.Pre:
		w.emit(strings.Trim(textContent(n), "\n"))
	default:
		if blockTags[n.DataAtom] {
			c.block(w, n)
		} else {
			c.children(w, n)
		}
	}
}

var blockTags = map[atom.Atom]bool{
	atom.Html: true, atom.Body: true, atom.Div: true, atom.P: true, atom.Blockquote: true,
	atom.Section: true, atom.Article: true, atom.Header: true, atom.Footer: true, atom.Main: true,
	atom.Nav: true, atom.Aside: true, atom.Center: true, atom.Figure: true, atom.Figcaption: true,
	atom.Address: true, atom.Dl: true, atom.Dt: true, atom.Dd: true, atom.Li: true,
	// A layout table's parts: each cell is a paragraph of its own.
	atom.Thead: true, atom.Tbody: true, atom.Tfoot: true, atom.Tr: true, atom.Td: true, atom.Th: true,
}

func (c converter) children(w *writer, n *html.Node) {
	for k := n.FirstChild; k != nil; k = k.NextSibling {
		c.walk(w, k)
	}
}

func (c converter) block(w *writer, n *html.Node) {
	w.flush()
	c.children(w, n)
	w.flush()
}

// words is an element's text on one line, its whitespace collapsed.
func (c converter) words(n *html.Node) string {
	var sub writer
	c.children(&sub, n)
	return strings.Join(strings.Fields(sub.join(" ")), " ")
}

// link writes a button (a link that opens a layout cell) as "Label: url" on a line of its own, and
// any other link inline as "label (url)".
func (c converter) link(w *writer, n *html.Node) {
	href := strings.TrimSpace(attr(n, "href"))
	label := c.words(n)
	if button(n) {
		if label != "" {
			w.emit(linkText(label, href, ": %s"))
		}
		return
	}
	text := linkText(label, href, " (%s)")
	if text == "" {
		return
	}
	// The spaces around the label, as in "see <a> here </a>".
	content := textContent(n)
	if r, _ := utf8.DecodeRuneInString(content); unicode.IsSpace(r) {
		w.text(" ")
	}
	w.text(text)
	if r, _ := utf8.DecodeLastRuneInString(content); unicode.IsSpace(r) {
		w.text(" ")
	}
}

// linkText is a link as plain text: the label with its address put in by format. Just the label
// when there is nowhere to go, and just the address when the label already is it (a URL, an email
// address, a phone number).
func linkText(label, href, format string) string {
	if label == "" || href == "" || strings.HasPrefix(href, "#") {
		return label
	}
	same := func(a, b string) bool { return strings.TrimRight(a, "/") == strings.TrimRight(b, "/") }
	lower := strings.ToLower(href)
	if strings.HasPrefix(lower, "mailto:") || strings.HasPrefix(lower, "tel:") {
		bare, _, _ := strings.Cut(href[strings.IndexByte(href, ':')+1:], "?")
		if label == bare || label == href {
			return label
		}
	} else if same(label, href) {
		return href
	} else if _, rest, ok := strings.Cut(href, "://"); ok && same(label, rest) {
		return href // the label is the address without its https://
	}
	return label + strings.Replace(format, "%s", href, 1)
}

// button reports whether a link is the first thing in a layout table's cell: an <mj-button>.
func button(a *html.Node) bool {
	cell := a.Parent
	if cell == nil || (cell.DataAtom != atom.Td && cell.DataAtom != atom.Th) {
		return false
	}
	for k := cell.FirstChild; k != a; k = k.NextSibling {
		if k.Type == html.ElementNode || (k.Type == html.TextNode && strings.TrimSpace(k.Data) != "") {
			return false
		}
	}
	for p := cell.Parent; p != nil; p = p.Parent {
		if p.DataAtom == atom.Table {
			return layout(p)
		}
	}
	return false
}

// table writes a real table with its columns lined up, and a rule under a header row.
func (c converter) table(w *writer, n *html.Node) {
	var rows [][]string
	header := false
	var visit func(*html.Node)
	visit = func(p *html.Node) {
		for k := p.FirstChild; k != nil; k = k.NextSibling {
			switch {
			case k.Type != html.ElementNode || hidden(k):
			case k.DataAtom == atom.Tr:
				var row []string
				allTH := true
				for cell := k.FirstChild; cell != nil; cell = cell.NextSibling {
					if cell.Type == html.ElementNode && (cell.DataAtom == atom.Td || cell.DataAtom == atom.Th) && !hidden(cell) {
						row = append(row, c.words(cell))
						allTH = allTH && cell.DataAtom == atom.Th
					}
				}
				if len(row) > 0 {
					if len(rows) == 0 {
						header = allTH
					}
					rows = append(rows, row)
				}
			case k.DataAtom == atom.Thead || k.DataAtom == atom.Tbody || k.DataAtom == atom.Tfoot:
				visit(k)
			}
		}
	}
	visit(n)

	var widths []int
	for _, row := range rows {
		for i, cell := range row {
			if i == len(widths) {
				widths = append(widths, 0)
			}
			widths[i] = max(widths[i], utf8.RuneCountInString(cell))
		}
	}
	if slices.Max(append(widths, 0)) == 0 {
		return // no words in it at all
	}
	line := func(cell func(i int) string) string {
		var b strings.Builder
		for i := range widths {
			b.WriteString("|" + cell(i))
		}
		return b.String() + "|"
	}
	var lines []string
	for r, row := range rows {
		lines = append(lines, line(func(i int) string {
			var cell string
			if i < len(row) {
				cell = row[i]
			}
			return " " + cell + strings.Repeat(" ", widths[i]-utf8.RuneCountInString(cell)) + " "
		}))
		if r == 0 && header && len(rows) > 1 {
			lines = append(lines, line(func(i int) string { return strings.Repeat("-", widths[i]+2) }))
		}
	}
	w.emit(strings.Join(lines, "\n"))
}

// list writes a list's items one to a line, "- " or numbered, with an item's later lines indented
// under its first.
func (c converter) list(w *writer, n *html.Node) {
	number := 1
	if start, err := strconv.Atoi(attr(n, "start")); err == nil {
		number = start
	}
	var lines []string
	for li := n.FirstChild; li != nil; li = li.NextSibling {
		if li.Type != html.ElementNode || li.DataAtom != atom.Li || hidden(li) {
			continue
		}
		var sub writer
		c.children(&sub, li)
		mark := "- "
		if n.DataAtom == atom.Ol {
			mark = strconv.Itoa(number) + ". "
			number++
		}
		indent := strings.Repeat(" ", len(mark))
		for i, l := range strings.Split(sub.join("\n"), "\n") {
			switch {
			case i == 0:
				l = mark + l
			case l != "":
				l = indent + l
			}
			lines = append(lines, strings.TrimRight(l, " "))
		}
	}
	if len(lines) > 0 {
		w.emit(strings.Join(lines, "\n"))
	}
}

// underlines picks the two shallowest heading levels the email uses, whichever they are, to
// underline with = and then -. A heading with no words (a logo in an <h1>) doesn't take a level.
func underlines(doc *html.Node) map[atom.Atom]rune {
	var used []atom.Atom
	var visit func(*html.Node)
	visit = func(n *html.Node) {
		if n.Type == html.ElementNode && hidden(n) {
			return
		}
		switch n.DataAtom {
		case atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6:
			if strings.TrimSpace(textContent(n)) != "" && !slices.Contains(used, n.DataAtom) {
				used = append(used, n.DataAtom)
			}
			return
		}
		for k := n.FirstChild; k != nil; k = k.NextSibling {
			visit(k)
		}
	}
	visit(doc)
	slices.SortFunc(used, func(a, b atom.Atom) int { return strings.Compare(a.String(), b.String()) })
	marks := map[atom.Atom]rune{}
	for i, tag := range used[:min(2, len(used))] {
		marks[tag] = []rune("=-")[i]
	}
	return marks
}

// layout reports whether a table is only layout: MJML marks those role="presentation".
func layout(table *html.Node) bool {
	return strings.EqualFold(attr(table, "role"), "presentation")
}

// hidden reports whether an element isn't shown: the preview line MJML puts at the top of the body
// is a display:none <div>.
func hidden(n *html.Node) bool {
	if _, ok := attrOK(n, "hidden"); ok {
		return true
	}
	style := strings.ToLower(attr(n, "style"))
	return strings.Contains(strings.Join(strings.Fields(style), ""), "display:none")
}

func attr(n *html.Node, key string) string {
	v, _ := attrOK(n, key)
	return v
}

func attrOK(n *html.Node, key string) (string, bool) {
	for _, a := range n.Attr {
		if a.Namespace == "" && a.Key == key {
			return a.Val, true
		}
	}
	return "", false
}

func textContent(n *html.Node) string {
	var b strings.Builder
	var visit func(*html.Node)
	visit = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		for k := n.FirstChild; k != nil; k = k.NextSibling {
			visit(k)
		}
	}
	visit(n)
	return b.String()
}

// writer gathers the text as blocks (paragraphs, tables, lists), with whitespace collapsed the
// way a browser collapses it.
type writer struct {
	blocks []string
	line   strings.Builder // the block being written
}

// text adds words, any run of whitespace in them (a non-breaking space too) as one space.
func (w *writer) text(s string) {
	at := w.line.String()
	space := at == "" || strings.HasSuffix(at, " ") || strings.HasSuffix(at, "\n")
	for _, r := range s {
		if unicode.IsSpace(r) {
			if !space {
				w.line.WriteByte(' ')
				space = true
			}
			continue
		}
		w.line.WriteRune(r)
		space = false
	}
}

func (w *writer) br() { w.line.WriteByte('\n') }

// flush ends the block being written, if it has any words.
func (w *writer) flush() {
	lines := strings.Split(w.line.String(), "\n")
	w.line.Reset()
	for i, l := range lines {
		lines[i] = strings.TrimSpace(l)
	}
	if block := strings.Trim(strings.Join(lines, "\n"), "\n"); block != "" {
		w.blocks = append(w.blocks, block)
	}
}

// emit adds a finished block of its own.
func (w *writer) emit(block string) {
	w.flush()
	if block != "" {
		w.blocks = append(w.blocks, block)
	}
}

func (w *writer) join(sep string) string {
	w.flush()
	return strings.Join(w.blocks, sep)
}
