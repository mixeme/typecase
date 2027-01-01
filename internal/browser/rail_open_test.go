package browser_test

import (
	"testing"

	"github.com/chromedp/chromedp"

	"github.com/mixeme/typecase/internal/browser"
	w "github.com/mixeme/typecase/widget"
)

// railShell is a list's page with sources in the rail and a sheet its foot
// opens in place: New calendar, as Carrel's calendar.
func railShell() w.Shell {
	return w.Shell{Top: &w.Top{Brand: w.Brand{Title: "Calendar"}}, Body: w.ShellBody{
		Rail: []w.RailPart{w.Nav{Items: []w.NavItem{{Icon: "con", Label: "Contacts", Href: "#con"}, {Icon: "cal", Label: "Calendar", Href: "#cal"}, {Icon: "task", Label: "Tasks", Href: "#task"}}, On: 2},
			w.RailSec{Items: []w.RailSecPart{w.Rubric{Text: "nextcloud"}, w.TickRow{Mark: w.Mark{Colour: "#4A6B52"}, Label: "Личный", Meta: "5"}}},
			w.RailFoot{Items: []w.RailFootPart{w.Button{Icon: "plus", Label: "New calendar", Opens: "new-cal"}}}},
		Main: w.Main{Items: []w.MainPart{w.Head{Title: &w.HeadTitle{Text: "Combined calendar"}}}}},
		Dialogs: []w.Scrim{{ID: "new-cal", Closed: true, Content: w.Sheet{Title: "New calendar", Body: []w.SheetPart{
			w.Field{Label: "Name", Parts: []w.FieldPart{w.Input{Name: "name", Label: "Name"}}, Width: w.FieldW100}}}}}}
}

// TestSheetOverOpenRail (Carrel's task 307): a sheet opened from the foot of
// the rail opened as a panel closes the rail, and a sheet shown while the
// rail is open lies above it — the rail covered the sheet's left part.
func TestSheetOverOpenRail(t *testing.T) {
	needChrome(t)
	h := browser.NewHarness(t)
	url := h.RegisterPage("rail-sheet", browser.PageHTML(railShell().Render(), ""))
	const state = `(() => [document.querySelector(".tc-shell__body").hasAttribute("data-tc-rail-open"), !document.getElementById("new-cal").hidden].join(" "))()`
	// what is seen at the sheet's left edge: the sheet, or what covers it
	const top = `(() => { const r = document.querySelector("#new-cal .tc-sheet").getBoundingClientRect();
		const e = document.elementFromPoint(r.left + 6, r.top + r.height / 2); return e && e.closest(".tc-sheet") ? "sheet" : (e ? e.tagName + "." + e.className : "none"); })()`
	var open, after, seen string
	if err := h.Run(url, 820, 700,
		chromedp.Click(`.tc-shell__rail .tc-nav__item[aria-current="page"]`, chromedp.ByQuery), chromedp.Evaluate(state, &open),
		chromedp.Click(`.tc-railfoot .tc-btn`, chromedp.ByQuery), untilJS(`!document.querySelector(".tc-shell__body").hasAttribute("data-tc-rail-open")`), chromedp.Evaluate(state, &after), chromedp.Evaluate(top, &seen)); err != nil {
		t.Fatal(err)
	}
	if open != "true false" || after != "false true" || seen != "sheet" {
		t.Errorf("the rail opened: %s; New calendar pressed: %s, at the sheet's edge %q; want the rail closed and the sheet seen", open, after, seen)
	}
	// the sheet above the rail by the CSS alone, whatever opened it
	var over string
	if err := h.Run(url, 820, 700,
		chromedp.Evaluate(`document.querySelector(".tc-shell__body").setAttribute("data-tc-rail-open", ""); const c = document.getElementById("new-cal"); c.hidden = false; c.style.display = ""`, nil),
		chromedp.Evaluate(top, &over)); err != nil {
		t.Fatal(err)
	}
	if over != "sheet" {
		t.Errorf("a sheet shown with the rail open: at its edge %q; want the sheet above the rail", over)
	}
}

// TestRailIconsKeepAxis (Carrel's task 308): the rail opened as a panel keeps
// the sections' icons where the rail of icons has them — opening it moved
// them 5 px to the left and back. Both ends of the rail's widths are held.
func TestRailIconsKeepAxis(t *testing.T) {
	needChrome(t)
	h := browser.NewHarness(t)
	url := h.RegisterPage("rail-axis", browser.PageHTML(railShell().Render(), ""))
	const axes = `(() => [...document.querySelectorAll(".tc-shell__rail > .tc-nav .tc-nav__item svg")].map(s => {
		const r = s.getBoundingClientRect(), rail = document.querySelector(".tc-shell__rail").getBoundingClientRect();
		return (r.left + r.width / 2 - rail.left).toFixed(1); }).join(" "))()`
	sections := []w.NavItem{{Icon: "user", Label: "Account", Href: "#a"}, {Icon: "server", Label: "Connections", Href: "#c"}, {Icon: "theme", Label: "Appearance", Href: "#e"}}
	settings := w.Shell{Top: &w.Top{Brand: w.Brand{Title: "Settings"}}, Body: w.ShellBody{
		Rail: []w.RailPart{w.Nav{Items: []w.NavItem{{Icon: "back", Label: "Back to app", Href: "#app"}}, Sections: true},
			w.RailSec{Items: []w.RailSecPart{w.Rubric{Text: "Settings"}, w.Nav{Items: sections, On: 2}}}},
		Main: w.Main{Items: []w.MainPart{w.Head{Title: &w.HeadTitle{Text: "Connections"}}}}}}
	surl := h.RegisterPage("rail-axis-settings", browser.PageHTML(settings.Render(), ""))
	const all = `(() => [...document.querySelectorAll(".tc-shell__rail .tc-nav .tc-nav__item svg")].filter(s => s.getClientRects().length).map(s => {
		const r = s.getBoundingClientRect(), rail = document.querySelector(".tc-shell__rail").getBoundingClientRect();
		return (r.left + r.width / 2 - rail.left).toFixed(1); }).join(" "))()`
	for _, width := range []int{680, 1000} {
		var folded, open string
		if err := h.Run(surl, width, 700, chromedp.Evaluate(all, &folded),
			chromedp.Click(`.tc-shell__rail .tc-nav__item[aria-current="page"]`, chromedp.ByQuery), chromedp.Evaluate(all, &open)); err != nil {
			t.Fatal(err)
		}
		if folded == "" || folded != open {
			t.Errorf("settings at %d px, the icons' axes: folded %q, open %q; want the same", width, folded, open)
		}
	}
	for _, width := range []int{680, 820, 1000} {
		var folded, open string
		if err := h.Run(url, width, 700, chromedp.Evaluate(axes, &folded),
			chromedp.Click(`.tc-shell__rail .tc-nav__item[aria-current="page"]`, chromedp.ByQuery), chromedp.Evaluate(axes, &open)); err != nil {
			t.Fatal(err)
		}
		if folded == "" || folded != open {
			t.Errorf("at %d px the icons' axes: folded %q, open %q; want the same", width, folded, open)
		}
	}
}
