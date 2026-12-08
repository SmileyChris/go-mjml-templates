# Preview reference

```go
import "github.com/SmileyChris/go-mjml-templates/preview"

func Fragment(m Message, o Options) (template.HTML, error)
func Page(m Message, heading string, o Options) (template.HTML, error)
func Templates() *template.Template
```

Both return `ErrEmpty` for a message with neither HTML nor text.

## Message

| Field | Meaning |
|---|---|
| `From` | `"Name <address>"` or a bare address |
| `To`, `Bcc` | Addresses, shown as written |
| `Subject`, `HTML`, `Text` | What would be sent |
| `Attachments` | `[]Attachment{Name, Type, Size}`: shown, not carried |

## Options

| Field | Zero value | Meaning |
|---|---|---|
| `AttachmentURLs` | no links | `name → URL` to link an attachment's chip (`/`, `http://`, `https://` only) |
| `Inbox` | placeholders | The Inbox's other rows. `nil`: a few blurred placeholders. Non-nil and empty: no Inbox tab |
| `Tab` | the first | The open tab: `"inbox"`, `"html"` or `"text"` |
| `Tabs` | all | Which tabs to offer, in fixed order. Non-nil and empty: no tab row, just the open view |
| `Links` | off | Make links live, opening in a new tab |
| `CSS` | none | Extra CSS after the fragment's own. Trusted: never from user input |
| `Template` | the packaged one | Your copy of `Templates()` with blocks redefined |
| `Data` | none | Extra values for your blocks; the preview's own keys win |
| `Now` | `time.Now()` | The time on your message's row; placeholders are dated back from it |

## Tabs

`Tab` chooses the open one. If the message has no such tab, the preview opens its own content
(HTML, then Text) before the Inbox mock. `Tabs` limits which are offered and never reorders them;
an `"html"` a text-only message lacks becomes its `"text"`. With one tab left, the tab row is
hidden. Clicking your message's row in the Inbox opens the HTML (or the Text, without HTML), if that
tab is on the page. On the HTML tab (when the tab bar is shown), a **Mobile** toggle narrows the
frame to 375px with CSS alone.

## Custom properties

Set on any ancestor, or through `Options.CSS`.

| Property | Default (light) | What it sets |
|---|---|---|
| `--mjml-font` | `system-ui, sans-serif` | The font |
| `--mjml-bg` | `#f3f4f6` | Page background (`Page` only) |
| `--mjml-text` | `#1f2933` | Body text, the open tab, and links in the text part |
| `--mjml-muted` | `#6b7280` | Labels and inactive tabs |
| `--mjml-card` | `#fff` | The card |
| `--mjml-border` | `#d9dce1` | Borders |
| `--mjml-accent` | `#2563eb` | The open tab's underline and focus ring |
| `--mjml-radius` | `.5rem` | The card's corners |

## Blocks

Redefine them on `Templates()`. Inside the fragment's blocks the data is a map; read it as
`{{.subject}}`. Its keys: `message` (the `Message`), `subject`, `from_email`, `from_name`,
`from_addr`, `to`, `bcc`, `attachments` (each `.Name .Type .Size .URL`), `snippet`, `inbox` (each
`.Sender .Subject .Snippet .When`), `tabs`, `opened`, `open_tab`, `uid`, `now`, and yours from `Data`.

| Block | Holds |
|---|---|
| `style` | Extra `<style>`, after the built-in rules and before `CSS` |
| `envelope` | Subject, From, To, Bcc and attachment chips |
| `tab_label` | One tab's label; here `.` is the tab's name (`"inbox"`, `"html"`, `"text"`) |
| `tab_aside` | At the end of the tab bar; class `mp-aside` pushes it right |
| `panel_html` | The HTML part's frame |
| `panel_text` | The text part |
| `inbox_row` | Your message's row in the Inbox |
| `inbox_others` | The other rows |
| `head` | (page) After the page's built-in styles |
| `content` | (page) The page's body; `.fragment` is the preview, `.heading` the heading |

## Safety

- The email's HTML is escaped into the frame's `srcdoc`. The frame's `sandbox` has scripts off and
  never `allow-same-origin`.
- The text is escaped; with `Links` it is escaped first, then linked.
- `CSS` is trusted and written as given.
- The preview doesn't check who is looking: put your handler behind your own permission check. With
  `Links` on, a click is a real request.
