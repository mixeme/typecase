package gate_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gitea.mixdep.ru/mix/typecase/internal/gate"
)

func readBroken(t *testing.T, name string) string {
	root, err := gate.FindModuleRoot()
	if err != nil {
		t.Fatalf("module root: %v", err)
	}
	path := filepath.Join(root, "internal", "gate", "testdata", "broken", name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(data)
}

func brokenModule(t *testing.T) gate.ModulePaths {
	tmp := t.TempDir()
	widgetDir := filepath.Join(tmp, "widget")
	cssDir := filepath.Join(tmp, "css")
	if err := os.MkdirAll(widgetDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(cssDir, 0755); err != nil {
		t.Fatal(err)
	}
	return gate.ModulePaths{Root: tmp, WidgetDir: widgetDir, CSSDir: cssDir, RepoRoot: tmp}
}

func TestBite_domainNaming(t *testing.T) {
	p := brokenModule(t)
	for _, name := range []string{"domain.go", "enumvalue.go"} {
		if err := os.WriteFile(filepath.Join(p.WidgetDir, name), []byte(readBroken(t, name)), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := gate.Run(gate.DomainNaming, p, nil); err == nil {
		t.Fatal("expected domain gate to fail")
	}
}

func TestBite_docFormat(t *testing.T) {
	p := brokenModule(t)
	widgetSrc := `package widget

// Foo — tc-foo
//
// Роль. Test widget.
// Вход. Foo{}.
type Foo struct{}
`
	if err := os.WriteFile(filepath.Join(p.WidgetDir, "foo.go"), []byte(widgetSrc), 0644); err != nil {
		t.Fatal(err)
	}
	if err := gate.Run(gate.DocFormat, p, nil); err == nil {
		t.Fatal("expected doc-format gate to fail")
	}
}

func TestBite_docInput(t *testing.T) {
	p := brokenModule(t)
	if err := os.WriteFile(filepath.Join(p.WidgetDir, "foo.go"), []byte(readBroken(t, "docinput.go")), 0644); err != nil {
		t.Fatal(err)
	}
	if err := gate.Run(gate.DocFormat, p, nil); err == nil {
		t.Fatal("expected doc-format gate to fail on вход mismatch")
	}
}

func TestBite_noInline(t *testing.T) {
	html := readBroken(t, "inline.html")
	if !strings.Contains(html, "onclick=") {
		t.Fatal("broken fixture must contain onclick")
	}
	cat := []gate.CatalogEntry{{Widget: "tc-btn", State: "bad", HTML: html}}
	if err := gate.CheckNoInline(cat); err == nil {
		t.Fatal("expected no-inline gate to fail")
	}
}

func TestBite_a11y(t *testing.T) {
	html := readBroken(t, "a11y.html")
	cat := []gate.CatalogEntry{{Widget: "tc-btn", State: "bad", HTML: html}}
	if err := gate.CheckA11y(cat); err == nil {
		t.Fatal("expected a11y gate to fail")
	}
}

func TestBite_catalog(t *testing.T) {
	root, err := gate.FindModuleRoot()
	if err != nil {
		t.Fatal(err)
	}
	_ = root
	dir := t.TempDir()
	src := "package widget\n\n// Button — tc-btn\n// Состояния. plain | primary.\ntype Button struct{}\n"
	if err := os.WriteFile(filepath.Join(dir, "button.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	cat := []gate.CatalogEntry{{Widget: "tc-btn", State: "plain", HTML: `<button class="tc-btn">x</button>`}}
	if err := gate.CheckCatalog(dir, cat); err == nil {
		t.Fatal("expected catalog gate to fail: state primary has no entry")
	}
	cat = append(cat, gate.CatalogEntry{Widget: "tc-btn", State: "primary", HTML: `<button class="tc-btn is-primary">x</button>`})
	if err := gate.CheckCatalog(dir, cat); err != nil {
		t.Fatalf("both states present: %v", err)
	}
}

func TestBite_ownership(t *testing.T) {
	root, err := gate.FindModuleRoot()
	if err != nil {
		t.Fatal(err)
	}
	p := gate.Paths(root)
	modAbs, err := filepath.Abs(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	repoAbs, err := filepath.Abs(p.RepoRoot)
	if err != nil {
		t.Fatal(err)
	}

	inside := gate.PathsWithOwnership(p.Root, filepath.Join(p.Root, "widget"))
	if err := gate.CheckOwnership(inside); err == nil {
		t.Fatal("expected ownership gate to reject search root inside module")
	}

	if repoAbs == modAbs {
		if err := gate.CheckOwnership(p); err != nil {
			t.Fatalf("standalone module must pass when no outside violations: %v", err)
		}
		return
	}

	outsideDir := filepath.Join(repoAbs, ".gate_bite_ownership")
	if err := os.MkdirAll(outsideDir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(outsideDir) })
	stolen := filepath.Join(outsideDir, "stolen.go")
	if err := os.WriteFile(stolen, []byte("package stolen\n\nconst markup = `<div class=\"tc-stolen\"></div>`\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := gate.Run(gate.Ownership, p, nil); err == nil {
		t.Fatal("expected standard Paths ownership gate to fail on tc-* outside module")
	}
}

func TestBite_gofmt(t *testing.T) {
	tmp := t.TempDir()
	src := "package widget\n\ntype Bad struct{\nX int\n}\n"
	if err := os.WriteFile(filepath.Join(tmp, "bad.go"), []byte(src), 0644); err != nil {
		t.Fatal(err)
	}
	if err := gate.CheckGofmt(tmp); err == nil {
		t.Fatal("expected gofmt gate to fail on unformatted file")
	}
}

func TestBite_vet(t *testing.T) {
	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module vetbite\n\ngo 1.27\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "bad.go"), []byte("package vetbite\n\nfunc f() { fmt.Println(undefined) }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := gate.CheckVet(tmp); err == nil {
		t.Fatal("expected vet gate to fail on undefined identifier")
	}
}

func TestBite_typedInput(t *testing.T) {
	tmp := t.TempDir()
	for _, name := range []string{"typed.go", "typedclass.go"} {
		src := readBroken(t, name)
		if err := os.WriteFile(filepath.Join(tmp, name), []byte(src), 0644); err != nil {
			t.Fatal(err)
		}
		if err := gate.CheckTypedInput(tmp); err == nil {
			t.Fatalf("expected typed-input gate to fail on %s", name)
		}
	}
}

func TestBite_enumerations(t *testing.T) {
	tmp := t.TempDir()
	src := readBroken(t, "enums.go")
	if err := os.WriteFile(filepath.Join(tmp, "bad.go"), []byte(src), 0644); err != nil {
		t.Fatal(err)
	}
	if err := gate.CheckEnumerations(tmp); err == nil {
		t.Fatal("expected enumerations gate to fail")
	}
}

func TestBite_nodeNames(t *testing.T) {
	if err := gate.CheckNodeNames(nil); err != nil {
		t.Fatalf("live records should pass: %v", err)
	}
	html := readBroken(t, "nodes.html")
	if err := gate.CheckNodeNamesHTML(html); err == nil {
		t.Fatal("expected node-names gate to fail")
	}
}

func TestBite_verifiable(t *testing.T) {
	root, err := gate.FindModuleRoot()
	if err != nil {
		t.Fatal(err)
	}
	p := gate.Paths(root)
	broken := filepath.Join(p.Root, "internal", "browser", "testdata", "broken", "ellipsis.html")
	orig, err := os.ReadFile(broken)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(broken); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.WriteFile(broken, orig, 0644)
	})
	if err := gate.Run(gate.Verifiable, p, nil); err == nil {
		t.Fatal("expected verifiable gate to fail without browser fixture")
	}
}

func TestBite_invariantCoverage(t *testing.T) {
	p := brokenModule(t)
	widgetSrc := `package widget

// Foo — tc-foo
//
// Роль. Test widget.
// Вход. Foo{}.
// Состояния. default.
// Инварианты. One; two.
// Поведение. none.
// Геометрия. none.
// Содержимое. none.
// Чего нет. none.
type Foo struct{}
`
	if err := os.WriteFile(filepath.Join(p.WidgetDir, "foo.go"), []byte(widgetSrc), 0644); err != nil {
		t.Fatal(err)
	}
	if err := gate.CheckInvariantCoverage(p.WidgetDir, nil); err == nil {
		t.Fatal("expected invariant coverage to fail without bindings")
	}
}

func TestBite_tableColumns(t *testing.T) {
	cat := []gate.CatalogEntry{{
		Widget: "tc-table", State: "bad",
		HTML: `<table class="tc-table"><thead><tr><th>A</th><th>B</th></tr></thead><tbody><tr><td>1</td><td colspan="2">2</td></tr></tbody></table>`,
	}}
	if err := gate.CheckTableColumns(cat); err == nil {
		t.Fatal("expected table-columns gate to fail")
	}
}

func TestBite_uniqueIDs(t *testing.T) {
	cat := []gate.CatalogEntry{
		{Widget: "tc-btn", State: "a", HTML: `<button id="dup" class="tc-btn">A</button>`},
		{Widget: "tc-btn", State: "b", HTML: `<button id="dup" class="tc-btn">B</button>`},
	}
	if err := gate.CheckUniqueIDs(cat); err == nil {
		t.Fatal("expected unique-ids check to fail on duplicates")
	}
}

func TestBite_clashingIDs(t *testing.T) {
	// A form's and a template's id may repeat (the same element each time);
	// every other id is counted for the gate and for the record tool.
	got := gate.ClashingIDs(`<form id="f" class="tc-form"><template id="t"></template><div id="d" class="tc-main"></div></form>`)
	if len(got) != 1 || got[0] != "d" {
		t.Errorf("ClashingIDs: got %v, want [d]", got)
	}
}

func TestBite_specL4(t *testing.T) {
	p := brokenModule(t)
	specDir := filepath.Join(p.Root, "docs", "spec")
	if err := os.MkdirAll(specDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(specDir, "typecase.md"), []byte(readBroken(t, "spec-l4.md")), 0644); err != nil {
		t.Fatal(err)
	}
	widgetSrc := `package widget

// Foo — tc-foo
//
// Роль. Test widget.
// Вход. Foo{}.
// Состояния. default.
// Инварианты. none.
// Поведение. none.
// Геометрия. none.
// Содержимое. none.
// Чего нет. none.
type Foo struct{}
`
	if err := os.WriteFile(filepath.Join(p.WidgetDir, "foo.go"), []byte(widgetSrc), 0644); err != nil {
		t.Fatal(err)
	}
	if err := gate.Run(gate.SpecL4, p, nil); err == nil {
		t.Fatal("expected spec-l4 gate to fail on extra declared widget")
	}
}

func TestBite_specL4_missingSpec(t *testing.T) {
	p := brokenModule(t)
	if err := gate.Run(gate.SpecL4, p, nil); err == nil {
		t.Fatal("expected spec-l4 gate to fail when spec unavailable")
	}
}

func TestBite_screensCSS(t *testing.T) {
	root, err := gate.FindModuleRoot()
	if err != nil {
		t.Fatal(err)
	}
	p := gate.Paths(root)
	if err := gate.CheckScreensCSS(p); err != nil {
		t.Fatalf("live screens.css should pass: %v", err)
	}
	tmp := t.TempDir()
	screensDir := filepath.Join(tmp, "internal", "screens")
	if err := os.MkdirAll(screensDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(screensDir, "screens.css"), []byte(readBroken(t, "screens-css.css")), 0644); err != nil {
		t.Fatal(err)
	}
	p.Root = tmp
	if err := gate.CheckScreensCSS(p); err == nil {
		t.Fatal("expected screens-css gate to fail on .tc- selector")
	}
	if err := os.WriteFile(filepath.Join(screensDir, "screens.css"), []byte(readBroken(t, "screens-css-data.css")), 0644); err != nil {
		t.Fatal(err)
	}
	if err := gate.CheckScreensCSS(p); err == nil {
		t.Fatal("expected screens-css gate to fail on data-tc- selector")
	}
}

func TestBite_mockupLint(t *testing.T) {
	root, err := gate.FindModuleRoot()
	if err != nil {
		t.Fatal(err)
	}
	if err := gate.CheckMockupLintFile(root); err != nil {
		t.Fatalf("live mockup-lint should pass: %v", err)
	}
	dup := `<div class="frame" data-frame="s-notes-1"></div>` +
		`<div class="frame" data-frame="s-notes-1"></div>`
	if err := gate.CheckMockupLint(dup, gate.MockupFrameIDs); err == nil {
		t.Fatal("expected duplicate data-frame to fail")
	}
	if err := gate.CheckMockupLint(`<div class="frame"></div>`, gate.MockupFrameIDs); err == nil {
		t.Fatal("expected missing data-frame to fail")
	}
	pageInProduct := `<style data-tc>.frame{border:0}</style><style>body{}</style>` +
		`<div class="frame" data-frame="s-notes-1"></div>`
	if err := gate.CheckMockupLint(pageInProduct); err == nil {
		t.Fatal("expected page selector in data-tc to fail")
	}
	leftover := `<style data-tc>.tc-btn{color:red}</style><style>body{}</style>` +
		`<div class="frame" data-frame="s-notes-1"><span class="m-btn">Go</span></div>`
	if err := gate.CheckMockupLint(leftover); err == nil {
		t.Fatal("expected leftover m-* class in a frame to fail")
	}
}

func readInvBroken(t *testing.T, name string) string {
	root, err := gate.FindModuleRoot()
	if err != nil {
		t.Fatalf("module root: %v", err)
	}
	path := filepath.Join(root, "internal", "gate", "testdata", "inv", name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(data)
}

func TestBite_invChecks(t *testing.T) {
	root, err := gate.FindModuleRoot()
	if err != nil {
		t.Fatal(err)
	}
	widgetDir := filepath.Join(root, "widget")
	for _, name := range gate.RunnableInvGateNames() {
		t.Run(name, func(t *testing.T) {
			html := readInvBroken(t, name+".html")
			widget := gate.InvGateWidget(name)
			if widget == "" {
				t.Fatalf("no widget for check %s", name)
			}
			cat := []gate.CatalogEntry{{Widget: widget, State: "broken", HTML: html}}
			if err := gate.CheckInvGate(name, widget, cat, widgetDir); err == nil {
				t.Fatalf("%s: expected check to fail on broken fixture", name)
			}
		})
	}
}

// TestBite_invDropDisabledTriggerReadsAttributes: the check reads the
// attributes of a summary, not its words — «disabled» in a title is not a
// disabled trigger (the review of 16.12.2026: the regex matched the word
// inside a quoted value and failed a valid drop).
func TestBite_invDropDisabledTriggerReadsAttributes(t *testing.T) {
	root, err := gate.FindModuleRoot()
	if err != nil {
		t.Fatal(err)
	}
	html := `<details class="tc-drop"><summary class="tc-btn" title="Download disabled rows"><svg class="tc-ico--alone" viewBox="0 0 24 24"><use href="#i-dots"/></svg></summary><div class="tc-menu is-pop is-right tc-menu--w212" role="menu"><a class="tc-menu__item" href="#" role="menuitem">Download</a></div></details>`
	cat := []gate.CatalogEntry{{Widget: "tc-drop", State: "title", HTML: html}}
	if err := gate.CheckInvGate("inv-drop-disabled-trigger", "tc-drop", cat, filepath.Join(root, "widget")); err != nil {
		t.Fatalf("the word disabled in a title is not a disabled trigger: %v", err)
	}
}
