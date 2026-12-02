package gate

import (
	"strings"
	"testing"
)

func drawerPage(css string) string {
	return "<html><head><style data-tc>" + css + "</style><style>.frame{}</style></head><body></body></html>"
}

// TestDrawerFallback: the drawer's style() block passes only with its copy
// right after it, rule for rule, under the window's width and the shell.
func TestDrawerFallback(t *testing.T) {
	block := "@container style(--tc-shell-mode: drawer){\n  /* a note */\n  .tc-row{min-height:52px;gap:10px}\n  .tc-btn,.tc-in:has(> .x, .y){height:38px}\n}\n"
	copyOK := "@media (max-width:640px){\n  :where(.tc-shell,.tc-overlay) .tc-row{min-height:52px; gap:10px}\n" +
		"  :where(.tc-shell,.tc-overlay) .tc-btn,:where(.tc-shell,.tc-overlay) .tc-in:has(> .x, .y){height:38px}\n}\n"
	if err := checkMockupDrawerFallback(drawerPage(".a{color:red}\n" + block + copyOK + ".b{color:red}")); err != nil {
		t.Fatalf("a true copy is refused: %v", err)
	}
	for name, css := range map[string]string{
		"no copy":         block,
		"copy apart":      block + ".b{color:red}\n" + copyOK,
		"a rule changed":  block + strings.Replace(copyOK, "52px", "50px", 1),
		"a rule missing":  block + strings.Replace(copyOK, "  :where(.tc-shell,.tc-overlay) .tc-row{min-height:52px; gap:10px}\n", "", 1),
		"no shell scope":  block + strings.ReplaceAll(copyOK, ":where(.tc-shell,.tc-overlay) ", ""),
		"no drawer block": ".a{color:red}",
	} {
		if err := checkMockupDrawerFallback(drawerPage(css)); err == nil {
			t.Errorf("%s: passed", name)
		}
	}
}

// TestRewriteDrawerFallback: the generator writes the copy between the
// markers — the drawer's block stays the only one to edit, and a second run
// moves nothing.
func TestRewriteDrawerFallback(t *testing.T) {
	block := "@container style(--tc-shell-mode: drawer){\n  .tc-row{min-height:52px;gap:10px}\n}\n"
	stale := "@media (max-width:640px){\n  :where(.tc-shell,.tc-overlay) .tc-row{min-height:50px}\n}"
	html := drawerPage(block + DrawerFallbackOpen + "\n" + stale + "\n" + DrawerFallbackClose + "\n")
	out, changed, err := RewriteDrawerFallback(html)
	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatal("a stale copy: the rewrite moved nothing")
	}
	if err := checkMockupDrawerFallback(out); err != nil {
		t.Fatalf("the generated copy is refused: %v", err)
	}
	if out2, changed, err := RewriteDrawerFallback(out); err != nil || changed || out2 != out {
		t.Errorf("a second run: %v %v", changed, err)
	}
	if _, _, err := RewriteDrawerFallback(drawerPage(block)); err == nil {
		t.Error("no markers: rewritten anyway")
	}
}
