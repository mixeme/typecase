package refs_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gitea.mixdep.ru/mix/typecase/internal/fragment"
	"gitea.mixdep.ru/mix/typecase/internal/refs"
)

func mockup(t *testing.T) *fragment.Mockup {
	t.Helper()
	wd, _ := os.Getwd()
	root, err := fragment.FindRoot(wd)
	if err != nil {
		t.Fatal(err)
	}
	m, err := fragment.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// TestWidgetFragments: every record prints the fragment of its frame.
func TestWidgetFragments(t *testing.T) {
	m := mockup(t)
	for _, e := range refs.Entries {
		name := fmt.Sprintf("%T/%s", e.Fixture, e.Ref)
		t.Run(name, func(t *testing.T) {
			if err := m.Compare(e.Ref, e.Fixture.Render()); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// TestRecordsOnePerPlace: a record is found by its form (Place), so two
// records that print one block of one frame are one record written twice;
// and each knows the line it is written on, for the record tool.
func TestRecordsOnePerPlace(t *testing.T) {
	m := mockup(t)
	seen := map[fragment.Ref]refs.Entry{}
	for _, e := range refs.Entries {
		if e.Pos.Line == 0 {
			t.Errorf("%s: the record does not know where it is written", e.Ref)
		}
		at, err := refs.Place(m, e)
		if err != nil {
			continue // TestWidgetFragments names it
		}
		if p, ok := seen[at]; ok {
			t.Errorf("%s: the record at %s:%d repeats the one at %s:%d", at, filepath.Base(e.Pos.File), e.Pos.Line, filepath.Base(p.Pos.File), p.Pos.Line)
			continue
		}
		seen[at] = e
	}
}

// TestRecordsStayWhenABlockComesFirst: a block of the same class put in
// before a frame's records does not move them — with the number of the
// occurrence each record of s-dup-9's buttons pointed at the button before
// its own (the owner, 20.11.2026: records by a stable key).
func TestRecordsStayWhenABlockComesFirst(t *testing.T) {
	wd, _ := os.Getwd()
	root, err := fragment.FindRoot(wd)
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join(root, fragment.Source))
	if err != nil {
		t.Fatal(err)
	}
	s := string(src)
	at := strings.Index(s, `data-frame="s-dup-9"`)
	first := at + strings.Index(s[at:], `<button class="tc-btn`)
	m, err := fragment.Parse(s[:first] + `<button class="tc-btn" type="button">Put in first</button>` + s[first:])
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range refs.Entries {
		if e.Ref.Frame != "s-dup-9" || e.Ref.Class != "tc-btn" {
			continue
		}
		n++
		if err := m.Compare(e.Ref, e.Fixture.Render()); err != nil {
			t.Errorf("a button put in first moved the record: %v", err)
		}
		before, err := refs.Place(mockup(t), e)
		if err != nil {
			t.Fatal(err)
		}
		if err := m.Compare(before, e.Fixture.Render()); err == nil {
			t.Errorf("%s: by its old number the record is still its button — the bite does not bite", before)
		}
	}
	if n == 0 {
		t.Fatal("no record of s-dup-9's buttons: the test lost its frame")
	}
}

// raw prints fixed markup: the bite needs a widget whose output it controls.
type raw string

func (r raw) Render() string { return string(r) }

// Bite: a widget printing the frame's fragment is green; the same markup with
// one class spoiled is red and the message names the path to the node.
func TestBite_widgetFragments(t *testing.T) {
	m := mockup(t)
	ref := fragment.Ref{Frame: "components-19", Class: "tc-menu", N: 1}
	good := raw(`<div class="tc-menu is-pop is-right tc-menu--w212">
  <button class="tc-menu__item" type="button" role="menuitem"><svg><use href="#i-pencil"/></svg>Rename</button>
  <button class="tc-menu__item" type="button" role="menuitem"><svg><use href="#i-export"/></svg>Export <span class="tc-mono tc-mono--t11">.vcf</span></button>
</div>`)
	if err := m.Compare(ref, good.Render()); err != nil {
		t.Fatalf("the frame's own fragment is red: %v", err)
	}
	spoiled := raw(strings.Replace(string(good), `<button class="tc-menu__item" type="button" role="menuitem"><svg><use href="#i-export"/>`, `<button class="tc-menu__item tc-menu__item--danger" type="button" role="menuitem"><svg><use href="#i-export"/>`, 1))
	err := m.Compare(ref, spoiled.Render())
	if err == nil {
		t.Fatal("a spoiled class passed")
	}
	if !strings.Contains(err.Error(), "button.tc-menu__item[2]") {
		t.Fatalf("the message does not name the path: %v", err)
	}
	// A nested block is compared by its own rules too (20.11.2026): its name
	// and the mixins are the menu's, its variant and words its own — and the
	// record holds them all as its frame does.
	otherBlock := raw(strings.Replace(string(good), `<span class="tc-mono tc-mono--t11">`, `<span class="tc-dim">`, 1))
	if err := m.Compare(ref, otherBlock.Render()); err == nil || !strings.Contains(err.Error(), "tc-mono") {
		t.Fatalf("another block in the place passed: %v", err)
	}
	ownVariant := raw(strings.Replace(string(good), `<span class="tc-mono tc-mono--t11">`, `<span class="tc-mono tc-mono--t12">`, 1))
	if err := m.Compare(ref, ownVariant.Render()); err == nil || !strings.Contains(err.Error(), "tc-mono--t12") {
		t.Fatalf("a nested block's own variant changed passed: %v", err)
	}
	nestedText := raw(strings.Replace(string(good), ">.vcf<", ">.ics<", 1))
	if err := m.Compare(ref, nestedText.Render()); err == nil || !strings.Contains(err.Error(), `".vcf"`) {
		t.Fatalf("a nested block's words changed passed: %v", err)
	}
	wrongText := raw(strings.Replace(string(good), "Rename", "Rename it", 1))
	if err := m.Compare(ref, wrongText.Render()); err == nil || !strings.Contains(err.Error(), `"Rename"`) {
		t.Fatalf("changed text not caught: %v", err)
	}
	wrongIcon := raw(strings.Replace(string(good), "#i-pencil", "#i-trash", 1))
	if err := m.Compare(ref, wrongIcon.Render()); err == nil {
		t.Fatal("changed icon not caught")
	}
	aria := raw(strings.Replace(string(good), `role="menuitem"`, `role="menuitem" aria-label="Rename the card" title="x" id="m1"`, 1))
	if err := m.Compare(ref, aria.Render()); err != nil {
		t.Fatalf("accessibility attributes must not be compared: %v", err)
	}
}

// Every listed widget really prints something with a tc- class.
func TestWidgetsList(t *testing.T) {
	if len(refs.Widgets) == 0 {
		t.Fatal("refs.Widgets is empty")
	}
	seen := map[string]bool{}
	for _, w := range refs.Widgets {
		name := fmt.Sprintf("%T", w)
		if seen[name] {
			t.Fatalf("%s listed twice", name)
		}
		seen[name] = true
		if got := w.Render(); !strings.Contains(got, "tc-") {
			t.Errorf("%s prints no tc- class", name)
		}
	}
}

// TestShapesCovered: every form of a block that has a widget has a record or
// a pending entry with its reason (step 4); step 7 empties the pending list.
func TestShapesCovered(t *testing.T) {
	m := mockup(t)
	if miss := refs.Uncovered(m.Built(), refs.Entries, refs.Waiting); len(miss) > 0 {
		t.Fatalf("%d forms without a record:\n  %s", len(miss), strings.Join(miss, "\n  "))
	}
	t.Logf("pending: %s", refs.WaitingSummary(refs.Waiting))
}
