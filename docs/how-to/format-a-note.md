# Format a note

A message someone types into a plain box (a personal note on an invoice, a reply to a ticket) needs
its line breaks kept and its links made links, without letting it write any markup of its own. The
`note` package does that, for both parts of the email:

```go
emails := mjmltemplate.Must(mjmltemplate.New(mjmltemplate.WithFuncs(note.Funcs())).ParseFS(files, "email/*"))
```

```html
{{/* email/invoice.mjml */}}
{{with .Note}}<mj-text>{{noteHTML . "#1d6fa5"}}</mj-text>{{end}}
```

```text
{{/* email/invoice.txt */}}
{{with .Note}}{{noteText .}}{{end}}
```

The second argument to `noteHTML` is the links' colour, set inline since mail clients drop a `<style>`.
Pass your own, often from the data: `{{noteHTML . $.Brand.LinkColour}}`.

## What a note can do

| Typed | In the HTML | In the text |
|---|---|---|
| A blank line | A new paragraph | The blank line |
| A line break | `<br>` | The line break |
| `*Thanks*` | **Thanks** | Thanks |
| `` `INV-0042` `` | `INV-0042` in a code style | INV-0042 |
| `[the guide](https://x.nz/guide)` | the guide, linked | the guide (https://x.nz/guide) |
| `https://x.nz/pay.` | x.nz/pay, linked; the full stop stays outside | as typed |

A word link takes `https://`, `http://` or `mailto:` only: `[click](javascript:…)` stays as text.
Everything else is escaped, so `<b>` shows as `<b>`.

## Line breaks with no markup

If you want raw user text (a support reply, an issue report) to keep its line breaks without turning
`*bold*`, `` `code` `` or URLs into markup, use `notePlain` in the `.mjml`:

```html
<mj-text>{{notePlain .Message}}</mj-text>
```

The MJML compiler collapses whitespace, so CSS `white-space: pre-wrap` alone runs lines together;
`notePlain` escapes HTML and turns each line break into `<br>`.

`note.HTML`, `note.Plain` and `note.Text` are the same functions, for use outside a template.
