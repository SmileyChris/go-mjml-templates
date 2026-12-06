package mjmltemplate

import (
	"html"
	"regexp"
	"strconv"
	"strings"

	"github.com/preslavrachev/gomjml/mjml"
)

// A Compiler turns MJML into email HTML. Gomjml is the default; WithCompiler swaps it.
type Compiler interface {
	Compile(mjml string) (string, error)
}

// Gomjml is the default Compiler: github.com/preslavrachev/gomjml, a native Go port of MJML.
func Gomjml() Compiler { return gomjmlCompiler{} }

type gomjmlCompiler struct{}

func (gomjmlCompiler) Compile(src string) (string, error) { return mjml.Render(src) }

var namedEntity = regexp.MustCompile(`&([A-Za-z][A-Za-z0-9]*);`)

// numericEntities rewrites every HTML named entity but &amp; as a numeric one. gomjml parses XML,
// which knows no &nbsp; or &zwnj;; and it turns &lt; and &gt; in a tag's content back into < and >,
// so html/template's escaped "<script>" would come out as a real tag. A numeric reference it leaves
// as written. &amp; is safe (it stays &amp;) and anything that isn't an HTML entity is left alone.
func numericEntities(s string) string {
	return namedEntity.ReplaceAllStringFunc(s, func(match string) string {
		if match == "&amp;" {
			return match
		}
		decoded := html.UnescapeString(match)
		// A name it doesn't know comes back unchanged, or, when it starts with a legacy entity
		// (&not in &notanentity;), part-decoded with the rest, ";" included, left on the end.
		if decoded == match || (strings.HasSuffix(decoded, ";") && decoded != ";") {
			return match
		}
		var b strings.Builder
		for _, r := range decoded {
			b.WriteString("&#" + strconv.Itoa(int(r)) + ";")
		}
		return b.String()
	})
}

// Placeholders for the characters whose references gomjml can't be trusted with. It decodes
// references in tag content (all of them in mj-button and mj-table, &lt; and &gt; in mj-text) and in
// most attribute values, and writes the result out raw: html/template's escaped "<script>" would
// come out a real tag, and an escaped quote would end an attribute early. Private-use characters
// pass through it untouched, so the references become these before the compile and come back
// after it, escaped.
const (
	shieldLT    = '\ue000'
	shieldGT    = '\ue001'
	shieldAmp   = '\ue002'
	shieldQuot  = '\ue003'
	shieldApos  = '\ue004'
	replacement = "\ufffd"
)

var shieldRefs = []struct {
	ref         *regexp.Regexp
	placeholder rune
}{
	{regexp.MustCompile(`(?i)&(?:lt|#0*60|#x0*3c);`), shieldLT},
	{regexp.MustCompile(`(?i)&(?:gt|#0*62|#x0*3e);`), shieldGT},
	{regexp.MustCompile(`(?i)&(?:amp|#0*38|#x0*26);`), shieldAmp},
	{regexp.MustCompile(`(?i)&(?:quot|#0*34|#x0*22);`), shieldQuot},
	{regexp.MustCompile(`(?i)&(?:apos|#0*39|#x0*27);`), shieldApos},
}

var (
	// A placeholder already in the input would come back as markup, and a character XML forbids
	// (most C0 controls, U+FFFE, U+FFFF: a pasted vertical tab, say) fails the compile; both are
	// replaced first.
	unsafeChars = regexp.MustCompile("[\ue000-\ue004\x00-\x08\x0b\x0c\x0e-\x1f\ufffe\uffff]")
	unshielder  = strings.NewReplacer(
		string(shieldLT), "&lt;", string(shieldGT), "&gt;", string(shieldAmp), "&amp;",
		string(shieldQuot), "&#34;", string(shieldApos), "&#39;",
	)
)

// shield readies template output for the compiler: placeholders for <, >, &, " and ' references,
// characters XML can't carry replaced, and every other named entity made numeric.
func shield(s string) string {
	s = unsafeChars.ReplaceAllLiteralString(s, replacement)
	for _, r := range shieldRefs {
		s = r.ref.ReplaceAllLiteralString(s, string(r.placeholder))
	}
	return numericEntities(s)
}

// unshield puts the references back in the compiled HTML.
func unshield(s string) string { return unshielder.Replace(s) }
