package preview_test

import (
	"fmt"
	"net/http"

	"github.com/SmileyChris/go-mjml-templates/preview"
)

func ExamplePage() {
	http.HandleFunc("/emails/welcome", func(w http.ResponseWriter, r *http.Request) {
		// Build the message from the same Parts and addresses the sender would use.
		msg := preview.Message{
			From:    "Paperplane <hello@paperplane.example>",
			To:      []string{"sam@example.com"},
			Subject: "Welcome to Paperplane",
			HTML:    "<html><head></head><body><p>Your account is ready.</p></body></html>",
			Text:    "Your account is ready.\n",
		}
		page, err := preview.Page(msg, "Welcome email", preview.Options{})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, page)
	})
}
