# Changelog

## 0.2.0 (2026-12-08)

- `note.Plain` (`notePlain` in `note.Funcs()`): escapes raw user text and turns line breaks into
  `<br>` without interpreting `*bold*`, `` `code` `` or URLs as markup.
- `preview`: pure-CSS **Mobile** width toggle (375px) on the HTML tab.

## 0.1.0 (2026-12-07)

First release: a Go port of django-mjml-templates 1.3.1.

- `.mjml` pages in Go templates, with `_`-prefixed shared layouts and partials, compiled by gomjml.
- `Render` gives the subject (from `<mj-title>` or given), the HTML with absolute links, and the
  plain text from a `.txt` sibling.
- Escaped values stay escaped through the compiler, in content and attributes.
- The `note` package: a typed message as email paragraphs and plain text, with `*bold*`,
  `` `code` ``, `[words](url)` and bare addresses.
- The `preview` package: the same Inbox, HTML and Text preview as the Python package.
- The `plaintext` package: the plain text made from the HTML, for pages with no `.txt`
  (`WithTextFallback(plaintext.FromHTML)`). Layout tables unwrapped, real tables lined up,
  buttons as `Label: url`, links as `label (url)`, the preview line left out.
