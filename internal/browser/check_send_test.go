package browser_test

import (
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"

	"gitea.mixdep.ru/mix/typecase/internal/browser"
	w "gitea.mixdep.ru/mix/typecase/widget"
)

// TestCheckSends (Carrel's task 300): a check with Send is the button of a
// form it does not stand in — «The server puts a copy of sent letters into
// Sent itself» in a mailbox's card. Pressed, it sends that form with the
// state it turns to, with the library's script and without it.
func TestCheckSends(t *testing.T) {
	needChrome(t)
	h := browser.NewHarness(t)
	page := func(id string, script bool) string {
		url := h.RegisterPage(id, "")
		check := w.Check{Parts: []w.CheckPart{w.Text("The server puts a copy of sent letters into Sent itself")}, Send: w.Send{Form: "sentcopy", Name: "sentCopy", Value: "on"}}
		body := `<div class="tc-root"><div class="tc-main"><form id="sentcopy" action="` + url + `" method="get"></form><div class="tc-card"><div class="tc-card__foot">` + check.Render() + `</div></div></div></div>`
		html := browser.PageHTML(body, "")
		if !script {
			html = strings.Replace(html, `<script src="/tc.js"></script>`, "", 1)
		}
		h.RegisterPage(id, html)
		return url
	}
	for _, c := range []struct {
		id     string
		script bool
	}{{"check-send-bare", false}, {"check-send", true}} {
		var search string
		if err := h.Run(page(c.id, c.script), 900, 400,
			chromedp.Click(`.tc-card__foot .tc-check`, chromedp.ByQuery),
			chromedp.Sleep(300*time.Millisecond),
			chromedp.Evaluate(`location.search`, &search),
		); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(search, "sentCopy=on") {
			t.Errorf("%s: pressing the check sent %q, want sentCopy=on", c.id, search)
		}
	}
}
