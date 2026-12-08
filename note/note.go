// Package note formats a message typed into a plain box (a personal note on an invoice, say) for
// an email. A blank line starts a paragraph, a line break is a <br>, and a little markup works:
// *bold*, `code`, [words](https://…) or [words](mailto:…), and bare https:// addresses. Nothing else
// a note writes becomes markup: <b> stays text, and so does [words](javascript:…).
//
// Give a template set its funcs and call them from a page:
//
//	mjmltemplate.New(mjmltemplate.WithFuncs(note.Funcs()))
//
//	{{with .Note}}<mj-text>{{noteHTML . "#1d6fa5"}}</mj-text>{{end}}   in the .mjml
//	{{with .Note}}{{noteText .}}{{end}}                               in the .txt
package note

import (
	"fmt"
	"html"
	"html/template"
	"regexp"
	"strings"
)

var (
	markup = regexp.MustCompile(
		`\[([^\]\n]+)\]\(((?:https?://|mailto:)[^\s)]+)\)` + // 1 words, 2 address
			"|`([^`\\n]+)`" + // 3 code
			`|(https?://[^\s<>"'` + "`" + `]*[^\s<>"'` + "`" + `.,;:!?)\]])` + // 4 bare address, less trailing punctuation
			`|\*([^*\n]+)\*`) // 5 bold
	blankLine = regexp.MustCompile(`\n\s*\n`)
	scheme    = regexp.MustCompile(`^https?://`)
)

// codeStyle opens inline code, styled inline: mail clients drop a <style>.
const codeStyle = `<code style="font-family:Menlo,Consolas,monospace;font-size:90%;background:#eef1f4;padding:1px 4px;border-radius:3px">`

// Funcs is noteHTML (HTML), notePlain (Plain) and noteText (Text), for mjmltemplate.WithFuncs.
func Funcs() template.FuncMap {
	return template.FuncMap{"noteHTML": HTML, "notePlain": Plain, "noteText": Text}
}

// Plain escapes text and turns line breaks into <br>, with no markup at all.
// Use it for raw user input (support replies, issue descriptions) where * or
// URLs should stay literal text: the MJML compiler collapses whitespace, so
// CSS white-space: pre-wrap alone runs lines together.
func Plain(text string) template.HTML {
	s := strings.ReplaceAll(text, "\r\n", "\n")
	return template.HTML(strings.ReplaceAll(html.EscapeString(s), "\n", "<br>"))
}

// HTML is the note as paragraphs for an email, its links in linkColour.
func HTML(note, linkColour string) template.HTML {
	paras := blankLine.Split(strings.TrimSpace(strings.ReplaceAll(note, "\r\n", "\n")), -1)
	if len(paras) == 1 && paras[0] == "" {
		return ""
	}
	var b strings.Builder
	for i, para := range paras {
		margin := "0 0 14px"
		if i == len(paras)-1 {
			margin = "0"
		}
		fmt.Fprintf(&b, `<p style="margin:%s">%s</p>`, margin, strings.ReplaceAll(lines(para, linkColour), "\n", "<br>"))
	}
	return template.HTML(b.String())
}

func lines(text, linkColour string) string {
	link := func(url, words string) string {
		return fmt.Sprintf(`<a href="%s" style="color:%s">%s</a>`, html.EscapeString(url), html.EscapeString(linkColour), html.EscapeString(words))
	}
	var b strings.Builder
	at := 0
	for _, m := range markup.FindAllStringSubmatchIndex(text, -1) {
		group := func(n int) (string, bool) {
			if m[2*n] < 0 {
				return "", false
			}
			return text[m[2*n]:m[2*n+1]], true
		}
		b.WriteString(html.EscapeString(text[at:m[0]]))
		if words, ok := group(1); ok {
			url, _ := group(2)
			b.WriteString(link(url, words))
		} else if code, ok := group(3); ok {
			b.WriteString(codeStyle + html.EscapeString(code) + "</code>")
		} else if url, ok := group(4); ok {
			b.WriteString(link(url, scheme.ReplaceAllString(url, "")))
		} else if bold, ok := group(5); ok {
			b.WriteString("<strong>" + html.EscapeString(bold) + "</strong>")
		}
		at = m[1]
	}
	b.WriteString(html.EscapeString(text[at:]))
	return b.String()
}

// Text is the note for the plain-text part: the markers go, the words stay, and a link's address
// follows its words.
func Text(note string) string {
	return markup.ReplaceAllStringFunc(strings.ReplaceAll(note, "\r\n", "\n"), func(match string) string {
		m := markup.FindStringSubmatch(match)
		switch {
		case m[1] != "":
			if m[1] == m[2] {
				return m[2]
			}
			return m[1] + " (" + m[2] + ")"
		case m[3] != "":
			return m[3]
		case m[4] != "":
			return m[4]
		default:
			return m[5]
		}
	})
}
