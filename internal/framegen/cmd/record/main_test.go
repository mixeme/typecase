package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gitea.mixdep.ru/mix/typecase/internal/fragment"
	"gitea.mixdep.ru/mix/typecase/internal/refs"
)

// TestRemoveTakesOnlyTheRecord: -remove takes a record out with its lines,
// and refuses one that shares a line with something else — the call of
// add(…) or another record — instead of cutting it with them (the review of
// 21.11).
func TestRemoveTakesOnlyTheRecord(t *testing.T) {
	dir := t.TempDir()
	write := func(name, src string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	alone := write("alone.go", "package refs\n\nvar _ = add(\n\tform(\"a\", x, \"f-1\", \"tc-btn\"),\n\tform(\"b\", y, \"f-1\", \"tc-btn\"),\n)\n")
	shared := write("shared.go", "package refs\n\nvar _ = add(form(\"a\", x, \"f-1\", \"tc-btn\"),\n\tform(\"b\", y, \"f-1\", \"tc-btn\"))\n")
	ed := editor{}
	if ok, err := ed.remove(refs.Entry{Pos: refs.Pos{File: alone, Line: 4}}, nil); !ok || err != nil {
		t.Fatalf("a record on lines of its own: %v %v", ok, err)
	}
	if err := ed.write(); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(alone)
	if got := string(b); strings.Contains(got, `"a"`) || !strings.Contains(got, `"b"`) || !strings.Contains(got, "add(") {
		t.Errorf("after removing the first record:\n%s", got)
	}
	ed = editor{}
	if _, err := ed.remove(refs.Entry{Pos: refs.Pos{File: shared, Line: 3}}, nil); err == nil {
		t.Error("a record on the line of add(…): removed; want a refusal")
	}
}

// TestRefreshKeepsIDsUnique: a draft gives up an id another record holds —
// the s-notes-3 pitfall, where a refresh put `ID: "note-main"` back and the
// catalog page had it twice (unique-ids) until it was cut out by hand. The
// first record in entry order keeps the id; a form's or a template's is
// exempt, the same form showing alone and in its dialog.
func TestRefreshKeepsIDsUnique(t *testing.T) {
	claims := map[string]bool{"note-main": true}
	out, dropped := dropClaimedID(`w.Main{ID: "note-main", Body: []w.MainPart{w.Text("x")}}`, claims)
	if strings.Contains(out, "ID:") || len(dropped) != 1 || dropped[0] != "note-main" {
		t.Errorf("a claimed id in a plain element: got %s dropped %v", out, dropped)
	}
	out, dropped = dropClaimedID(`w.Form{ID: "note-main", Action: "/x"}`, claims)
	if !strings.Contains(out, `ID: "note-main"`) || len(dropped) != 0 {
		t.Errorf("a form's id is exempt: got %s dropped %v", out, dropped)
	}
	claims = map[string]bool{}
	out, _ = dropClaimedID(`w.Main{ID: "note-main"}`, claims)
	if !strings.Contains(out, `ID: "note-main"`) || !claims["note-main"] {
		t.Errorf("the first record keeps its id: got %s", out)
	}
	out, dropped = dropClaimedID(`w.Diag{Text: "t", ID: "note-main"}`, claims)
	if strings.Contains(out, "ID:") || len(dropped) != 1 {
		t.Errorf("a later record gives it up: got %s dropped %v", out, dropped)
	}
	out, dropped = dropClaimedID(`w.Card{ID: "card", Body: []w.CardPart{w.Form{ID: "note-main", Action: "/y"}}}`, map[string]bool{"card": true})
	if strings.Contains(out, `ID: "card"`) || !strings.Contains(out, `ID: "note-main"`) {
		t.Errorf("the record's own id goes, a nested form's stays: got %s dropped %v", out, dropped)
	}
	// The run's own records do not claim their ids from themselves: the
	// record being redrafted keeps the first right to its id.
	table := []refs.Entry{
		{Pos: refs.Pos{File: "a.go", Line: 1}, Fixture: stub(`<div id="note-main" class="tc-main">`)},
		{Pos: refs.Pos{File: "b.go", Line: 1}, Fixture: stub(`<form id="f" class="tc-form">`)},
	}
	claims = claimIDsOf(table, map[refs.Pos]bool{{File: "a.go", Line: 1}: true})
	if claims["note-main"] {
		t.Error("the redrafted record's own id is claimed from it")
	}
	claims = claimIDsOf(table, nil)
	if !claims["note-main"] || claims["f"] {
		t.Errorf("claims of both records: %v, want note-main and not the form's", claims)
	}
}

// stub is a record's fixture of its own in the tests.
type stub string

func (s stub) Render() string { return string(s) }

// TestRedsGoWithDeletedFrames: a record of a deleted frame — or of a block
// the frame lost — is red and goes on to be removed or named. Before, one
// leftover of a deleted frame gave the whole -refresh or -remove up.
func TestRedsGoWithDeletedFrames(t *testing.T) {
	m, err := fragment.Parse(`<html><body><div class="frame" data-frame="s-a-1"><div class="tc-btn">x</div></div></body></html>`)
	if err != nil {
		t.Fatal(err)
	}
	entries := []refs.Entry{
		{Ref: fragment.Ref{Frame: "s-gone-1", Class: "tc-btn"}, Fixture: stub(`<div class="tc-btn">x</div>`)},
		{Ref: fragment.Ref{Frame: "s-a-1", Class: "tc-danger"}, Fixture: stub(`<div class="tc-danger">x</div>`)},
		{Ref: fragment.Ref{Frame: "s-a-1", Class: "tc-btn"}, Fixture: stub(`<div class="tc-btn">x</div>`)},
	}
	rs, err := redsOf(entries, m, func(refs.Entry) bool { return true })
	if err != nil {
		t.Fatalf("the run gave up: %v", err)
	}
	if len(rs) != 2 {
		t.Fatalf("%d red records, want the deleted frame's and the lost block's", len(rs))
	}
	if rs[0].e.Ref.Frame != "s-gone-1" || rs[0].at.N != 0 {
		t.Errorf("the deleted frame's record: %+v", rs[0])
	}
	if rs[1].e.Ref.Class != "tc-danger" || rs[1].at.N != 0 {
		t.Errorf("the lost block's record: %+v", rs[1])
	}
}
