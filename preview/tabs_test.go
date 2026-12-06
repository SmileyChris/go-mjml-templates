package preview

import (
	"slices"
	"testing"
)

func TestChooseTabs(t *testing.T) {
	all := [3]bool{true, true, true} // has inbox, html, text
	textOnly := [3]bool{true, false, true}
	cases := []struct {
		name               string
		has                [3]bool
		tab                string
		tabs               []string
		shown              []string
		opened, rowOpens   string
	}{
		{"tabs_are_inbox_html_text_with_the_first_open_by_default", all, "", nil, []string{"inbox", "html", "text"}, "inbox", "html"},
		{"no_inbox_opens_html", [3]bool{false, true, true}, "", nil, []string{"html", "text"}, "html", "html"},
		{"tab_chooses_the_open_one_without_reordering", all, "text", nil, []string{"inbox", "html", "text"}, "text", "html"},
		{"tab_falls_back_to_content_before_the_mock", textOnly, "html", nil, []string{"inbox", "text"}, "text", "text"},
		{"no_tab_asked_opens_the_first", textOnly, "", nil, []string{"inbox", "text"}, "inbox", "text"},
		{"text_only_without_the_inbox_is_one_tab", [3]bool{false, false, true}, "", nil, []string{"text"}, "text", "text"},
		{"html_only_has_no_text_tab", [3]bool{true, true, false}, "", nil, []string{"inbox", "html"}, "inbox", "html"},
		{"tabs_limits_which_are_offered_in_the_fixed_order", all, "text", []string{"text", "html"}, []string{"html", "text"}, "text", "html"},
		{"empty_tabs_shows_just_the_open_view", all, "text", []string{}, []string{"text"}, "text", "text"},
		{"tabs_that_leave_nothing_fall_back_to_the_text", textOnly, "", []string{"html"}, []string{"text"}, "text", "text"},
		{"empty_tabs_with_html_asked_on_text_only_gives_text", textOnly, "html", []string{}, []string{"text"}, "text", "text"},
		{"html_asked_for_on_a_text_only_message_gives_its_text", textOnly, "", []string{"inbox", "html"}, []string{"inbox", "text"}, "inbox", "text"},
		{"the_message_row_is_not_a_link_to_a_tab_that_is_not_there", all, "", []string{"inbox"}, []string{"inbox"}, "inbox", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			shown, opened, rowOpens := chooseTabs(c.has[0], c.has[1], c.has[2], c.tab, c.tabs)
			if !slices.Equal(shown, c.shown) || opened != c.opened || rowOpens != c.rowOpens {
				t.Errorf("got %v %q %q, want %v %q %q", shown, opened, rowOpens, c.shown, c.opened, c.rowOpens)
			}
		})
	}
}
