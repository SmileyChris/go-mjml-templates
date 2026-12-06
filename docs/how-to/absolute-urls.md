# Make links absolute

A relative link is no use in an email: nothing resolves it once the message leaves. Give the set
a base URL and every relative `href`, `src`, `background` and CSS `url()` in the HTML is rewritten
against it:

```go
emails := mjmltemplate.Must(mjmltemplate.New(mjmltemplate.WithBaseURL("https://paperplane.example")).ParseFS(files, "email/*"))
```

`<mj-button href="/start">` comes out as `href="https://paperplane.example/start"`.

For one render, `mjmltemplate.BaseURL(...)` wins over the set's.

Take the base from your own configuration (PocketBase's `app.Settings().Meta.AppURL`, say), never
from a request's `Host` header: anyone can send any Host, and a sign-in link built from it would
point at their server. (Django guards `build_absolute_uri` with `ALLOWED_HOSTS`; Go has no such
guard, so this package doesn't offer a request-based base.)

With no base, links are left as written.

## Links in text

The rewrite only finds URLs in attributes. A URL written out as words, in the HTML or in the `.txt`
sibling, uses `{{mjmlBase}}`: the base this render is using, with no trailing slash, or `""`.

```text
Get started: {{mjmlBase}}/start
```
