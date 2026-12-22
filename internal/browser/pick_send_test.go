package browser_test

import (
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"

	"gitea.mixdep.ru/mix/typecase/internal/browser"
	w "gitea.mixdep.ru/mix/typecase/widget"
)

// TestPickSends (Carrel's task 317): a pick that carries its sign
// (Pick.Sends, data-tc-submit) sends its form as the choice changes — the
// signature under the letter's text follows the chosen mailbox at once.
// Without a script the change waits for the form's button, as before.
func TestPickSends(t *testing.T) {
	needChrome(t)
	h := browser.NewHarness(t)
	page := func(id string, script bool) string {
		url := h.RegisterPage(id, "")
		pick := w.Pick{Name: "from", Label: "From", Sends: true, Options: []w.PickOption{
			{Value: "home", Label: "Михаил Енученко · mix@home.example", On: true},
			{Value: "office", Label: "Михаил Енученко · mix@office.example"},
		}}
		body := `<div class="tc-root"><div class="tc-main"><form action="` + url + `" method="get">` +
			`<div class="tc-field"><label>From</label>` + pick.Render() + `</div>` +
			`<button class="tc-btn" type="submit">Send</button></form></div></div>`
		html := browser.PageHTML(body, "")
		if !script {
			html = strings.Replace(html, `<script src="/tc.js"></script>`, "", 1)
		}
		h.RegisterPage(id, html)
		return url
	}
	var search string
	if err := h.Run(page("pick-send", true), 900, 400,
		chromedp.SetValue(`select[name="from"]`, "office"),
		chromedp.Sleep(300*time.Millisecond),
		chromedp.Evaluate(`location.search`, &search),
	); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(search, "from=office") {
		t.Errorf("pick-send: the change sent %q, want from=office", search)
	}
	search = ""
	if err := h.Run(page("pick-send-bare", false), 900, 400,
		chromedp.SetValue(`select[name="from"]`, "office"),
		chromedp.Sleep(300*time.Millisecond),
		chromedp.Evaluate(`location.search`, &search),
	); err != nil {
		t.Fatal(err)
	}
	if search != "" {
		t.Errorf("pick-send-bare: the change sent %q without a script", search)
	}
	if err := h.Run(page("pick-send-bare", false), 900, 400,
		chromedp.SetValue(`select[name="from"]`, "office"),
		chromedp.Click(`.tc-btn`, chromedp.ByQuery),
		chromedp.Sleep(300*time.Millisecond),
		chromedp.Evaluate(`location.search`, &search),
	); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(search, "from=office") {
		t.Errorf("pick-send-bare: the button sent %q, want from=office", search)
	}
}
