package widget

import (
	"strings"
)

// FieldPart is what a form field holds: its controls and its own elements —
// the hint, the swatches, the zoom, a row, a group, the photo.
type FieldPart interface {
	part
	fieldPart()
}

func (Input) fieldPart()     {}
func (Pick) fieldPart()      {}
func (Area) fieldPart()      {}
func (TagInput) fieldPart()  {}
func (Seg) fieldPart()       {}
func (Check) fieldPart()     {}
func (Button) fieldPart()    {}
func (Line) fieldPart()      {}
func (FieldHint) fieldPart() {}
func (Swatches) fieldPart()  {}
func (Zoom) fieldPart()      {}
func (Group) fieldPart()     {}
func (Photo) fieldPart()     {}
func (Dim) fieldPart()       {}
func (Drop) fieldPart()      {}
func (Menu) fieldPart()      {}

// HintVariant is the drawn form of a field's hint.
type HintVariant int

const (
	HintPlain  HintVariant = iota
	HintNarrow             // at most 150 px: beside a photo
	HintSmall              // 11 px, dusty
	HintDanger             // what is wrong with the value
	HintColumn             // at most 580 px: the reading column of a settings page (the owner, 27.10)
)

func (v HintVariant) class() string {
	return [...]string{"", "tc-field__hint--max150", "tc-field__hint--t11-dusty", "tc-dim--danger", "tc-field__hint--max580"}[v]
}

// FieldHint is the line under a field that says what the value means.
type FieldHint struct {
	Parts   []Inline
	Variant HintVariant
}

func (h FieldHint) html(mix) string {
	var s strings.Builder
	s.WriteString(`<span` + class(nil, "tc-field__hint", h.Variant.class()) + `>`)
	for _, p := range h.Parts {
		s.WriteString(p.html(nil))
	}
	s.WriteString(`</span>`)
	return s.String()
}

// Swatches is a choice of colour: one swatch per colour, one of them chosen.
type Swatches struct {
	Colours []string
	On      int // the index of the chosen colour
	// Name makes the colours radio buttons of a form: the chosen one sends
	// its colour, without a script too (Carrel's task 135).
	Name string
}

func (w Swatches) html(mix) string {
	var s strings.Builder
	s.WriteString(`<span class="tc-line tc-line--normal tc-field__swatches" role="radiogroup">`)
	for i, c := range w.Colours {
		if w.Name != "" {
			// the chosen one is outlined by its checked radio, not by a class
			s.WriteString(`<label` + attr("data-tc-colour", c) + class(nil, "tc-field__swatch") + `><input class="tc-seg__box" type="radio"` +
				attr("name", w.Name) + attr("value", c) + attr("aria-label", c) + flag("checked", i == w.On) + `></label>`)
			continue
		}
		s.WriteString(`<span` + attr("data-tc-colour", c) + class(nil, "tc-field__swatch", pick(i == w.On, "tc-field__swatch--on")) +
			` role="radio"` + attr("aria-checked", boolText(i == w.On)) + attr("aria-label", c) + `></span>`)
	}
	s.WriteString(`</span>`)
	return s.String()
}

// Zoom is a zoom slider: the rail, its fill and knob, the value after it.
type Zoom struct {
	Value string // "1.6×"
}

func (z Zoom) html(mix) string {
	return `<span class="tc-line tc-line--normal tc-field__zoom"><span class="tc-field__rail"><span class="tc-field__fill"></span>` +
		`<span class="tc-field__knob"></span></span>` + Mono{Text: z.Value, Variant: Mono11Dusty}.html(nil) + `</span>`
}

// GroupForm is how a group of checks sits under a label.
type GroupForm int

const (
	GroupRow    GroupForm = iota // side by side, the wide step apart
	GroupColumn                  // one under another, the tight step apart
)

// Group is several controls under one label.
type Group struct {
	Form  GroupForm
	Items []FieldPart
}

func (g Group) html(mix) string {
	var s strings.Builder
	s.WriteString([...]string{
		`<div class="tc-line tc-line--wide tc-card__top2">`,
		`<div class="tc-stack tc-stack--tight tc-card__top2">`}[g.Form])
	for _, it := range g.Items {
		s.WriteString(it.html(nil))
	}
	s.WriteString(`</div>`)
	return s.String()
}

// Photo is a field's photo: the picture's place and, beside it, what can be
// done with it.
type Photo struct {
	Initials string // shown while there is no photo
	Side     []FieldPart
	Src      string // the photo's address: the picture fills the place
	ID       string // the place a picked photo shows in at once (FileField.Preview)
}

func (p Photo) html(mix) string {
	var s strings.Builder
	if p.Src != "" {
		s.WriteString(`<div class="tc-field__photo-row"><span class="tc-avatar--photo"` + attr("id", p.ID) + `><img class="tc-avatar__img"` + attr("src", p.Src) +
			` alt=""></span><div class="tc-stack tc-stack--tight tc-field__photo-side">`)
	} else {
		s.WriteString(`<div class="tc-field__photo-row"><span` + class(nil, "tc-avatar--photo", is("ph", p.Initials != "")) + attr("id", p.ID) + `>` +
			esc(p.Initials) + `</span><div class="tc-stack tc-stack--tight tc-field__photo-side">`)
	}
	for _, it := range p.Side {
		s.WriteString(it.html(nil))
	}
	s.WriteString(`</div></div>`)
	return s.String()
}

// LabelPart is what a field's label holds after its words.
type LabelPart interface {
	part
	labelPart()
}

func (Dim) labelPart()   {}
func (Plain) labelPart() {}

// FieldWidth is the width of a field in its form row.
type FieldWidth int

const (
	FieldAuto FieldWidth = iota
	FieldXS
	FieldSM
	FieldMD
	FieldLG
	FieldXL
	FieldFull
	FieldW100
	FieldW280
	FieldFix96
	FieldFix130
	FieldFix150
	FieldFixAuto
	FieldFill120
	FieldFill200
	FieldFill300
	FieldFlex2_280
	FieldFlex3_320
	FieldMax640Fill460
	FieldW580   // the reading column of a settings page (the owner, 27.10)
	FieldInline // label and control in one line
)

func (w FieldWidth) class() string {
	return [...]string{"", "tc-field--xs", "tc-field--sm", "tc-field--md", "tc-field--lg", "tc-field--xl", "tc-field--full",
		"tc-field--w100", "tc-field--w280", "tc-field--fix96", "tc-field--fix130", "tc-field--fix150", "tc-field--fixauto",
		"tc-field--fill120", "tc-field--fill200", "tc-field--fill300", "tc-field--flex2-280", "tc-field--flex3-320",
		"tc-field--max640-fill460", "tc-field--w580", "tc-field--inline"}[w]
}

// Field — tc-field
//
// Роль. Поле формы: подпись и контролы под ней, подсказка о том, что значит значение.
// Вход. Field{Label, LabelAside, LabelSpan, Parts, Width, Gapped, OwnLine, Place, Action, Post, Sends, Hidden, Changed}.
// Состояния. labelled | bare | hint | group | swatches | zoom | photo | own-line.
// Инварианты. Ширина — перечисление: поле даты не растягивается, растягивается поле тегов; подпись связана с контролом; поле печатает фрагмент своего кадра.
// Поведение. Поле с Changed появляется, пока названные поля формы отличаются от пришедших со страницей, и прячется, когда правку вернули; остальное — у контролов.
// Эталон. кадр `components-10`, фрагмент `.tc-field`.
// Содержимое. Контролы (ввод, выбор, текст, теги, сегмент, флажки, кнопки, строка), подсказка, образцы цвета, масштаб, группа флажков, фотография, выпадашка и меню под полем.
// Чего нет. Проверки значения: что неверно, говорит подсказка, которую ставит экран.
type Field struct {
	Label      string // " " keeps an empty label: the row lines up with its neighbours
	LabelAside LabelPart
	LabelSpan  bool // the label is not for one control: the photo field
	Parts      []FieldPart
	Width      FieldWidth
	Gapped     bool // the normal step between several checks; false: the form's
	OwnLine    bool
	Place      Place
	// Action makes the field a GET form of its own: Enter in its line sends
	// it — the duplicates' threshold in the head (Carrel's task 131).
	Action string
	// Post makes that form a POST, with Sends — its hidden fields, the CSRF
	// token first: what Enter in the line writes, the threshold kept with
	// the person's decisions (Carrel's task 190).
	Post  bool
	Sends []Hidden
	// Hidden is a field that is in the form and not on the screen: one that
	// an option of a pick shows (PickOption.Shows). Its controls are not
	// sent while it is hidden.
	Hidden bool
	// Changed names the fields of the form whose change brings this one:
	// a question that only an edit of them raises — «Published links» when
	// the address or the login of a connection changes (the owner, 16.10).
	// Printed hidden, the library's script shows it while one of them
	// differs from what the page brought and hides it again when the edit
	// is undone; without the script the screen asks after Save.
	Changed []string
}

// Render prints the field.
func (f Field) Render() string { return f.html(nil) }

func (f Field) html(m mix) string {
	var s strings.Builder
	gap := ""
	if f.Gapped {
		gap = "tc-field--gap"
	}
	tag := "div"
	if f.Action != "" {
		tag = "form"
	}
	verb := ` method="get"`
	if f.Post {
		verb = ` method="post"`
	}
	s.WriteString(`<` + tag + class(m, "tc-field", is("own-line", f.OwnLine), f.Width.class(), gap, f.Place.class()) + attr("action", f.Action) + pick(f.Action != "", verb) + attr("data-tc-changed", strings.Join(f.Changed, " ")) + flag("hidden", f.Hidden) + `>`)
	if f.Action != "" {
		// the sends go with the field's own form: without one they would go
		// with the form around it (the review of 20.12.2026)
		for _, h := range f.Sends {
			s.WriteString(h.html(nil))
		}
	}
	aside := ""
	if f.LabelAside != nil {
		aside = " " + f.LabelAside.html(nil)
	}
	switch {
	case f.LabelSpan:
		s.WriteString(`<span class="tc-field__label">` + esc(f.Label) + aside + `</span>`)
	case f.Label != "":
		s.WriteString(`<label>` + esc(f.Label) + aside + `</label>`)
	}
	for _, p := range f.Parts {
		s.WriteString(p.html(nil))
	}
	s.WriteString(`</` + tag + `>`)
	return multipart(s.String())
}

// FieldSetPart is what a group of fields holds after its rubric.
type FieldSetPart interface {
	part
	fieldSetPart()
}

func (Field) fieldSetPart()    {}
func (Button) fieldSetPart()   {}
func (Template) fieldSetPart() {}

// Template is the row a button «Add …» adds (Button.Adds): its fields, with
// «{n}» in their names for the library's script to replace by the smallest
// number the form does not use yet. It is not drawn.
type Template struct {
	ID    string
	Items []FieldSetPart
}

func (t Template) html(mix) string {
	var s strings.Builder
	s.WriteString(`<template` + attr("id", t.ID) + `>`)
	for _, it := range t.Items {
		s.WriteString(it.html(nil))
	}
	s.WriteString(`</template>`)
	return s.String()
}
func (Line) fieldSetPart()      {}
func (Grow) fieldSetPart()      {}
func (FieldGrid) fieldSetPart() {}

// FieldGrid is a grid of choices in a group of fields: sources to copy.
type FieldGrid struct {
	Items []FieldGridPart
}

// FieldGridPart is what a group's grid holds.
type FieldGridPart interface {
	part
	fieldGridPart()
}

func (g FieldGrid) html(mix) string {
	var s strings.Builder
	s.WriteString(`<div class="tc-grow tc-fset__grid">`)
	for _, it := range g.Items {
		s.WriteString(it.html(nil))
	}
	s.WriteString(`</div>`)
	return s.String()
}

// FieldGridColumn is a column of a grid of choices: a source and what is
// chosen under it, kept together however the grid wraps (Carrel's task
// 193).
type FieldGridColumn struct {
	Items []TickRow
}

func (FieldGridColumn) fieldGridPart() {}

func (c FieldGridColumn) html(mix) string {
	var s strings.Builder
	s.WriteString(`<div class="tc-fset__col">`)
	for _, it := range c.Items {
		s.WriteString(it.html(nil))
	}
	s.WriteString(`</div>`)
	return s.String()
}

// FieldSetVariant is the drawn form of a group of fields.
type FieldSetVariant int

const (
	FieldSetPlain FieldSetVariant = iota // a rule above: one group after another
	FieldSetLead                         // the first group: no rule above
	FieldSetRule                         // a rule the full width
)

func (v FieldSetVariant) class() string {
	return [...]string{"", "tc-fset--lead", "tc-fset--rule"}[v]
}

// FieldSet — tc-fset
//
// Роль. Группа полей формы под рубрикой: «Phone numbers», «Email», «Password».
// Вход. FieldSet{Rubric, Items, Variant, Action, Method, Fields}.
// Состояния. plain | lead.
// Инварианты. Рубрика — первой, поля — после неё; первая группа формы без линейки сверху; группа печатает фрагмент своего кадра.
// Поведение. Группа с адресом (Action) — своя форма: её кнопка шлёт её поля, а не поля соседних групп.
// Эталон. кадр `s-contacts-3`, фрагмент `.tc-fset`.
// Содержимое. Поля, кнопки, строки, переносы, сетка выбора, сообщение, таблица.
// Чего нет. Сворачивания: группа всегда открыта.
type FieldSet struct {
	Rubric  FieldSetRubric
	Items   []FieldSetPart
	Variant FieldSetVariant
	// Action makes the group a form of its own (Carrel's task 149): a page
	// of settings holds several — a name with its Save, an address with its
	// Change — and each button sends its own group's fields. Such a group
	// stands in a Form without an Action: a form holds no form.
	Action string
	Method string
	Fields []Hidden
}

// FieldSetRubric is the heading of a group of fields.
type FieldSetRubric interface {
	part
	fieldSetRubric()
}

// Render prints the group.
func (g FieldSet) Render() string { return g.html(nil) }

func (g FieldSet) html(m mix) string {
	var s strings.Builder
	tag := "div"
	if g.Action != "" {
		tag = "form"
		s.WriteString(`<form` + class(m, "tc-fset", g.Variant.class()) + attr("action", g.Action) + ` method="` + method(g.Method) + `">`)
		for _, h := range g.Fields {
			s.WriteString(h.html(nil))
		}
	} else {
		s.WriteString(`<div` + class(m, "tc-fset", g.Variant.class()) + `>`)
	}
	if g.Rubric != nil {
		s.WriteString(g.Rubric.html(nil))
	}
	for _, it := range g.Items {
		s.WriteString(it.html(nil))
	}
	s.WriteString(`</` + tag + `>`)
	if g.Action != "" {
		return multipart(s.String())
	}
	return s.String()
}

// FormPart is what a form holds.
type FormPart interface {
	part
	formPart()
}

func (Field) formPart()      {}
func (FieldSet) formPart()   {}
func (Check) formPart()      {}
func (Rubric) formPart()     {}
func (FormCols) formPart()   {}
func (FormColumn) formPart() {}

// FormCols is a row of fields that stays one row: a name split into parts.
type FormCols struct {
	Items []Field
}

func (c FormCols) html(mix) string {
	var s strings.Builder
	s.WriteString(`<div class="tc-line tc-form__cols">`)
	for _, f := range c.Items {
		s.WriteString(f.html(nil))
	}
	s.WriteString(`</div>`)
	return s.String()
}

// FormColumn is a column of a form laid out in columns.
type FormColumn struct {
	Wide  bool // 460 px; otherwise 300
	Items []FormColumnPart
}

// FormColumnPart is what a form's column holds.
type FormColumnPart interface {
	part
	formColumnPart()
}

func (c FormColumn) html(mix) string {
	var s strings.Builder
	w := "tc-form__col--300"
	if c.Wide {
		w = "tc-form__col--460"
	}
	s.WriteString(`<div class="tc-stack tc-stack--wide ` + w + `">`)
	for _, it := range c.Items {
		s.WriteString(it.html(nil))
	}
	s.WriteString(`</div>`)
	return s.String()
}

// FormVariant is the drawn padding and flow of a form.
type FormVariant int

const (
	FormPlain         FormVariant = iota
	FormFlush                     // no side padding: inside a dialog
	FormFlushBottom               // no bottom padding
	FormFlushAll                  // no padding: inside a card
	FormGapFields                 // the wide step down, fields side by side the loose step apart, no padding
	FormBottom                    // the wide step below
	FormColumnFlush               // one column, no padding
	FormColumnWide                // one column, the wide step apart, no padding
	FormColumnWideMid             // the same, centred at 340 px
)

func (v FormVariant) class() string {
	return [...]string{"", "tc-form--padl0-padr0", "tc-form--padb0", "tc-form--pad0", "tc-form--gap-fields-pad0",
		"tc-form--padb", "tc-form--col tc-form--pad0", "tc-form--col tc-form--gap-wide tc-form--pad0",
		"tc-form--col tc-form--gap-wide tc-form--mid340 tc-form--pad0"}[v]
}

// Form — tc-form
//
// Роль. Форма: поля и группы полей, которые переносятся по ширине.
// Вход. Form{Items, Variant, Tight, Action, Method, Fields, ID, Target, Recount}.
// Состояния. plain | tight | flush | column | columns | action.
// Инварианты. Поля переносятся, а не сжимаются; отступы формы — перечисление; форма печатает фрагмент своего кадра.
// Поведение. Enter в поле формы отправляет форму.
// Эталон. кадр `s-agenda-3`, фрагмент `.tc-form`.
// Содержимое. Поля, группы полей, флажки, ряды полей, колонки.
// Чего нет. Кнопок сохранения: они в шапке экрана или в подвале формы (tc-formfoot).
type Form struct {
	Items   []FormPart
	Variant FormVariant
	Tight   bool // the form of a side panel: smaller gaps
	// Action makes the form a form element that sends its fields there;
	// Method is "post" (when empty) or "get"; Fields are its hidden fields:
	// CSRF, the record's version.
	Action string
	Method string
	Fields []Hidden
	ID     string // what a button outside the form names in its Form: «Sign in» under the fields
	// Target is the name of the zone the links and forms inside ask their
	// address for with the live layer, instead of loading the page (Carrel's
	// task 84); without the layer they are plain links and forms.
	Target string
	// Recount names, by their IDs, the elements the live layer puts in place
	// when a field of the form changes: it asks the form's address with its
	// fields (GET) and takes them from the answer — the line at Attach that
	// says what the chosen days weigh (Carrel's task 194). Without the layer
	// the line says so after the form is sent.
	Recount string
}

// Render prints the form.
func (f Form) Render() string { return f.html(nil) }

func (f Form) html(m mix) string {
	var s strings.Builder
	tag := "div"
	if f.Action != "" {
		tag = "form"
		s.WriteString(`<form` + class(m, "tc-form", is("tight", f.Tight), f.Variant.class()) + attr("id", f.ID) + attr("action", f.Action) + ` method="` + method(f.Method) + `"` + attr("data-tc-target", f.Target) + attr("data-tc-recount", f.Recount) + `>`)
		for _, h := range f.Fields {
			s.WriteString(h.html(nil))
		}
	} else {
		s.WriteString(`<div` + class(m, "tc-form", is("tight", f.Tight), f.Variant.class()) + `>`)
	}
	for _, it := range f.Items {
		// a form holds no form: inside a form that sends, every nested form
		// stands down and prints its plain tag (the review of 20.12.2026);
		// a Form that sends nothing holds them as they are
		if f.Action != "" {
			it = demoteForm(it).(FormPart)
		}
		s.WriteString(it.html(nil))
	}
	s.WriteString(`</` + tag + `>`)
	return multipart(s.String())
}

func method(m string) string {
	if m == "" {
		return "post"
	}
	return strings.ToLower(m)
}

// Hidden is a hidden field of a form: its name and value go with the form and
// nothing is drawn — the CSRF token, a record's version.
type Hidden struct {
	Name  string
	Value string
}

func (h Hidden) html(mix) string {
	return `<input type="hidden"` + attr("name", h.Name) + attr("value", h.Value) + `>`
}

// FileField is the file a button or a menu item picks for a PostForm
// (Carrel's task 109): the control is a label around the file input, which
// the browser opens without a script; with the library's script the choice
// sends the form at once, without one the input shows what was chosen and a
// NoScript «Upload» beside it sends it.
type FileField struct {
	Form   string // the PostForm's ID
	Name   string // the field's name: PostForm.File
	Accept string // image/*, for a photo
	Label  string // the input's accessible name
	// To, without Form, sends the form the field stands in to this address
	// when a file is picked: a new record's form keeps what is typed
	// (Carrel's task 122); without a script, an item or a button with the
	// same To sends it.
	To string
	// List makes the field one of an edit's (the owner's decision of 02.10):
	// it belongs to its form and goes with its Save — an edit is not reloaded
	// midway. The library's script shows a picked file as the row of the
	// menu item it stands in (MenuItem.Row) at the end of the element List
	// names. Without a script the field shows what was picked.
	List string
	// Shows is the ID of the line that shows the picked file's name
	// (Input.Picked): an import's file, sent with its form (Carrel's task
	// 133).
	Shows string
	// Preview is the ID of the picture that shows a picked photo at once:
	// the photo of a contact's edit, sent with Save.
	Preview string
	// Many lets several files be picked at once: the Files of an upload
	// (Carrel's task 119).
	Many bool
	// Folder picks a folder, in the system's own dialog for one: every file
	// in it goes, named by its path inside the folder — the browser does it
	// without a script.
	Folder bool
	// Disabled keeps the picker shut: the button that picks the file is off
	// (the review of 20.12.2026: the label stayed active).
	Disabled bool
	// Size is the name of the fields that tell each file's length before
	// the files themselves: «size» sends «size.<name>» in bytes, the name
	// being the file's — its path inside the folder for a Folder. Only the
	// library's script knows the lengths and writes the fields when the
	// files are picked: without one they are not sent.
	Size string
	// Ranges is the address that names the parts of the file to send
	// (Carrel's task 213: a large archive is read where it lies). With the
	// live layer the form asks it first — the other fields, «<name>.name»
	// and «<name>.size» — and it answers lines «offset length»; the form
	// then sends those parts under the field's name, each called
	// «offset-length», instead of the file. Without the layer the whole
	// file goes.
	Ranges string
	// Taken is the address that says which of the picked files' names are
	// taken where they go (Carrel's task 214: nothing of a file is kept
	// while a question waits). With the live layer and a queue that shows
	// the form (Queue.Progress, Queue.Taken) the form asks it first — its
	// hidden fields and a «name» a file — and it answers the taken names, a
	// line each; the queue asks about each, and the form goes when all are
	// answered: skipped files left out, «taken.<name>» = keep or replace
	// for the rest. Without the layer the server asks after the upload.
	Taken string
}

// PickedRow is the row a picked file of an edit becomes: a document's
// attachment, a line of a form's.
type PickedRow interface {
	part
	pickedRow()
}

func (DocAttach) pickedRow() {}
func (Line) pickedRow()      {}

func (f FileField) input() string {
	return `<input class="tc-file" type="file"` + attr("name", f.Name) + attr("form", f.Form) + attr("accept", f.Accept) + attr("aria-label", f.Label) + flag("disabled", f.Disabled) +
		attr("data-tc-to", f.To) + attr("data-tc-list", f.List) + attr("data-tc-preview", f.Preview) + attr("data-tc-shows", f.Shows) +
		attr("data-tc-size", f.Size) + attr("data-tc-ranges", f.Ranges) + attr("data-tc-taken", f.Taken) + flag("multiple", f.Many || f.Folder) + flag("webkitdirectory", f.Folder) + `>`
}

// multipart makes a printed form one that sends files, when a file field
// of its own stands in it (a FileField without Form): a browser sends only
// the names of the files of a form that does not say so, script or none
// (Carrel's task 119). A field that names another form is that form's.
func multipart(form string) string {
	field, open := `<input class="tc-file" type="file"`, `" method="post"`
	end := strings.Index(form, ">")
	at := strings.Index(form[:end+1], open)
	if !strings.HasPrefix(form, "<form") || at < 0 || strings.Contains(form[:end], ` enctype="`) {
		return form
	}
	for rest := form; ; {
		i := strings.Index(rest, field)
		if i < 0 {
			return form
		}
		rest = rest[i+len(field):]
		if j := strings.Index(rest, ">"); !strings.Contains(rest[:j], ` form="`) {
			return form[:at+len(open)] + ` enctype="multipart/form-data"` + form[at+len(open):]
		}
	}
}

// PostForm — tc-post
//
// Роль. Форма POST без полей на виду: её отправляет кнопка, стоящая где угодно на странице, по её имени (Button.Form).
// Вход. PostForm{ID, Action, Fields, File, Accept, Many, Target, Select, Multipart, Method}.
// Состояния. default.
// Инварианты. Форму не видно: в ней только скрытые поля; форма печатает фрагмент своего кадра.
// Поведение. Отправку делает браузер — сценарий не нужен. С Select смена отметки формы спрашивает адрес выделения с отмеченными полями (GET), и живой слой ставит ответ в зону формы; без слоя отметка остаётся полем формы (задача Carrel 339).
// Эталон. кадр `components-37`, фрагмент `.tc-post`.
// Содержимое. Скрытые поля.
// Чего нет. Видимых полей и кнопок: кнопка стоит там, где её место, — в полосе, в строке, в меню.
type PostForm struct {
	ID     string
	Action string
	Fields []Hidden
	File   string // the name of a file field: the form a dropped file is sent with
	// Accept is what the file field takes — «.vcf», «.md,.zip,.ics»,
	// «image/*» — and Many lets it take several files at once: a drop
	// sheet that names the form refuses on its own what the field does not
	// take (Empty.Refusals; Carrel's task 265).
	Accept string
	Many   bool
	// Target is the name of the zone the form asks its address for with the
	// live layer, instead of loading the page (Carrel's task 84): a dropped
	// or pasted file goes in place, its answer into the zones (task 88).
	Target string
	// Select is the address of the form's selection: a change of its tick
	// boxes asks that address with the ticked boxes' name=value pairs (GET),
	// for the zone the form asks its own answers for (Carrel's task 339).
	// The server draws what the selection can do — its count, its size, the
	// states of its buttons; the bar of an empty selection is Bar.NoScript.
	Select string
	// Multipart makes the form send multipart without a file field of its
	// own: the answer to a taken name goes with the file the upload's field
	// holds (Carrel's task 218).
	Multipart bool
	// Method "get" makes it a search sent apart from the form around its
	// field (Input.Of): a picker's search in the head of a sheet that is a
	// form of its own (Carrel's task 221). POST when empty.
	Method string
}

// Render prints the form.
func (f PostForm) Render() string { return f.html(nil) }

func (f PostForm) html(m mix) string {
	var s strings.Builder
	s.WriteString(`<form` + class(m, "tc-post") + attr("id", f.ID) + attr("action", f.Action) + ` method="` + method(f.Method) + `"` + attr("enctype", pick(f.File != "" || f.Multipart, "multipart/form-data")) + attr("data-tc-target", f.Target) + attr("data-tc-select", f.Select) + `>`)
	for _, h := range f.Fields {
		s.WriteString(h.html(nil))
	}
	if f.File != "" {
		s.WriteString(`<input type="file"` + attr("name", f.File) + attr("accept", f.Accept) + flag("multiple", f.Many) + ` aria-label="File">`)
	}
	s.WriteString(`</form>`)
	return s.String()
}

// FormFootPart is what a form's foot holds.
type FormFootPart interface {
	part
	formFootPart()
}

func (Button) formFootPart() {}
func (Dim) formFootPart()    {}
func (Push) formFootPart()   {}
func (Span) formFootPart()   {}

// FormFootVariant is the drawn form of a form's foot.
type FormFootVariant int

const (
	FormFootPlain  FormFootVariant = iota
	FormFootFlush                  // no side padding: inside a dialog
	FormFootNoRule                 // no rule above
	FormFootWrap                   // the buttons wrap
)

func (v FormFootVariant) class() string {
	return [...]string{"", "tc-formfoot--padl0-padr0", "tc-formfoot--bordertop-0", "tc-formfoot--wrap"}[v]
}

// FormFoot — tc-formfoot
//
// Роль. Подвал формы: сохранить, отменить и что ещё сделать с формой целиком.
// Вход. FormFoot{Items, Variant}.
// Состояния. plain | flush | no-rule | wrap.
// Инварианты. Главная кнопка — первой; подвал печатает фрагмент своего кадра.
// Поведение. нет: поведение у кнопок.
// Эталон. кадр `s-contacts-5`, фрагмент `.tc-formfoot`.
// Содержимое. Кнопки, прижатая группа, приглушённое пояснение.
// Чего нет. Полей: подвал решает, а не спрашивает.
type FormFoot struct {
	Items   []FormFootPart
	Variant FormFootVariant
}

// Render prints the foot.
func (f FormFoot) Render() string { return f.html(nil) }

func (f FormFoot) html(m mix) string {
	var s strings.Builder
	s.WriteString(`<div` + class(m, "tc-formfoot", f.Variant.class()) + `>`)
	for _, it := range f.Items {
		s.WriteString(it.html(nil))
	}
	s.WriteString(`</div>`)
	return s.String()
}
