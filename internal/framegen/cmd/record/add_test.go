package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestAddBeside: -add puts a drafted record on a line of its own before the
// first record of the same widget type, with that record's helper, and says
// no when the files hold no record of the widget or the argument is not
// frame:class:n:state.
func TestAddBeside(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cards.go")
	src := "package refs\n\nvar _ = add(\n\tcard(\"first\", w.Card{ID: \"card-1\", Title: \"t\"}, \"s-a-1\", \"tc-card\"),\n\tcard(\"other\", w.Diag{Text: \"d\"}, \"s-a-2\", \"tc-diag\"),\n)\n"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	draft := func(frame, class string, n int) (string, error) {
		if class == "tc-btn" {
			return `w.Btn{Label: "b"}`, nil
		}
		return `w.Card{Title: "n"}`, nil
	}
	if err := addRecordsTo([]string{path}, []string{"s-b-1:tc-card:1:plain"}, draft); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	got := string(b)
	want := `card("plain", w.Card{Title: "n"}, "s-b-1", "tc-card"),`
	if !strings.Contains(got, want) {
		t.Errorf("the new record is not beside the same widget:\n%s", got)
	}
	if strings.Index(got, want) > strings.Index(got, `card("first"`) {
		t.Errorf("the new record is not before the one it stands beside:\n%s", got)
	}
	if err := addRecordsTo([]string{path}, []string{"s-b-1:tc-btn:1:on"}, draft); err == nil {
		t.Error("no record of the widget to stand beside: added anyway")
	}
	if err := addRecordsTo([]string{path}, []string{"s-b-1"}, draft); err == nil {
		t.Error("an argument of the wrong shape: taken anyway")
	}
}
