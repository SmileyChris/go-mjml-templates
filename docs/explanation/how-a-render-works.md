# How a render works

`Render` runs these steps, in this order:

1. **html/template runs the page.** Layouts, partials, `{{if}}`, `{{range}}`, your funcs and
   `{{mjmlBase}}` all run, and every value is escaped for where it sits. What comes out is MJML.
2. **The MJML is made safe to compile.** See below.
3. **gomjml compiles it** to email HTML, in-process.
4. **Relative URLs are made absolute** in the HTML.
5. **The subject is read** from the HTML's `<title>`, which is where `<mj-title>` ends up, unless
   one was given.
6. **The plain text is rendered** from the `.txt` sibling with the same data, or made from the HTML
   by your text fallback.

## What the order means

**Template actions can wrap MJML.** The template has finished before MJML starts, so `{{if}}` can
add or drop whole components and `{{range}}` can repeat a row. MJML never sees the actions.

**Escaping happens before compilation.** html/template treats MJML's tags as HTML elements it
doesn't know, so text is escaped as HTML, `href` and `src` are checked as URLs (`javascript:`
becomes `#ZgotmplZ`), and other attributes are escaped as attribute values. One thing it can't
know: inside `<mj-style>` a value is escaped as HTML, not CSS. Don't put user input there.

**The URL rewrite sees markup, not templates.** It runs on the compiled HTML, so every link is
covered wherever it came from, but a URL written out as words isn't an attribute and can't be
found. That is what `{{mjmlBase}}` is for.

## Step 2: keeping escaped text escaped

gomjml parses MJML as XML, and it does two things that step 2 works around:

- **It knows no HTML entities.** `&nbsp;`, `&zwnj;` and `&mdash;` are errors to an XML parser. They
  are rewritten as numeric references (`&#160;`), which it accepts.
- **It decodes some escaped text back into markup.** In `mj-text` it decodes `&lt;` and `&gt;`;
  in `mj-button` and `mj-table` it decodes every reference; and it writes the result out raw. A
  name html/template escaped to `&lt;script&gt;` would reach the reader as a real `<script>`.
  So before compiling, every reference to `<`, `>` or `&` (named or numeric) becomes a
  private-use placeholder character, which gomjml passes through untouched, and after compiling
  each placeholder becomes `&lt;`, `&gt;` or `&amp;` again. A placeholder character already in
  your data (U+E000 to U+E004) becomes `�` first, so it can't be turned into markup.

The same goes for `"` and `'` (`&#34;`, `&#39;`): gomjml decodes them in most attribute values and
writes them out raw, which would let a value end its attribute early. They get placeholders too and
come back as `&#34;` and `&#39;`. Characters XML can't carry at all (most control characters, such
as a vertical tab pasted from a spreadsheet) become `�`, rather than failing the render.
