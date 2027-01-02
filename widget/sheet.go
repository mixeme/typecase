package widget

import "strings"

// SheetIconTone is the colour of a sheet's icon: what kind of question the
// sheet asks.
type SheetIconTone int

const (
	SheetIconAccent SheetIconTone = iota // an ordinary task: move, attach, create
	SheetIconDanger                      // a failure or a deletion
	SheetIconInk                         // a grave step that is not a failure: handing over a key
)

func (t SheetIconTone) svg() string {
	return [...]string{
		`<svg width="15" height="15" viewBox="0 0 24 24" stroke-width="1.4" fill="none" stroke-linecap="round" stroke-linejoin="round" class="tc-ico--accent">`,
		`<svg width="15" height="15" viewBox="0 0 24 24" stroke-width="1.6" fill="none" class="tc-ico--danger">`,
		`<svg width="15" height="15" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.4" fill="none">`}[t]
}

// SheetHeadPart is what stands after a sheet's title.
type SheetHeadPart interface {
	part
	sheetHeadPart()
}

func (Dim) sheetHeadPart()          {}
func (Pick) sheetHeadPart()         {}
func (Filter) sheetHeadPart()       {}
func (Button) sheetHeadPart()       {}
func (Close) sheetHeadPart()        {}
func (SheetSubject) sheetHeadPart() {}
func (Tag) sheetHeadPart()          {}
func (Drop) sheetHeadPart()         {}
func (Badge) sheetHeadPart()        {}
func (Crumbs) sheetHeadPart()       {}

// SheetSubject is what a sheet acts on, named in its head: a source's mark
// and the thing's name.
type SheetSubject struct {
	Mark Mark
	Text string
}

func (t SheetSubject) html(mix) string {
	return `<span class="tc-table__file tc-push">` + t.Mark.html(mix{"tc-table__filename"}) +
		`<span class="tc-table__filename tc-table__filename--t12">` + esc(t.Text) + `</span></span>`
}

// SheetPart is what a sheet's body holds.
type SheetPart interface {
	part
	sheetPart()
}

func (Rubric) sheetPart()        {}
func (Tree) sheetPart()          {}
func (Field) sheetPart()         {}
func (Area) sheetPart()          {}
func (Line) sheetPart()          {}
func (Dim) sheetPart()           {}
func (Form) sheetPart()          {}
func (SheetFields) sheetPart()   {}
func (SheetKeys) sheetPart()     {}
func (SheetHint) sheetPart()     {}
func (SheetNote) sheetPart()     {}
func (SheetBlock) sheetPart()    {}
func (SheetChecks) sheetPart()   {}
func (SheetTickRows) sheetPart() {}
func (TickRow) sheetPart()       {}
func (List) sheetPart()          {}
func (Check) sheetPart()         {}
func (SheetFrom) sheetPart()     {}
func (SheetPick) sheetPart()     {}
func (Tally) sheetPart()         {}
func (Fields) sheetPart()        {}
func (Notices) sheetPart()       {}

// SheetFields is a row of fields in a sheet: the first takes the rest of it.
type SheetFields struct {
	Items []Field
}

func (f SheetFields) html(mix) string {
	var s strings.Builder
	s.WriteString(`<div class="tc-line tc-sheet__fields">`)
	for _, it := range f.Items {
		s.WriteString(it.html(nil))
	}
	s.WriteString(`</div>`)
	return s.String()
}

// SheetKey is a line of a table of keys: the keys and what they do.
type SheetKey struct {
	Keys string
	Does string
}

// SheetKeys is a table of keys in a sheet.
type SheetKeys struct {
	Items []SheetKey
}

func (k SheetKeys) html(mix) string {
	var s strings.Builder
	s.WriteString(`<div class="tc-sheet__keys">`)
	for _, it := range k.Items {
		s.WriteString(Kbd{Keys: it.Keys}.html(nil) + `<span class="tc-stack__item">` + esc(it.Does) + `</span>`)
	}
	s.WriteString(`</div>`)
	return s.String()
}

// SheetHint is a line of explanation under a sheet's table of keys.
type SheetHint struct {
	Text string
}

func (h SheetHint) html(mix) string {
	return `<span class="tc-field__hint tc-field__hint--above-normal">` + esc(h.Text) + `</span>`
}

// SheetNote is a muted paragraph of a sheet: what a failure means.
type SheetNote struct {
	Text string
}

func (n SheetNote) html(mix) string {
	return `<span class="tc-dim--muted tc-dim--t11-5 tc-dim--lh1-55 tc-dim--wrap">` + esc(n.Text) + `</span>`
}

// SheetLine is a line of a sheet's list: a name in bold and what happens to
// it.
type SheetLine struct {
	Name string
	Note Dim
}

// SheetBlock is a list under a rubric in a sheet: what points at a thing
// that is about to go.
type SheetBlock struct {
	Title Rubric
	Items []SheetLine
}

func (b SheetBlock) html(mix) string {
	var s strings.Builder
	s.WriteString(`<div class="tc-sheet__block">` + b.Title.html(nil) + `<div class="tc-stack tc-stack--tight tc-line__text">`)
	for _, it := range b.Items {
		s.WriteString(`<span class="tc-stack__item"><b>` + esc(it.Name) + `</b> ` + it.Note.html(nil) + `</span>`)
	}
	s.WriteString(`</div></div>`)
	return s.String()
}

// SheetChecks is a column of checks at the end of a sheet's form.
type SheetChecks struct {
	Items []Check
}

func (c SheetChecks) html(mix) string {
	var s strings.Builder
	s.WriteString(`<div class="tc-stack tc-stack--tight tc-sheet__checks">`)
	for _, it := range c.Items {
		s.WriteString(it.html(nil))
	}
	s.WriteString(`</div>`)
	return s.String()
}

// SheetTickRows is a column of tick rows in a sheet's body: the sources or
// albums the sheet acts on. The run keeps the rail's row gap (3 px) so these
// rows stand at the same step as in the rail (s-agenda-30).
type SheetTickRows struct {
	Items []TickRow
}

func (t SheetTickRows) html(mix) string {
	var s strings.Builder
	s.WriteString(`<div class="tc-sheet__tickrows">`)
	for _, it := range t.Items {
		s.WriteString(it.html(nil))
	}
	s.WriteString(`</div>`)
	return s.String()
}

// SheetFrom says in whose name a letter goes: a label and lines of text.
type SheetFrom struct {
	Label string
	Lines [][]Inline
}

func (f SheetFrom) html(mix) string {
	var s strings.Builder
	s.WriteString(`<div class="tc-line tc-line--normal tc-sheet__from">` + Dim{Parts: []Inline{Text(f.Label)}, Variant: DimFixed}.html(nil) + `<span class="tc-line__item">`)
	for i, l := range f.Lines {
		if i > 0 {
			s.WriteString(`<br>`)
		}
		s.WriteString(inlines(l))
	}
	s.WriteString(`</span></div>`)
	return s.String()
}

// SheetPickRail is what the rail of a sheet's picker holds.
type SheetPickRail interface {
	part
	sheetPickRail()
}

func (Tree) sheetPickRail() {}

// SheetPickList is what the list of a sheet's picker holds.
type SheetPickList interface {
	part
	sheetPickList()
}

func (ListGroup) sheetPickList() {}
func (List) sheetPickList()      {}
func (Crumbs) sheetPickList()    {}
func (Form) sheetPickList()      {}
func (Table) sheetPickList()     {}

// SheetPick is a picker in a sheet: sources on the left, what is in them on
// the right.
type SheetPick struct {
	Rail  []SheetPickRail
	List  []SheetPickList
	Short bool // 196 px high: a picker of folders
}

func (p SheetPick) html(mix) string {
	var s strings.Builder
	s.WriteString(`<div` + class(nil, "tc-line", "tc-sheet__pick", pick(p.Short, "tc-sheet__pick--196")) + `><div class="tc-sheet__pick-rail">`)
	for _, it := range p.Rail {
		s.WriteString(it.html(nil))
	}
	s.WriteString(`</div><div class="tc-sheet__pick-list">`)
	for _, it := range p.List {
		s.WriteString(it.html(nil))
	}
	s.WriteString(`</div></div>`)
	return s.String()
}

// SheetFootPart is what a sheet's foot holds.
type SheetFootPart interface {
	part
	sheetFootPart()
}

func (Button) sheetFootPart() {}
func (Kbd) sheetFootPart()    {}
func (Dim) sheetFootPart()    {}
func (Line) sheetFootPart()   {}

// SheetWidth is the width of a sheet.
type SheetWidth int

const (
	SheetWidth560 SheetWidth = iota
	SheetWidth400
	SheetWidth480
	SheetWidth520
	SheetWidth680
	SheetWidthFull // the width of the page: a phone
	SheetWidth900  // a picker over a screen: a rail and a list (Carrel's task 194)
)

func (w SheetWidth) class() string {
	return [...]string{"", "tc-sheet--w400", "tc-sheet--w480", "tc-sheet--w520", "tc-sheet--w680", "tc-sheet--max100pc-full", "tc-sheet--w900"}[w]
}

// Sheet — tc-sheet
//
// Роль. Лист поверх страницы: быстрая запись, перенос, выбор, подтверждение — одно дело и выход из него.
// Вход. Sheet{Icon, Tone, Title, Head, Body, Flush, Foot, Width, Action, Method, Fields, ID, Target}.
// Состояния. plain | icon | close | danger | pick.
// Инварианты. Заголовок — один, жирным; главная кнопка — первой в подвале, отмена — в конце; ширина — перечисление; лист печатает фрагмент своего кадра.
// Поведение. Esc закрывает лист и возвращает фокус тому, что его открыло; Enter делает главное. Закрытие играет выход листа — вдвое короче входа — и убирает его после выхода (§1 «Движение», задача Carrel 340).
// Эталон. кадр `s-contacts-2`, фрагмент `.tc-sheet`.
// Содержимое. Значок и заголовок, прижатое к концу шапки (пояснение, выбор, фильтр, кнопка, предмет), крестик; тело — поля, дерево, выбор, строки-отметки, таблица клавиш, списки, сообщения и полоса сообщений под шапкой (итог Test only, кадр `s-profile-42`); подвал — кнопки, клавиши, пояснение.
// Чего нет. Второго листа поверх: следующий шаг открывается вместо него.
type Sheet struct {
	Icon  Icon // none: a sheet that only asks
	Tone  SheetIconTone
	Title string
	Head  []SheetHeadPart
	Body  []SheetPart
	Flush bool // the body has no padding: a picker fills it
	Foot  []SheetFootPart
	Width SheetWidth
	// Action makes the sheet a form that sends its fields there, as Form
	// and Doc do (Carrel's task 134): Method is "post" when empty, Fields
	// its hidden fields. ID is what a button outside it names, or what a
	// link's swap puts in its place — on a sheet that is no form too: the
	// file picker's servers (Carrel's task 210).
	Action string
	Method string
	Fields []Hidden
	ID     string
	// Target is the name of the zone the links and forms inside ask their
	// address for with the live layer, instead of loading the page (Carrel's
	// task 84); without the layer they are plain links and forms.
	Target string
}

// Render prints the sheet.
func (h Sheet) Render() string { return h.html(nil) }

func (h Sheet) html(m mix) string {
	var in strings.Builder
	if h.Icon != "" {
		in.WriteString(h.Tone.svg() + h.Icon.use() + `</svg>`)
	}
	in.WriteString(`<b class="tc-sheet__title">` + esc(h.Title) + `</b>`)
	for _, it := range h.Head {
		in.WriteString(it.html(nil))
	}
	in.WriteString(`</div><div` + class(nil, "tc-sheet__body", pick(h.Flush, "tc-sheet__body--pad0")) + `>`)
	for _, it := range h.Body {
		in.WriteString(it.html(nil))
	}
	in.WriteString(`</div>`)
	if len(h.Foot) > 0 {
		in.WriteString(`<div class="tc-sheet__foot">`)
		for _, it := range h.Foot {
			in.WriteString(it.html(nil))
		}
		in.WriteString(`</div>`)
	}
	var s strings.Builder
	tag := "div"
	// A form holds no form: a sheet one of whose parts is a form of its own
	// (the days of a calendar to attach, Carrel's task 194) is printed plain,
	// as a dialog is (the trait of the review of 20.12.2026).
	if h.Action != "" && !anyForm(h.Head) && !anyForm(h.Body) && !anyForm(h.Foot) {
		tag = "form"
		s.WriteString(`<form` + class(m, "tc-sheet", h.Width.class()) + attr("id", h.ID) + attr("action", h.Action) + ` method="` + method(h.Method) + `"` + attr("data-tc-target", h.Target) + ` role="dialog" aria-modal="true"` + attr("aria-label", h.Title) + `>`)
		for _, f := range h.Fields {
			s.WriteString(f.html(nil))
		}
		s.WriteString(`<div class="tc-sheet__head">`)
	} else {
		s.WriteString(`<div` + class(m, "tc-sheet", h.Width.class()) + attr("id", h.ID) + attr("data-tc-target", h.Target) + ` role="dialog" aria-modal="true"` + attr("aria-label", h.Title) + `><div class="tc-sheet__head">`)
	}
	s.WriteString(in.String())
	s.WriteString(`</` + tag + `>`)
	return multipart(s.String())
}

// ScrimPart is what stands on a scrim.
type ScrimPart interface {
	part
	scrimPart()
}

func (Sheet) scrimPart() {}

// ScrimPad is how far from the top a scrim sets its sheet.
type ScrimPad int

const (
	ScrimPadDefault ScrimPad = iota
	ScrimPad26
	ScrimPad38
)

func (p ScrimPad) class() string {
	return [...]string{"", "tc-scrim--padt26", "tc-scrim--padt38"}[p]
}

// Scrim — tc-scrim
//
// Роль. Затемнение страницы под листом: страница видна, но недоступна, пока лист открыт.
// Вход. Scrim{Content, Pad, ID, Closed, Drop, Zone}.
// Состояния. plain | pad.
// Инварианты. На затемнении одно: лист или пустое состояние; отступ сверху — перечисление; затемнение печатает фрагмент своего кадра.
// Поведение. Нажатие на затемнение закрывает лист, как Esc; кнопка с Opens открывает закрытое затемнение на месте; показанный лист закрывает рейл, открытый панелью, и лежит выше него при любом его виде (задача Carrel 307); с Drop файл, втащенный в окно, показывает затемнение, а брошенный встаёт в поле файла формы Drop, как выбранный там (скрытую форму это отправляет), — если поле его берёт; если нет, лист говорит отказ (Empty.Refusals) и остаётся до нажатия или Esc. Закрытие играет выход — подложка и лист уходят вдвое короче входа, и слой убирается после выхода (задача Carrel 340).
// Эталон. кадр `s-contacts-2`, фрагмент `.tc-scrim`.
// Содержимое. Лист.
// Чего нет. Своего содержимого: только то, что на нём стоит. Без сценария закрытое затемнение не открыть: экран тогда открывает лист своим адресом.
type Scrim struct {
	Content ScrimPart
	Pad     ScrimPad
	ID      string // what a button's Opens names
	Closed  bool   // printed closed, for a button to open in place
	// Drop is the ID of the PostForm with a file field a dropped file is sent
	// with: the library's script shows the scrim while a file is dragged over
	// the page and sends the form on the drop.
	Drop string
	// Zone is the name the consumer gives this area of the page: the live
	// layer puts an answer for that name here (Carrel's task 84). The library
	// has no names of its own.
	Zone string
}

// Render prints the scrim.
func (c Scrim) Render() string { return c.html(nil) }

func (c Scrim) html(m mix) string {
	s := `<div` + class(m, "tc-scrim", c.Pad.class()) + attr("id", c.ID) + attr("data-tc-zone", c.Zone) + flag("hidden", c.Closed) + attr("data-tc-drop", c.Drop) + `>`
	if c.Content != nil {
		s += c.Content.html(nil)
	}
	return s + `</div>`
}

// OverlayRailPart is what the rail under an overlay holds.
type OverlayRailPart interface {
	part
	overlayRailPart()
}

func (Nav) overlayRailPart()      {}
func (RailSec) overlayRailPart()  {}
func (RailFoot) overlayRailPart() {}

// OverlayBody is the shell's body under an overlay: the rail and the page,
// dimmed; the side panel is closed while a sheet is open.
type OverlayBody struct {
	Rail   []OverlayRailPart
	Main   Main
	Height ShellHeight
}

func (b OverlayBody) html() string {
	rail := make([]part, len(b.Rail))
	for i, r := range b.Rail {
		rail[i] = r
	}
	return shellBody(rail, RailFull, b.Main, nil, b.Height, "", false)
}

// Overlay — tc-overlay
//
// Роль. Оболочка, над которой открыт лист: тело оболочки под затемнением и лист на нём.
// Вход. Overlay{Top, Body, Scrim}.
// Состояния. plain | top.
// Инварианты. Под затемнением — то же тело оболочки, что и без него; наложение печатает фрагмент своего кадра.
// Поведение. Пока лист открыт, фокус не уходит под затемнение и нажатие туда не доходит: то, что под ним, — inert, и без сценария.
// Эталон. кадр `s-contacts-2`, фрагмент `.tc-overlay`.
// Содержимое. Верхняя полоса (когда она тоже под затемнением), тело оболочки, затемнение с листом.
// Чего нет. Своего вида: вид у затемнения и листа.
type Overlay struct {
	Top   *Top
	Body  OverlayBody
	Scrim Scrim
}

// Render prints the overlay.
func (o Overlay) Render() string { return o.html(nil) }

func (o Overlay) html(m mix) string {
	s := `<div` + class(m, "tc-overlay") + `>`
	if o.Top != nil {
		s += inert(o.Top.html(nil))
	}
	return s + inert(o.Body.html()) + o.Scrim.html(nil) + `</div>`
}

// inert marks what lies under the scrim inert: the browser takes neither the
// focus nor a press there while the sheet is open — on a page drawn with its
// sheet open too, before any script (TestOverlayKeepsFocus; the script's trap
// held the focus only once it was in the sheet). It changes nothing drawn.
func inert(html string) string {
	if i := strings.IndexAny(html, " >"); strings.HasPrefix(html, "<") && i > 0 {
		return html[:i] + " inert" + html[i:]
	}
	return html
}

func (Overlay) shellContent() {}

// Tally is what a button's count counts (Button.Count): one record a line,
// each the conditions on which it is written — separated by spaces, all of
// them hold; «name=value» holds while the form's tick or choice of that name
// has that value, «name» while the field of that name is not empty, and
// alternatives are joined by «|» («to.1|to.2»: it names either address). It
// is not drawn; the library's script counts the records whose conditions
// hold.
type Tally struct {
	Records []string
}

func (t Tally) html(mix) string {
	var s strings.Builder
	s.WriteString(`<template data-tc-tally>`)
	for _, r := range t.Records {
		s.WriteString(`<i` + attr("data-tc-if", r) + `></i>`)
	}
	s.WriteString(`</template>`)
	return s.String()
}
