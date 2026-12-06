# The plain-text part

Every email gets a plain-text part. Some mail clients show only that, spam filters read it, and
it is what a screen reader or a watch falls back to.

By default it comes from a `.txt` sibling you write: `email/welcome.txt` next to
`email/welcome.mjml`. A hand-written text reads best: links where you want them, and the words
you'd use in a plain message. A page with no `.txt` is an error at `ParseFS`, rather than a quietly
worse email.

## Making it from the HTML

To make the text from the HTML instead, give the set a fallback. It is used only for pages with
no `.txt`, so you can write one for the emails that matter and let the rest be made:

```go
emails := mjmltemplate.Must(mjmltemplate.New(
	mjmltemplate.WithTextFallback(plaintext.FromHTML),
).ParseFS(files, "email/*"))
```

`plaintext.FromHTML` reads the compiled HTML the way a person reads the email:

| In the email | In the text |
|---|---|
| MJML's layout tables (`role="presentation"`) | Gone: each cell's words are a paragraph |
| A real table (`<mj-table>`) | Rows of `\| cell \|`, columns lined up, a rule under a row of `<th>` |
| A button (a link that is a whole layout cell) | `Label: url` on a line of its own |
| An inline link | `label (url)` |
| A link whose label is its address, with or without `https://` | Just the address |
| A link to `#…` or with no `href` | Just its label |
| `<mj-preview>` and anything else `display:none` | Left out |
| Images | Left out |
| Bold and italic | Plain words, no `*` or `_` |
| The two shallowest heading levels used | Underlined with `=`, then `-`; deeper ones plain |
| Lists | `- item` or `1. item`, nested ones indented |
| `<br>` | A line break; paragraphs are separated by a blank line |

There are no trailing spaces and no Markdown escapes, and the text ends in one newline. For the
demo's invoice it gives nearly what the hand-written `.txt` says.

It follows the Python package's `to_text`, except where that one keeps html2text's Markdown habits:
here a table with no header row gets no rule under its first row, a list item is `- item` rather
than `  * item`, a horizontal rule is `----` rather than `* * *`, and a link labelled
`booking.example.com` is just its address rather than `booking.example.com (https://…)`.

Any other converter fits the same hook: `WithTextFallback` takes a
`func(html string) (string, error)`.
