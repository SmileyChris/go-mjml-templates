# Preview an email

`preview.Page` and `preview.Fragment` show a message before it goes: an **Inbox** tab with your
message as a row among other mail, the **HTML** in a sandboxed frame, and the plain **Text**.
Nothing is sent.

There is no route or handler in the package. Write one, behind your own permission check, that
builds the message the same way the sender does:

```go
func previewWelcome(w http.ResponseWriter, r *http.Request) {
	parts, err := emails.Render("email/welcome.mjml", sampleWelcome())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	page, err := preview.Page(preview.Message{
		From: "Paperplane <hello@paperplane.example>", To: []string{"ann@example.com"},
		Subject: parts.Subject, HTML: parts.HTML, Text: parts.Text,
	}, "Welcome email", preview.Options{})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, page)
}
```

The best previews call the same function the sender calls (a `buildWelcome(user) (preview.Message, error)`
that both use), so nothing can drift between what you look at and what goes out.

`Fragment` is the same preview as markup to put in a page of your own; `Page` wraps it in a whole
document, with an `<h1>` when you give a heading.

## Attachments

List them on the message; the preview shows each as a chip with its name, type and size. To link
one, map its name to a URL in `Options.AttachmentURLs` (only `/`, `http://` and `https://` URLs link).

## Make the links live

Off by default: a click in the preview does nothing, and hovering shows where the link points, so
looking at a preview can't spend a one-time token. `Options{Links: true}` makes them open in a new
tab, in both the HTML and the text.

## Choose the tabs

```go
preview.Options{Tab: "text"}                    // open on the text
preview.Options{Tabs: []string{"html", "text"}} // no Inbox
preview.Options{Tabs: []string{}}               // no tab row: just the open view
preview.Options{Inbox: []preview.InboxRow{}}    // no Inbox tab
```

See the [preview reference](../reference/preview.md) for every option.
