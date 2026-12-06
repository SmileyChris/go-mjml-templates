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

// xmlEntities are the only names an XML parser knows without a DTD.
var xmlEntities = map[string]bool{"amp": true, "lt": true, "gt": true, "quot": true, "apos": true}

// numericEntities rewrites HTML named entities (&nbsp;, &zwnj;, &mdash;) as numeric ones, which
// gomjml's XML parser accepts. The five XML entities and anything that isn't an HTML entity stay.
func numericEntities(s string) string {
	return namedEntity.ReplaceAllStringFunc(s, func(match string) string {
		if xmlEntities[match[1:len(match)-1]] {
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
