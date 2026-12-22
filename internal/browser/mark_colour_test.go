package browser_test

import (
	"strings"
	"testing"

	"github.com/chromedp/chromedp"

	"gitea.mixdep.ru/mix/typecase/internal/browser"
)

// TestMarkColourWithoutScript (Carrel's task 302): a mark's colour and a
// bar's share come from the attribute itself where the browser reads it by
// type, so a page draws its marks coloured from the first frame, not grey
// until the script reaches them after a load or a zone's swap.
func TestMarkColourWithoutScript(t *testing.T) {
	needChrome(t)
	h := browser.NewHarness(t)
	body := `<div class="tc-root"><span class="tc-mark" id="mark" data-tc-colour="#123456"></span>` +
		`<div style="width:200px"><span id="bar" data-tc-width="25%" style="display:block;height:4px"></span></div></div>`
	html := strings.Replace(browser.PageHTML(body, ""), `<script src="/tc.js"></script>`, "", 1)
	const probe = `(() => { if (!CSS.supports("color", "attr(data-x type(<color>), red)")) return "unsupported";
		const m = getComputedStyle(document.getElementById("mark")), b = document.getElementById("bar");
		return m.backgroundColor + " " + Math.round(b.getBoundingClientRect().width / b.parentElement.getBoundingClientRect().width * 100) + "%"; })()`
	var got string
	if err := h.Run(h.RegisterPage("mark-colour", html), 900, 300, chromedp.Evaluate(probe, &got)); err != nil {
		t.Fatal(err)
	}
	if got == "unsupported" {
		t.Skip("this Chrome does not read attributes by type; the script colours the marks")
	}
	if want := "rgb(18, 52, 86) 25%"; got != want {
		t.Errorf("without the script: %q, want %q", got, want)
	}
}
