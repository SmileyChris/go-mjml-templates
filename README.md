# go-mjml-templates

**Email that's just another Go template.** [MJML](https://mjml.io/) is a markup that compiles to
responsive email HTML. Write it in `.mjml` files with Go's `html/template` (layouts, partials,
your own funcs, contextual escaping) and get back what a mailer needs: a subject, the HTML, a
plain-text part and absolute links. No Node, no server: MJML is compiled in-process by
[gomjml](https://github.com/preslavrachev/gomjml), a native Go port.

The Go sibling of [django-mjml-templates](https://github.com/SmileyChris/django-mjml-templates),
with the same render and the same preview page.

## Install

```sh
go get github.com/SmileyChris/go-mjml-templates
```

## Write an email

A page is a `.mjml` file. Files whose name starts with `_` are shared by every page: a layout, a
greeting, a sign-off. `<mj-title>` is the subject.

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
{{/* email/welcome.mjml */}}
{{define "subject"}}Welcome to Paperplane, {{.FirstName}}{{end}}
{{define "content"}}
  <mj-text>Hi {{.FirstName}}, your account is ready.</mj-text>
  <mj-button href="/start">Get started</mj-button>
{{end}}
{{template "_base.mjml" .}}
```

Each page has a plain-text sibling, `email/welcome.txt`, a `text/template` with the same data:

```text
Hi {{.FirstName}}, your account is ready.

Get started: {{mjmlBase}}/start
```

No `.txt`? `mjmltemplate.WithTextFallback(plaintext.FromHTML)` makes the text from the HTML
instead: layout tables unwrapped, buttons as `Get started: https://…`, links as `label (url)`.

## Render it

```go
//go:embed email/*
var emailFiles embed.FS

var emails = mjmltemplate.Must(mjmltemplate.New(
	mjmltemplate.WithBaseURL("https://paperplane.example"),
).ParseFS(emailFiles, "email/*"))

parts, err := emails.Render("email/welcome.mjml", map[string]string{"FirstName": "Ann"})
// parts.Subject: "Welcome to Paperplane, Ann"
// parts.HTML:    compiled email HTML, with href="https://paperplane.example/start"
// parts.Text:    the .txt sibling, rendered
```

Embed `email/*`, not `email`: a `//go:embed` of a directory leaves out files starting with `_`.

## Send it

The package has no mail code. Hand the parts to your mailer, PocketBase's for example:

```go
err = app.NewMailClient().Send(&mailer.Message{
	From:    mail.Address{Address: "hello@paperplane.example", Name: "Paperplane"},
	To:      []mail.Address{{Address: user.Email()}},
	Subject: parts.Subject,
	HTML:    parts.HTML,
	Text:    parts.Text,
})
```

## Preview it

`preview.Page` shows a message the way it would go: an Inbox tab with your message as a row, the
HTML in a sandboxed frame, and the plain text.

```go
page, err := preview.Page(preview.Message{
	From: "Paperplane <hello@paperplane.example>", To: []string{"ann@example.com"},
	Subject: parts.Subject, HTML: parts.HTML, Text: parts.Text,
}, "Welcome email", preview.Options{})
```

Build the preview from the same function the sender uses, so what you look at is what goes out.

## Try it

```sh
go run github.com/SmileyChris/go-mjml-templates/cmd/demo@latest
```

Then open http://localhost:8080. It's an invoice email (its templates are in
[cmd/demo/email](cmd/demo/email)) in the preview page, re-rendered as you type: change the business
name or the note (a blank line starts a paragraph, and `*bold*`, `` `code` ``, `[words](https://…)`
and bare addresses work). Put `<script>` or a `"` in one and it stays text. The attached invoice PDF
opens from its chip, and the email's HTML and text are linked under the preview. `-addr` picks
another address.

## Documentation

- How-to: [a shared layout](docs/how-to/write-a-layout.md), [a typed note](docs/how-to/format-a-note.md), [absolute links](docs/how-to/absolute-urls.md), [previewing](docs/how-to/preview-an-email.md), [customising the preview](docs/how-to/customise-preview.md), [testing](docs/how-to/test-an-email.md)
- Reference: [API](docs/reference/api.md), [preview](docs/reference/preview.md)
- Explanation: [how a render works](docs/explanation/how-a-render-works.md), [the plain-text part](docs/explanation/plain-text.md)

Full API docs: `go doc -all github.com/SmileyChris/go-mjml-templates`.
