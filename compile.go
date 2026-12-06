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

// Placeholders for the three characters whose references gomjml can't be trusted with. It keeps
// mj-text's content as written, but decodes every reference in mj-button's and mj-table's and
// writes the result out raw: an escaped "<script>" from html/template would come out a real tag.
// Private-use characters pass through it untouched, so the references become these before the
// compile and come back after it as &lt;, &gt; and &amp;.
const (
	shieldLT  = ''
	shieldGT  = ''
	shieldAmp = ''
)

var (
	refLT  = regexp.MustCompile(`(?i)&(?:lt|#0*60|#x0*3c);`)
	refGT  = regexp.MustCompile(`(?i)&(?:gt|#0*62|#x0*3e);`)
	refAmp = regexp.MustCompile(`(?i)&(?:amp|#0*38|#x0*26);`)
	// A placeholder already in the input would come back as markup, so it is replaced first.
	shieldChars = strings.NewReplacer(string(shieldLT), "�", string(shieldGT), "�", string(shieldAmp), "�")
	unshielder  = strings.NewReplacer(string(shieldLT), "&lt;", string(shieldGT), "&gt;", string(shieldAmp), "&amp;")
)

// shield readies template output for the compiler: placeholders for <, > and & references, and
// every other named entity made numeric.
func shield(s string) string {
	s = shieldChars.Replace(s)
	s = refLT.ReplaceAllLiteralString(s, string(shieldLT))
	s = refGT.ReplaceAllLiteralString(s, string(shieldGT))
	s = refAmp.ReplaceAllLiteralString(s, string(shieldAmp))
	return numericEntities(s)
}

// unshield puts the references back in the compiled HTML.
func unshield(s string) string { return unshielder.Replace(s) }
