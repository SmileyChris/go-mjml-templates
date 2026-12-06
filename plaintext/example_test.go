package plaintext_test

import (
	"fmt"

	mjmltemplate "github.com/SmileyChris/go-mjml-templates"
	"github.com/SmileyChris/go-mjml-templates/plaintext"
)

func ExampleFromHTML() {
	emails := mjmltemplate.Must(mjmltemplate.New(
		mjmltemplate.WithBaseURL("https://paperplane.example"),
		mjmltemplate.WithTextFallback(plaintext.FromHTML),
	).Parse("welcome.mjml", `<mjml>
  <mj-head><mj-title>Welcome</mj-title><mj-preview>Your account is ready</mj-preview></mj-head>
  <mj-body><mj-section><mj-column>
    <mj-text>Hi <strong>{{.}}</strong>, your account is ready. The <a href="/help">help pages</a> are a good start.</mj-text>
    <mj-table>
      <tr><th>Plan</th><th>Seats</th></tr>
      <tr><td>Team</td><td>5</td></tr>
    </mj-table>
    <mj-button href="/start">Get started</mj-button>
  </mj-column></mj-section></mj-body>
</mjml>`, ""))

	parts, err := emails.Render("welcome.mjml", "Ann")
	if err != nil {
		panic(err)
	}
	fmt.Print(parts.Text)
	// Output:
	// Hi Ann, your account is ready. The help pages (https://paperplane.example/help) are a good start.
	//
	// | Plan | Seats |
	// |------|-------|
	// | Team | 5     |
	//
	// Get started: https://paperplane.example/start
}
