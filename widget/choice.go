package widget

import "strings"

// SegOption is one option of a segmented switch.
type SegOption struct {
	Label string
	Icon  Icon
	On    bool
	Title string // the accessible name of an option without a label
	Value string // what the option sends when the switch has a Name
	Href  string // the option is a link: a bar's order or filter by kind
	Count string // how many the option holds, after its label ("All 24")
	// Form makes the option a button that sends that form (its ID) to To:
	// a davloom device's access — read only or read and write — chosen by
	// a POST of its own, without a script too (Carrel's task 215).
	Form string
	To   string
	// Disables names the form's fields the option of a switch with a Name
	// switches off while it is chosen, separated by spaces as classes are:
	// «The whole calendar» and the days of a range (Carrel's task 194).
	Disables string
}

// SegVariant is the drawn size and alignment of a switch.
type SegVariant int

const (
	SegDefault      SegVariant = iota
	SegStart                   // aligned to the start of a form row
	SegCompact                 // 22 px high: inside a row
	SegStartSmall              // aligned to the start, 22 px, 11.5 px text
	SegCompactSmall            // 22 px, 11.5 px text: over a table in a text
)

func (v SegVariant) class() string {
	return [...]string{"", "tc-seg--start", "tc-seg--h22", "tc-seg--start tc-seg--h22 tc-seg--t11-5", "tc-seg--h22 tc-seg--t11-5"}[v]
}

// Seg — tc-seg
//
// Роль. Сомкнутый переключатель: один из нескольких вариантов, все на виду.
// Вход. Seg{Options, Variant, Place, Secondary, Tertiary, Name, Theme, Multiple, Swap, Target}.
// Состояния. default | start | compact | icons | radio | links | several.
// Инварианты. Выбран ровно один вариант, у ряда флажков (Multiple) — любые; у варианта без подписи есть доступное имя; переключатель печатает фрагмент своего кадра.
// Поведение. Нажатие выбирает вариант; стрелки ходят по вариантам внутри переключателя.
// Эталон. кадр `components-13`, фрагмент `.tc-seg`.
// Содержимое. Варианты: подпись, значок или оба, число; вариант — кнопка, радио формы или ссылка.
// Чего нет. Выпадающего списка: вариантов столько, сколько помещается; тесно — SegFold, больше — выбор (Pick).
type Seg struct {
	Options   []SegOption
	Variant   SegVariant
	Place     Place
	Secondary bool
	// Tertiary goes on a phone, where the switch means nothing: a card's
	// width of text when the screen is narrower than the reading width.
	Tertiary bool
	// Name makes the options radio buttons of a form: the chosen one sends
	// its Value, and the switch works without scripts.
	Name string
	// Theme makes the switch the theme's: options auto, light, dark; the
	// library's script keeps the choice in this browser (tc-theme).
	Theme bool
	// Multiple makes a switch with a Name a row of checkboxes: several
	// options at once, each ticked one sent (the days of a repeat).
	Multiple bool
	// Swap is Button.Swap for the options that are links: the width of a
	// note's text changes in place with the live layer.
	Swap string
	// Target is the name of the zone the links and forms inside ask their
	// address for with the live layer, instead of loading the page (Carrel's
	// task 84); without the layer they are plain links and forms.
	Target string
}

// Render prints the switch.
func (g Seg) Render() string { return g.html(nil) }

func (g Seg) html(m mix) string { return g.seg(m) }

// SegFold — tc-segfold
//
// Роль. Сегмент, которому тесно: на широкой полосе — сомкнутый переключатель ссылок, на узкой — выпадающий выбор с текущим вариантом (решение 30.09.2026).
// Вход. SegFold{Seg, Phone}.
// Состояния. default.
// Инварианты. Выбран ровно один вариант; у каждого варианта адрес; складывается там же, где полоса прячет второстепенное (is-2nd); виджет печатает фрагмент своего кадра.
// Поведение. На узкой полосе нажатие на текущий вариант открывает меню остальных (details, без сценария); выбор — переход по ссылке. Короткий переключатель (`Phone`) складывается только на полосе телефона, 640&nbsp;px и уже: Day / Week / Month / Range агенды.
// Эталон. кадр `s-contacts-7`, фрагмент `.tc-segfold`.
// Содержимое. Варианты: подпись и число; сегмент и меню из одних и тех же вариантов.
// Чего нет. Кнопок и радио: вариант сложенного сегмента — всегда ссылка.
type SegFold struct {
	Seg Seg // the switch of links; its options are the fold's menu too
	// Phone folds it on a phone's bar only (640 px and less): a short switch
	// that a wider bar holds — the agenda's Day / Week / Month / Range.
	Phone bool
}

// Render prints the switch and its fold.
func (f SegFold) Render() string { return f.html(nil) }

func (f SegFold) html(m mix) string {
	var s strings.Builder
	s.WriteString(`<span` + class(m, "tc-segfold", pick(f.Phone, "tc-segfold--phone")) + attr("data-tc-target", f.Seg.Target) + `>` + f.Seg.seg(nil))
	cur := ""
	for _, o := range f.Seg.Options {
		if o.On {
			cur = o.label()
		}
	}
	s.WriteString(`<details class="tc-segfold__pick"><summary class="tc-segfold__current">` + esc(cur) + `</summary><div class="tc-segfold__menu">`)
	for _, o := range f.Seg.Options {
		s.WriteString(`<a` + class(nil, is("on", o.On), "tc-segfold__item") + attr("href", o.Href) + attr("data-tc-swap", f.Seg.Swap) + attr("aria-current", pick(o.On, "true")) +
			attr("aria-label", pick(o.Label == "", o.Title)) + attr("title", pick(o.Label == "", o.Title)) + `>` + esc(o.Label))
		if o.Count != "" {
			s.WriteString(`<span class="tc-segfold__count">` + esc(o.Count) + `</span>`)
		}
		s.WriteString(`</a>`)
	}
	s.WriteString(`</div></details></span>`)
	return s.String()
}

// label is the option's words with its count.
func (o SegOption) label() string {
	if o.Count == "" {
		return o.Label
	}
	return o.Label + " " + o.Count
}

func (g Seg) seg(m mix) string {
	var s strings.Builder
	// radios make a radiogroup; links and buttons that send a form are no
	// radios, and a radiogroup of them names no radio to a reader
	role := "radiogroup"
	if g.Multiple {
		// «у ряда флажков (Multiple) — любые»: a checkbox row is no
		// radiogroup (the review of 20.12.2026)
		role = "group"
	}
	for _, o := range g.Options {
		if g.Name == "" && (o.Href != "" || o.Form != "") {
			role = "group"
		}
	}
	s.WriteString(`<span` + class(m, "tc-seg", g.Variant.class(), g.Place.class(), rank(g.Secondary), rank3(g.Tertiary)) + attr("data-tc-target", g.Target) + attr("role", role) + flag("data-tc-theme-switch", g.Theme) + `>`)
	for _, o := range g.Options {
		if g.Name != "" {
			kind := "radio"
			if g.Multiple {
				kind = "checkbox"
			}
			s.WriteString(`<label class="tc-seg__opt"><input class="tc-seg__box" type="` + kind + `"` + attr("name", g.Name) + attr("value", o.Value) +
				attr("aria-label", pick(o.Label == "", o.Title)) + flag("checked", o.On) + attr("data-tc-disables", o.Disables) + `>`)
			if o.Icon != "" {
				s.WriteString(`<svg width="13" height="13" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.4" fill="none"` + class(nil, pick(o.Label == "", iconAlone)) + `>` + o.Icon.use() + `</svg>`)
			}
			s.WriteString(esc(o.label()) + `</label>`)
			continue
		}
		if o.Href != "" {
			// a link keeps its icon and the name of an option without words
			// (Carrel's task 115: the view of a folder, list or tiles)
			s.WriteString(`<a` + class(nil, is("on", o.On), "tc-seg__opt") + attr("href", o.Href) + attr("data-tc-swap", g.Swap) + attr("aria-current", pick(o.On, "true")) +
				attr("aria-label", pick(o.Label == "", o.Title)) + attr("title", pick(o.Label == "", o.Title)) + `>`)
			if o.Icon != "" {
				s.WriteString(`<svg width="13" height="13" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.4" fill="none"` + class(nil, pick(o.label() == "", iconAlone)) + `>` + o.Icon.use() + `</svg>`)
			}
			s.WriteString(esc(o.label()) + `</a>`)
			continue
		}
		if o.Form != "" {
			s.WriteString(`<button` + class(nil, is("on", o.On), "tc-seg__opt") + ` type="submit"` + attr("form", o.Form) + attr("formaction", o.To) +
				attr("aria-pressed", boolText(o.On)) + attr("aria-label", pick(o.Label == "", o.Title)) + `>` + esc(o.label()) + `</button>`)
			continue
		}
		s.WriteString(`<button` + class(nil, is("on", o.On), "tc-seg__opt") + ` type="button" role="radio"` +
			attr("aria-checked", pick(o.On, "true")) + attr("aria-label", pick(o.Label == "", o.Title)) + `>`)
		if o.Icon != "" {
			s.WriteString(`<svg width="13" height="13" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.4" fill="none"` + class(nil, pick(o.Label == "", iconAlone)) + `>` + o.Icon.use() + `</svg>`)
		}
		s.WriteString(esc(o.label()) + `</button>`)
	}
	s.WriteString(`</span>`)
	return s.String()
}

// CheckPart is what a check's label holds: running text, a badge, a number
// field inside the sentence, a choice of a conflict.
type CheckPart interface {
	part
	checkPart()
}

func (Text) checkPart()   {}
func (Dim) checkPart()    {}
func (Mono) checkPart()   {}
func (Choice) checkPart() {}

// Choice is one side of a conflict in a check's label: where the value comes
// from, then the value.
type Choice struct {
	Source string
	Value  string
}

func (c Choice) html(mix) string {
	return `<span class="tc-diff__value"><span class="tc-diff__source">` + esc(c.Source) + `</span>` + esc(c.Value) + `</span>`
}

// Check — tc-check
//
// Роль. Флажок с подписью: включено или нет; или один из нескольких (Radio) — тогда кружок, выбранный с точкой.
// Вход. Check{On, Parts, Label, Tertiary, Name, Value, Disables, Radio, Required, Of, Reason, AutoSave, Send}.
// Состояния. on | off | rich | tertiary | box | radio | disabled.
// Инварианты. Включено или нет — одно поле; флажок — кнопка с подписью или флажок формы (Name), у него есть доступное имя; флажок печатает фрагмент своего кадра.
// Поведение. Нажатие переключает; пробел — тоже. Флажок формы с Reason выключен, причина — его подсказка. Флажок с Send — кнопка чужой формы: нажатие отправляет её с тем, во что он переключается, без сценария тоже.
// Эталон. кадр `components-10`, фрагмент `.tc-check`.
// Содержимое. Подпись: текст, приглушённое пояснение, моноширинный кусок, бейдж, число внутри фразы, сторона конфликта.
// Чего нет. Третьего состояния: частичный выбор — у строки источника (tc-tickrow), не у флажка.
type Check struct {
	On    bool
	Parts []CheckPart
	Label string // the accessible name when the parts are not plain words
	// Name makes the check a checkbox of a form: ticked, it sends Value, and
	// it switches without scripts.
	Name  string
	Value string
	// Disables names the form's fields the check switches off while it is
	// ticked, separated by spaces as classes are: «The server asks no
	// password» and Password; All day and «start.time due.time» (Carrel's
	// task 111).
	Disables string
	// Radio makes a check with a Name one of several of that name: a
	// property's version in a conflict (Carrel's task 132).
	Radio bool
	// Required makes a check with a Name one the form cannot be sent
	// without: of a Radio, one of its name must be chosen (Carrel's task
	// 198: a conflict's card with no side chosen beforehand).
	Required bool
	// Of is the ID of the form a check with a Name belongs to without
	// standing in it, as Input.Of: the consent to the second stage under its
	// trace (Carrel's task 195).
	Of string
	// Tertiary goes under «⋯» on a phone when the check stands in a bar.
	Tertiary bool
	// Reason turns a check with a Name off and says why: «Let users send
	// letters» while mail is not configured (Carrel's task 208).
	Reason string
	// AutoSave makes a check without a Name the auto-save of its edit bar,
	// with the library's script (Carrel's task 286): the tick is kept in this
	// browser under this name — a notebook's, or one for all; ticked, the
	// edit's form goes by itself after a pause in typing, as Save sends it,
	// without leaving the page.
	AutoSave string
	// Send makes a check without a Name the button of a form it does not
	// stand in: pressed, it sends the form by its ID with Name and Value —
	// the state it turns to —, without scripts too. «The server puts a copy
	// of sent letters into Sent itself» in a mailbox's card (Carrel's task
	// 300), as a row's Tick sends the collections' form.
	Send Send
}

// Render prints the check.
func (c Check) Render() string { return c.html(nil) }

func (c Check) html(m mix) string {
	var s strings.Builder
	if c.Name != "" {
		kind := "checkbox"
		if c.Radio {
			kind = "radio"
		}
		s.WriteString(`<label` + class(m, "tc-check", rank3(c.Tertiary)) + attr("title", c.Reason) + `><input class="tc-check__box" type="` + kind + `"` + attr("form", c.Of) + attr("name", c.Name) + attr("value", c.Value) +
			attr("aria-label", c.Label) + flag("checked", c.On) + flag("required", c.Required) + flag("disabled", c.Reason != "") + attr("data-tc-disables", c.Disables) + `><span` + class(nil, "tc-tickrow__tick", pick(!c.On || c.Radio, "is-off")) + `></span>`)
		for _, p := range c.Parts {
			s.WriteString(p.html(nil))
		}
		s.WriteString(`</label>`)
		return s.String()
	}
	typ := "button"
	if c.Send.Form != "" {
		typ = "submit"
	}
	s.WriteString(`<button` + class(m, "tc-check", rank3(c.Tertiary)) + ` type="` + typ + `" role="checkbox"` + attr("aria-checked", boolText(c.On)) +
		attr("aria-label", c.Label) + attr("data-tc-autosave", c.AutoSave) + attr("form", c.Send.Form) + attr("name", c.Send.Name) + attr("value", c.Send.Value) + `><span` + class(nil, "tc-tickrow__tick", pick(!c.On, "is-off")) + `></span>`)
	for _, p := range c.Parts {
		s.WriteString(p.html(nil))
	}
	s.WriteString(`</button>`)
	return s.String()
}

// CheckForm — tc-checkform
//
// Роль. Отметки полосы, которые сами — форма: «Compact rows» уходит GET-запросом с остальными выборами списка.
// Вход. CheckForm{Checks, Action, Hidden, Apply, Tertiary}.
// Состояния. default.
// Инварианты. Отметки — флажки формы (Check.Name); форма отправляет её и скрытые поля; без сценария — кнопкой Apply, со сценарием — при смене; виджет печатает фрагмент своего кадра.
// Поведение. Смена отметки отправляет форму (сценарий); без сценария — Apply рядом.
// Эталон. кадр `s-contacts-1`, фрагмент `.tc-checkform`.
// Содержимое. Флажок с подписью, скрытые поля, Apply для работы без сценария; в меню «⋯» — те же отметки пунктами-флажками (двойник отметок полосы, Carrel's task 82).
// Чего нет. Своего вида: вид у флажка; Apply виден, только пока страница без сценария (data-tc-noscript на html, его снимает tc.js).
type CheckForm struct {
	Checks []Check  // the checkboxes of the form: Name and Value set
	Action string   // where the form goes (GET)
	Hidden []Hidden // the list's other choices that go with it
	Apply  Button   // what sends it on a page without a script: Apply, small, a submit
	// Tertiary goes under «⋯» on a phone, with the checks.
	Tertiary bool
}

// Render prints the form.
func (f CheckForm) Render() string { return f.html(nil) }

func (f CheckForm) html(m mix) string {
	var s strings.Builder
	s.WriteString(`<form` + class(m, "tc-checkform", rank3(f.Tertiary)) + attr("action", f.Action) + ` method="get">`)
	for _, c := range f.Checks {
		s.WriteString(c.html(nil))
	}
	for _, h := range f.Hidden {
		s.WriteString(h.html(nil))
	}
	apply := f.Apply
	apply.Submit = true // the mockup's Apply is type="submit" (the review of 20.12.2026)
	s.WriteString(`<span class="tc-checkform__apply">` + apply.html(nil) + `</span></form>`)
	return s.String()
}

// inMenu prints the form inside a menu — the twin of a bar's checks under
// «⋯»: the same GET form, its checks menu items with tick boxes.
// plainChecks is the label of a check as one line of words: the menu twin
// carries no parts of its own (the review of 20.12.2026).
func plainChecks(p CheckPart) string {
	switch v := p.(type) {
	case Text:
		return string(v)
	case Dim:
		return plain(v.Parts)
	case Mono:
		return v.Text
	case Choice:
		return v.Source + " " + v.Value
	}
	return ""
}

func (f CheckForm) inMenu() string {
	var s strings.Builder
	s.WriteString(`<form` + class(nil, "tc-checkform", rank3(f.Tertiary)) + attr("action", f.Action) + ` method="get">`)
	for _, c := range f.Checks {
		t := TickedOff
		if c.On {
			t = TickedOn
		}
		label := c.Label
		if label == "" {
			for _, p := range c.Parts {
				label += plainChecks(p)
			}
		}
		s.WriteString(MenuItem{Name: c.Name, Value: c.Value, Tick: &TickBox{Ticked: t}, Label: label,
			Reason: c.Reason, Required: c.Required, Of: c.Of, Tertiary: c.Tertiary}.html(nil))
	}
	for _, h := range f.Hidden {
		s.WriteString(h.html(nil))
	}
	s.WriteString(`<span class="tc-checkform__apply">` + f.Apply.html(nil) + `</span></form>`)
	return s.String()
}

// Range — tc-range
//
// Роль. Диапазон дат: два поля, стрелка между ними и кнопка, которая показывает.
// Вход. Range{From, To, Show, Wrap, Secondary, Action, Hidden}.
// Состояния. default | wrap | form.
// Инварианты. Начало — слева, конец — справа, между ними стрелка; диапазон печатает фрагмент своего кадра.
// Поведение. Show применяет диапазон; Enter в поле — то же. С адресом (Action) диапазон — форма GET: From и To уходят полями, Show её отправляет, без сценария.
// Эталон. кадр `components-18`, фрагмент `.tc-range`.
// Содержимое. Два поля и кнопка.
// Чего нет. Выбора диапазона в одном поле: две даты — два поля.
type Range struct {
	From      Input
	To        Input
	Show      Button
	Wrap      bool // the range wraps inside a narrow menu; every range wraps where it does not fit (Р-65)
	Secondary bool
	Action    string // the range is a form that sends From and To there (GET)
	// Hidden are the list's other choices that go with it: view=range
	// (Carrel's task 107).
	Hidden []Hidden
}

// Render prints the range.
func (r Range) Render() string { return r.html(nil) }

func (r Range) html(m mix) string {
	tag, form := "span", ""
	if r.Action != "" {
		tag, form = "form", attr("action", r.Action)+` method="get"`
		r.Show.Submit = true
	}
	hidden := ""
	if r.Action != "" {
		for _, h := range r.Hidden {
			hidden += h.html(nil)
		}
	}
	return multipart(`<` + tag + class(m, "tc-range", pick(r.Wrap, "tc-range--wrap"), rank(r.Secondary)) + form + `>` + hidden + r.From.html(nil) +
		`<i class="tc-range__dash">→</i>` + r.To.html(nil) + r.Show.html(nil) + `</` + tag + `>`)
}

func boolText(on bool) string {
	if on {
		return "true"
	}
	return "false"
}
