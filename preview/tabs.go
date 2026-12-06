package preview

import "slices"

// chooseTabs works out which tabs the preview offers (always in the order inbox, html, text),
// which one is open, and which one a click on the message's inbox row opens ("" for none).
// tabs nil offers every tab the message has; non-nil and empty offers none, just the open view.
func chooseTabs(hasInbox, hasHTML, hasText bool, tab string, tabs []string) (shown []string, opened, rowOpens string) {
	has := map[string]bool{"inbox": hasInbox, "html": hasHTML, "text": hasText}
	var available, content []string
	for _, t := range []string{"inbox", "html", "text"} {
		if has[t] {
			available = append(available, t)
		}
	}
	// What a request for a tab the message lacks falls back to: the message itself, not the inbox mock.
	for _, t := range []string{"html", "text"} {
		if has[t] {
			content = append(content, t)
		}
	}
	switch {
	case tabs == nil:
		shown = available
	case len(tabs) > 0:
		wanted := map[string]bool{}
		for _, t := range tabs {
			wanted[t] = true
		}
		if wanted["html"] && !hasHTML {
			wanted["text"] = true // the message's own content, whichever form it has
		}
		for _, t := range available {
			if wanted[t] {
				shown = append(shown, t)
			}
		}
		if len(shown) == 0 {
			shown = first(content, available)
		}
	default: // just the open view
		switch {
		case slices.Contains(available, tab):
			shown = []string{tab}
		case tab != "":
			shown = first(content, nil)
		default:
			shown = first(available, nil)
		}
	}
	switch {
	case slices.Contains(shown, tab):
		opened = tab
	default:
		if len(shown) > 0 {
			opened = shown[0]
		}
		if tab != "" {
			for _, t := range content {
				if slices.Contains(shown, t) {
					opened = t
					break
				}
			}
		}
	}
	for _, t := range []string{"html", "text"} {
		if slices.Contains(shown, t) {
			rowOpens = t
			break
		}
	}
	return shown, opened, rowOpens
}

// first is the first item of the first non-empty list, as a list.
func first(lists ...[]string) []string {
	for _, l := range lists {
		if len(l) > 0 {
			return l[:1]
		}
	}
	return nil
}
