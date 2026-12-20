package widget

import "strings"

// HeadTitleSize is the size of a head's title where it is not the page's.
type HeadTitleSize int

const (
	HeadTitle22 HeadTitleSize = iota // a page
	HeadTitle19                      // a panel, a card
	HeadTitle18                      // a folder, a preview
	HeadTitle17                      // a file in a narrow panel
)

func (s HeadTitleSize) class() string {
	return [...]string{"", "tc-head__title--t19", "tc-head__title--t18", "tc-head__title--t17"}[s]
}

// HeadTitle is the title of a head: the source's mark, the words, a badge.
type HeadTitle struct {
	Mark  *Mark
	Text  string
	Badge *Badge
	Size  HeadTitleSize
}

func (t HeadTitle) html() string {
	s := `<div` + class(nil, "tc-head__title", t.Size.class()) + `>`
	if t.Mark != nil {
		s += t.Mark.html(nil)
	}
	s += esc(t.Text)
	if t.Badge != nil {
		s += " " + t.Badge.html(nil)
	}
	return s + `</div>`
}

// HeadSubPart is what a line under the title holds.
type HeadSubPart interface {
	part
	headSubPart()
}

func (Text) headSubPart()   {}
func (Strong) headSubPart() {}
func (Span) headSubPart()   {}
func (Mono) headSubPart()   {}
func (Mark) headSubPart()   {}
func (Badge) headSubPart()  {}
func (Button) headSubPart() {}
func (Drop) headSubPart()   {}

// HeadSub is a line under the title: where the record lives, what is in the
// page, what is wrong.
type HeadSub struct {
	Parts []HeadSubPart
}

func (b HeadSub) html(own ...string) string {
	var s strings.Builder
	s.WriteString(`<div` + class(nil, append([]string{"tc-head__sub"}, own...)...) + `>`)
	for _, p := range b.Parts {
		s.WriteString(p.html(nil))
	}
	s.WriteString(`</div>`)
	return s.String()
}

// HeadPhoto is the photo in front of a person's head: the picture's place,
// or initials while there is none.
type HeadPhoto struct {
	Initials string
	Large    bool   // 76 px: a card
	Src      string // the photo itself; without it the place shows the initials
}

func (p HeadPhoto) html() string {
	if p.Src != "" {
		return `<span` + class(nil, "tc-avatar--photo", pick(p.Large, "tc-avatar--photo--sq76-t20")) + `><img class="tc-avatar__img"` + attr("src", p.Src) + ` alt=""></span>`
	}
	return `<span` + class(nil, "tc-avatar--photo", is("ph", p.Initials != ""), pick(p.Large, "tc-avatar--photo--sq76-t20")) + `>` + esc(p.Initials) + `</span>`
}

// HeadPad is the head's padding where it is not the page's.
type HeadPad int

const (
	HeadPadPage    HeadPad = iota
	HeadPadTopWide         // the wide step above: a head inside a component
	HeadSnug               // the normal step below: a snug head over a list
	HeadRule               // a rule below: a head over a document
)

func (p HeadPad) class() string {
	return [...]string{"", "tc-head--padt-wide", "tc-head--snug", "tc-head--rule"}[p]
}

// HeadTool is a small button under a head's lines, or one with its menu.
type HeadTool interface {
	part
	headTool()
}

func (Button) headTool() {}
func (Drop) headTool()   {}

// Head — tc-head
//
// Роль. Шапка страницы или панели: заголовок, строки под ним, действия справа.
// Вход. Head{Photo, Avatar, Kicker, Title, Crumbs, Subs, Tools, Meta, Back, Acts, Grouped, Middle, Pad}.
// Состояния. plain | acts | photo | avatar | crumbs | meta | middle | padded.
// Инварианты. Заголовок — один; строки под ним — после него, действия — в конце; отступы — перечисление; шапка печатает фрагмент своего кадра.
// Поведение. нет: поведение у действий.
// Эталон. кадр `s-contacts-1`, фрагмент `.tc-head`.
// Содержимое. Фотография или аватар, рубрика над заголовком, заголовок с меткой и бейджем, путь, строки под заголовком, строка кнопок, действия.
// Чего нет. Вкладок: разделы страницы — переключатель в действиях или бар под шапкой.
type Head struct {
	Photo  *HeadPhoto
	Avatar *Avatar
	Kicker *Rubric // a rubric over the title: what kind of page it is
	Title  *HeadTitle
	Crumbs *Crumbs
	Subs   []HeadSub
	Tools  []HeadTool // small buttons under the lines: a panel's own actions, and its «⋯» with the menu
	Meta   *HeadSub   // a single line instead of the titles: a document's head
	// Back is the way back first in the head, before Meta: a letter's
	// «← Inbox» (the owner, 30.09).
	Back    *Button
	Acts    *Acts
	Grouped bool // the photo and the titles side by side as one group
	Middle  bool // the actions centred on the titles, not on their top
	Pad     HeadPad
}

// Render prints the head.
func (h Head) Render() string { return h.html(nil) }

func (h Head) titles() string {
	var s strings.Builder
	if h.Kicker != nil {
		s.WriteString(h.Kicker.html(nil))
	}
	if h.Title != nil {
		s.WriteString(h.Title.html())
	}
	if h.Crumbs != nil {
		s.WriteString(h.Crumbs.html(nil))
	}
	for _, b := range h.Subs {
		s.WriteString(b.html())
	}
	if len(h.Tools) > 0 {
		s.WriteString(`<div class="tc-line tc-line--normal tc-sec__acts">`)
		for _, b := range h.Tools {
			s.WriteString(b.html(nil))
		}
		s.WriteString(`</div>`)
	}
	return s.String()
}

func (h Head) html(m mix) string {
	var s strings.Builder
	s.WriteString(`<div` + class(m, "tc-head", pick(h.Middle, "tc-head--mid"), h.Pad.class()) + `>`)
	var left string
	if h.Back != nil {
		left += h.Back.html(nil)
	}
	switch {
	case h.Meta != nil:
		if h.Photo != nil {
			left += h.Photo.html()
		}
		left += h.Meta.html("tc-head__sub--top0")
	case h.Grouped:
		if h.Photo != nil {
			left += h.Photo.html()
		}
		left += `<div class="tc-head__titles">` + h.titles() + `</div>`
	case h.Photo != nil:
		left += `<div class="tc-head__titles tc-line">` + h.Photo.html() + `<div class="tc-head__text">` + h.titles() + `</div></div>`
	case h.Avatar != nil:
		left += `<div class="tc-head__titles tc-head__titles--row">` + h.Avatar.html(nil) + `<div class="tc-head__text">` + h.titles() + `</div></div>`
	default:
		left += `<div class="tc-head__titles">` + h.titles() + `</div>`
	}
	// Кнопка назад живёт с левой половиной одной группой: иначе заголовки
	// уезжают в середину шапки (владелец, 07.12.2026).
	if h.Back != nil || h.Grouped {
		s.WriteString(`<div class="tc-head__group tc-head__group--ai-center">` + left + `</div>`)
	} else {
		s.WriteString(left)
	}
	if h.Acts != nil {
		s.WriteString(h.Acts.html(nil))
	}
	s.WriteString(`</div>`)
	return s.String()
}
