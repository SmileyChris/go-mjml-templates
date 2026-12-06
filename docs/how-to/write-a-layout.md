# Write a shared layout

Put the chrome (head, logo, footer) in a layout and fill blocks from each email. Go has no
`{% extends %}`; the Go way is a layout with `{{block}}`s, and pages that `{{define}}` them and then
call the layout.

```html
{{/* email/_base.mjml */}}
<mjml>
  <mj-head><mj-title>{{block "subject" .}}{{end}}</mj-title></mj-head>
  <mj-body>
    <mj-section><mj-column>{{block "content" .}}{{end}}</mj-column></mj-section>
  </mj-body>
</mjml>
```

```html
{{/* email/receipt.mjml */}}
{{define "subject"}}Receipt {{.Number}}{{end}}
{{define "content"}}<mj-text>Thanks for your payment.</mj-text>{{end}}
{{template "_base.mjml" .}}
```

`<mj-title>` is the subject, so the `subject` block above sets it.

## Shared files

A file whose base name starts with `_` is shared: every page can call it by that base name, with no
folder (`{{template "_greeting.mjml" .}}`, even for `email/_greeting.mjml`). Every other `.mjml`
is a page, named by its path as matched: `emails.Render("email/receipt.mjml", data)`.

Because the base name is the name, two shared files with the same name in different folders clash.

Shared files parse in name order, then the page. A later `{{define}}` replaces an earlier one, so a
page's own blocks always win, and a `_branded.mjml` that defines a block and calls `_base.mjml`
fills that layout's block. Name a layout that builds on another so it sorts after it.

Embed with a glob, `//go:embed email/*`. A `//go:embed email` of the directory leaves out every
file starting with `_`, and the page then fails to parse, naming the missing layout.

## Write the plain text

Every page needs a `.txt` sibling with the same name (`email/receipt.txt`), unless you gave the set
a [text fallback](../explanation/plain-text.md). It is a `text/template`, rendered with the same data,
so nothing in it is escaped: `A&B` stays `A&B`. Shared `_*.txt` files work as they do for `.mjml`.

A page with no sibling is an error from `ParseFS`, at start-up, not when the email is sent.

## Override the subject

Pass `mjmltemplate.Subject("...")` to `Render`; it wins over `<mj-title>`.
