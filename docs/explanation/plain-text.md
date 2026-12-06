# The plain-text part

Every email gets a plain-text part. Some mail clients show only that, spam filters read it, and
it is what a screen reader or a watch falls back to.

Here it comes from a `.txt` sibling you write: `email/welcome.txt` next to `email/welcome.mjml`. A
hand-written text reads better than one made from the HTML: no layout tables, links where you want
them, and the words you'd use in a plain message.

The Python package can also make the text from the HTML (with html2text, after unwrapping MJML's
layout tables). This one doesn't yet, so that a missing `.txt` is an error at `ParseFS` rather than
a quietly worse email.

To make the text from the HTML anyway, give the set a fallback. It is used only for pages with no
`.txt`:

```go
emails := mjmltemplate.Must(mjmltemplate.New(
	mjmltemplate.WithTextFallback(func(html string) (string, error) {
		return html2text.FromString(html) // any HTML-to-text library
	}),
).ParseFS(files, "email/*"))
```

A built-in fallback, a port of the Python package's, would slot in here.
