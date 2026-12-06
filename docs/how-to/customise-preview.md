# Customise the preview

## Change the colours or font

The preview is styled with CSS custom properties, so a brand colour or font is one line of
`Options.CSS` (or a rule in your own stylesheet, for a `Fragment` in your page):

```go
preview.Options{CSS: ":root { --mjml-accent: #c026d3; --mjml-font: Georgia, serif; }"}
```

The properties are listed in the [preview reference](../reference/preview.md#custom-properties).
`Options.CSS` is a `template.CSS`: it is written into the page as it is, so it must come from your
code, never from a message or a user.

`Page` redefines the colours under `prefers-color-scheme: dark`, since it owns the background.
`Fragment` doesn't, so it never turns light-on-light inside a page that isn't dark. If you change a
colour on the page, give it a dark value too.

## Replace part of the markup

`preview.Templates()` returns a fresh copy of the two packaged templates, `fragment` and `page`.
Redefine any of their blocks on it and pass it as `Options.Template`. `Options.Data` adds values for
your blocks (the preview's own keys win over a clashing one):

```go
var previewTemplates = template.Must(preview.Templates().Parse(
	`{{define "tab_aside"}}<span class="mp-aside">{{.note}}</span>{{end}}`))

preview.Fragment(msg, preview.Options{Template: previewTemplates, Data: map[string]any{"note": "Nothing is sent"}})
```

The blocks and the values they can read are in the [preview reference](../reference/preview.md#blocks).

The blocks sit inside the panels, which keep their `mp-` classes, so tab switching still works
however much you replace. Replacing `panel_html` makes the frame's `sandbox` yours: the stock one
has scripts off, as a mail client does. Never add `allow-same-origin` next to `allow-scripts`.

Parse your copy once, at start-up, and reuse it: html/template sets are safe to execute from many
goroutines.
