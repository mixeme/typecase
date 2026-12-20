package widget

import (
	"strings"
	"testing"
)

// A form holds no form (the review of 20.12.2026): the nested one stands
// down — Form demotes it, and a dialog, a sheet or a card with a form of its
// own among its parts prints plain.

func nestedForms(t *testing.T, name, got string) {
	t.Helper()
	if strings.Count(got, "<form") > 1 {
		t.Errorf("%s: %d forms in one tree:\n%s", name, strings.Count(got, "<form"), got)
	}
}

func TestFormHoldsNoForm(t *testing.T) {
	nestedForms(t, "Form with an acting field",
		Form{Action: "/save", Items: []FormPart{
			Field{Label: "Name", Action: "/dup", Sends: []Hidden{{Name: "x", Value: "1"}}},
		}}.Render())
	nestedForms(t, "Form with an acting card in a column",
		Form{Action: "/save", Items: []FormPart{
			FormColumn{Items: []FormColumnPart{Card{Action: "/pick", Items: []CardPart{Mono{Text: "x"}}}}},
		}}.Render())
	nestedForms(t, "Form with an acting menu under a field",
		Form{Action: "/save", Items: []FormPart{
			Field{Label: "Where", Parts: []FieldPart{Drop{Trigger: Button{Label: "x"}, Menu: Menu{Action: "/pick"}}}},
		}}.Render())
	nestedForms(t, "Form with an acting group",
		Form{Action: "/save", Items: []FormPart{
			FieldSet{Items: []FieldSetPart{Field{Label: "x", Action: "/y"}}},
		}}.Render())
}

func TestDialogHoldsNoForm(t *testing.T) {
	nestedForms(t, "dialog with an acting card",
		Dialog{Action: "/save", Items: []DialogPart{Card{Action: "/pick"}}}.Render())
	got := Dialog{Action: "/save", Items: []DialogPart{Card{Action: "/pick"}}}.Render()
	if !strings.Contains(got, `<form class="tc-card"`) {
		t.Errorf("the part with its own form keeps it:\n%s", got)
	}
}

func TestSheetHoldsNoForm(t *testing.T) {
	nestedForms(t, "sheet with an acting field",
		Sheet{Title: "Edit", Action: "/save", Body: []SheetPart{Field{Label: "x", Action: "/y"}}}.Render())
}

func TestCardHoldsNoForm(t *testing.T) {
	nestedForms(t, "card with an acting field",
		Card{Action: "/save", Items: []CardPart{SpacedField{Field: Field{Label: "x", Action: "/y"}}}}.Render())
}
