# Make links absolute

A relative link is no use in an email: nothing resolves it once the message leaves. Give the set
a base URL and every relative `href`, `src`, `background` and CSS `url()` in the HTML is rewritten
against it:

```go
emails := mjmltemplate.Must(mjmltemplate.New(mjmltemplate.WithBaseURL("https://paperplane.example")).ParseFS(files, "email/*"))
```

`<mj-button href="/start">` comes out as `href="https://paperplane.example/start"`.

For one render, `mjmltemplate.BaseURL(...)` wins over the set's. To use the host a request came in
on, `mjmltemplate.BaseURL(mjmltemplate.BaseURLFromRequest(r))`. That reads `r.TLS` for the scheme
and does not trust `X-Forwarded-Proto`; behind a proxy, set the base yourself.

With no base, links are left as written.

## Links in text

The rewrite only finds URLs in attributes. A URL written out as words, in the HTML or in the `.txt`
sibling, uses `{{mjmlBase}}`: the base this render is using, with no trailing slash, or `""`.

```text
Get started: {{mjmlBase}}/start
```
