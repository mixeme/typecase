package browser

import (
	"fmt"
	"strings"

	typecase "gitea.mixdep.ru/mix/typecase"
)

// FitJS is the part of tc.js that fits by measure (between its tc-fit:start
// and tc-fit:end marks): it folds every bar, turns every table its box
// cannot hold into cards and an open menu to the side where it has room —
// what a page with the script shows, on a frame painted without it. The
// frames draw their drops open and the rest of tc.js would close them; this
// takes the fit alone. The loops are the page's own fitAll (the review of
// 20.12.2026: the two lists of what gets fitted had drifted), and it returns
// the number of bars and tables.
func FitJS() (string, error) {
	js, err := typecase.JS()
	if err != nil {
		return "", err
	}
	src := string(js)
	_, rest, ok := strings.Cut(src, "// tc-fit:start")
	if !ok {
		return "", fmt.Errorf("tc.js: no tc-fit:start mark")
	}
	body, _, ok := strings.Cut(rest, "// tc-fit:end")
	if !ok {
		return "", fmt.Errorf("tc.js: no tc-fit:end mark")
	}
	return `(() => {` + body + `
	return fitAll();
})()`, nil
}
