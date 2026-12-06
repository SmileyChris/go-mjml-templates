# Test an email

Rendering needs nothing but Go, so an email test is an ordinary test.

## Test what a render gives

```go
func TestWelcome(t *testing.T) {
	parts, err := emails.Render("email/welcome.mjml", map[string]string{"FirstName": "Ann"})
	if err != nil {
		t.Fatal(err)
	}
	if parts.Subject != "Welcome to Paperplane, Ann" {
		t.Errorf("subject %q", parts.Subject)
	}
	if !strings.Contains(parts.Text, "Get started: https://paperplane.example/start") {
		t.Error(parts.Text)
	}
}
```

## Test that every email renders

`Names()` lists every page in the set, so one test can render them all with sample data and catch
a page that no longer matches its data, or one nobody wired up:

```go
func TestEveryEmailRenders(t *testing.T) {
	for _, name := range emails.Names() {
		data, ok := sampleData[name]
		if !ok {
			t.Errorf("%s has no sample data", name)
			continue
		}
		if _, err := emails.Render(name, data); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
```

The same sample data can drive your [preview](preview-an-email.md) pages.

## Things to know

- **Set a base URL in tests** too, so links are absolute and you can assert on them.
- **A missing subject fails.** A page with no `<mj-title>` and no `Subject(...)` returns
  `ErrNoSubject`, so a forgotten subject is a test failure.
- **Missing layouts and `.txt` siblings fail at `ParseFS`.** `Must(...ParseFS(...))` in a package
  variable turns them into a failure of every test in the package.
- **Look at it, too.** A passing assertion says the words are there, not that the email looks right.
