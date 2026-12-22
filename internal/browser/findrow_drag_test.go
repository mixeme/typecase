package browser_test

import (
	"testing"

	"gitea.mixdep.ru/mix/typecase/internal/browser"
	w "gitea.mixdep.ru/mix/typecase/widget"

	"github.com/chromedp/chromedp"
)

// TestFindRowDragOrder is the bite on the rows' order (L-4; the review of
// 20.12.2026): the handle of an arrange sheet is drawn and the rows reorder
// — by the handle and by Alt+↑ / Alt+↓, the Columns menu's idiom.
func TestFindRowDragOrder(t *testing.T) {
	h := browser.NewHarness(t)
	row := func(val, name string) string {
		return w.FindRow{
			Drag:  true,
			Send:  w.Send{Hidden: true, Name: "m", Value: val},
			Title: []w.Inline{w.Text(name)},
		}.Render()
	}
	body := `<form id="arrange" action="/arrange" method="post"><div class="tc-list">` +
		row("one", "One") + row("two", "Two") + row("three", "Three") + `</div></form>`
	url := h.RegisterPage("findrow-drag", browser.PageHTML(body, ""))

	order := `(() => [...document.querySelectorAll("input[name=m]")].map(function (i) { return i.value; }).join(","))()`
	var got string

	// Alt+↓ walks the focused row down the list
	keys := `(() => {
		var rows = document.querySelectorAll(".tc-row--find");
		rows[0].dispatchEvent(new KeyboardEvent("keydown", { key: "ArrowDown", altKey: true, bubbles: true }));
		return true;
	})()`
	if err := h.Run(url, 900, 600, chromedp.Evaluate(keys, nil), chromedp.Evaluate(order, &got)); err != nil {
		t.Fatal(err)
	}
	if got != "two,one,three" {
		t.Errorf("Alt+↓ left the order %q, want two,one,three", got)
	}

	// the pointer pulls the first row over the lower half of the last one
	drag := `(() => {
		var rows = document.querySelectorAll(".tc-row--find");
		var handle = rows[0].querySelector(".tc-row__drag"), over = rows[rows.length - 1];
		var hr = handle.getBoundingClientRect(), r = over.getBoundingClientRect();
		function pe(type, x, y, target) {
			target.dispatchEvent(new PointerEvent(type, { bubbles: true, cancelable: true, clientX: x, clientY: y, pointerId: 1, isPrimary: true, buttons: 1 }));
		}
		pe("pointerdown", hr.left + hr.width / 2, hr.top + hr.height / 2, handle);
		var x = r.left + r.width / 2, y = r.top + r.height * 0.75;
		pe("pointermove", x, y, document.elementFromPoint(x, y) || over);
		pe("pointerup", x, y, over);
		return true;
	})()`
	// (a fresh page: the order starts as the form draws it)
	if err := h.Run(url, 900, 600, chromedp.Evaluate(drag, nil), chromedp.Evaluate(order, &got)); err != nil {
		t.Fatal(err)
	}
	if got != "two,three,one" {
		t.Errorf("the handle left the order %q, want two,three,one", got)
	}
}
