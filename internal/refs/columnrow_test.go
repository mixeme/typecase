package refs_test

import (
	"strings"
	"testing"

	w "gitea.mixdep.ru/mix/typecase/widget"
)

// TestColumnRowLink: a row with a tick is not a link, its name is (Carrel's
// task 123); a row without one is the link itself.
func TestColumnRowLink(t *testing.T) {
	task := w.ColumnRow{Tick: &w.Tick{Label: "Done"}, Cells: []w.ColumnCell{{Column: w.ColumnName, Text: "Купить билеты"}}, Href: "/app/tasks/x"}.Render()
	if !strings.HasPrefix(task, `<div class="tc-row`) || !strings.Contains(task, `<a class="tc-row__title tc-col--name" href="/app/tasks/x">Купить билеты</a>`) {
		t.Errorf("a row with a tick: %s", task)
	}
	card := w.ColumnRow{Cells: []w.ColumnCell{{Column: w.ColumnName, Text: "Анна"}}, Href: "/app/contacts/x"}.Render()
	if !strings.HasPrefix(card, `<a class="tc-row`) || strings.Count(card, "<a") != 1 {
		t.Errorf("a row without one: %s", card)
	}
}

// TestColumnRowPage (Carrel's task 305): a row of chosen columns goes to its
// record's page as its neighbours do — the row itself when it is the link,
// its name when a tick keeps the row from being one — and its name carries
// the badge of a folded duplicate.
func TestColumnRowPage(t *testing.T) {
	card := w.ColumnRow{Cells: []w.ColumnCell{{Column: w.ColumnName, Text: "Анна"}}, Href: "#a", Page: "/app/contacts/a", TitleBadge: &w.Badge{Label: "linked ×3", Tone: w.BadgeLinked}}.Render()
	if !strings.HasPrefix(card, `<a class="tc-row tc-row--cols" href="#a" data-tc-page="/app/contacts/a">`) {
		t.Errorf("a row that is the link: %s", card)
	}
	if !strings.Contains(card, `<span class="tc-row__words">Анна</span> <span class="tc-badge is-linked">linked ×3</span>`) {
		t.Errorf("the name's badge: %s", card)
	}
	task := w.ColumnRow{Tick: &w.Tick{Label: "Done"}, Cells: []w.ColumnCell{{Column: w.ColumnName, Text: "Купить"}}, Href: "#t", Page: "/app/tasks/t"}.Render()
	if !strings.Contains(task, `<a class="tc-row__title tc-col--name" href="#t" data-tc-page="/app/tasks/t">`) || strings.Count(task, "data-tc-page") != 1 {
		t.Errorf("a row with a tick: %s", task)
	}
}
