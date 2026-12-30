package widget

import "strings"

// ButtonKind is what pressing the button does to the data (the check on a
// button is one: what is left after pressing it).
type ButtonKind int

const (
	ButtonPlain       ButtonKind = iota // an ordinary action, a paper frame
	ButtonPrimary                       // the one primary action of the screen
	ButtonDanger                        // breaks a link, keeps the data
	ButtonDangerSolid                   // destroys a record, a collection, a key
)

func (k ButtonKind) class() string {
	switch k {
	case ButtonPrimary:
		return "is-primary"
	case ButtonDanger:
		return "is-danger"
	case ButtonDangerSolid:
		return "is-danger-solid"
	}
	return ""
}

// ButtonState says whether the button can be pressed.
type ButtonState int

const (
	ButtonReady    ButtonState = iota
	ButtonOff                  // shown in a selection bar but not for this selection
	ButtonDisabled             // cannot be pressed now; Reason says why
	// ButtonWaits waits for its form (Carrel's task 198): while a required
	// field of the form, dialog or sheet around it is empty, it looks
	// disabled and the browser refuses it, naming the field; filled, it is
	// ready — without a script too. Reason says why it waits, in its title;
	// what to choose the screen says above the fields.
	ButtonWaits
)

// ButtonVariant is a drawn variant of the button's box.
type ButtonVariant int

const (
	ButtonDefault     ButtonVariant = iota
	ButtonOnCard                    // pressed-looking, on card colour
	ButtonPadX3                     // icon button in a table row
	ButtonPadX4                     // icon button of a phone header
	ButtonPadX6                     // search button of a phone header
	ButtonPadX8                     // primary icon button of a phone header
	ButtonItalic                    // the italic toggle of an edit bar
	ButtonSelfStart                 // pinned to the top of its row
	ButtonCentred                   // label centred in a wide button
	ButtonCentredFill               // label centred, button fills the row
	ButtonBare                      // no paper frame, the box hugs its icon: the chevron of a rail group's fold toggle, a tree's disclosure marker
)

func (v ButtonVariant) class() string {
	return [...]string{"", "tc-btn--on-card", "tc-btn--padx3", "tc-btn--padx4", "tc-btn--padx6",
		"tc-btn--padx8", "tc-btn--fontstyle-italic", "tc-btn--self-start", "tc-btn--jc-center",
		"tc-btn--jc-center-fill", "tc-btn--bare"}[v]
}

// iconAlone marks the icon of a control that has no text: it stays in the
// middle of its box, while an icon beside text sits 1 px lower, between the
// middles of the capitals and the small letters (owner, 26.11.2026).
const iconAlone = "tc-ico--alone"

// IconBox is the box a leading icon is drawn in when it is not the default.
type IconBox int

const (
	IconBoxDefault IconBox = iota
	IconBox16
	IconBox17
	IconBox19
)

func (b IconBox) class() string {
	return [...]string{"", "tc-ico--sq16", "tc-ico--sq17", "tc-ico--sq19"}[b]
}

// Button — tc-btn
//
// Роль. Действие одним нажатием: подпись, значок или оба, со стрелкой, если нажатие раскрывает список.
// Вход. Button{Label, Icon, IconBox, Bold, Folds, Folded, Aside, After, Tick, Menu, Kind, Small, Variant, State, Reason, Focus, Title, Submit, Href, Form, To, Name, Value, Adds, Opens, SaveAs, SaveFrom, Copy, CopyFrom, Copied, Count, CountOne, Swap, File, NoScript, Removes, Place, Secondary, Tertiary, Side, Closes, Target, Plain, Pick, Key, ScriptOnly, Busy, Marks, Focuses}.
// Состояния. normal | icon | primary | danger | danger-solid | small | menu | folds | folded | variant | off | disabled | wait | focus | with-content | tertiary | link | link-off | post.
// Инварианты. Род, состояние и вариант — перечисления: главную тревожную кнопку, недоступную и выключенную сразу, не собрать; у кнопки без подписи есть доступное имя; кнопка печатает фрагмент своего кадра.
// Поведение. Нажатие — действие потребителя; кнопка со стрелкой (Menu) открывает свой список через узел меню, а не сама; клавиша (Key) нажимает кнопку, тревожная клавиши не несёт. Кнопка отправки спрашивает зону, которую назвала сама (Target), затем ту, что назвала её форма; Plain — обычная отправка, что бы ни называли форма и контейнер вокруг (задача Carrel 341). С Pick кнопка отмечает все флажки формы, которую называет (Form), или снимает отметки и спрашивает адрес выделения заново; форму она не отправляет (задача Carrel 339).
// Эталон. кадр `components-9`, фрагмент `.tc-btn`; формы — в таблице эталонов.
// Содержимое. Значок, подпись (жирная или уходящая при сужении), моноширинный хвост с текстом после, отметка перед подписью, стрелка.
// Чего нет. Своего цвета и своих отступов: кнопка-ссылка и кнопка отправки выглядят как любая другая; причину недоступности кнопка показывает подсказкой, а строкой под рядом — её контейнер.
type Button struct {
	Label   string
	Icon    Icon
	IconBox IconBox
	Bold    bool   // the label is set bold (the B toggle of an edit bar)
	Folds   bool   // the label goes when the bar is narrow; the icon stays
	Folded  bool   // the rail group's fold toggle in its folded state: the chevron turns right
	Aside   *Mono  // a monospaced tail after the label: ".ics", a count
	After   string // text after the tail
	Tick    *Tick  // a tick before the label
	Menu    bool   // the button opens a list: the arrow is drawn
	Kind    ButtonKind
	Small   bool
	Variant ButtonVariant
	State   ButtonState
	Reason  string // why the button is disabled or off
	Focus   bool   // the drawn keyboard focus of the mockup's states
	Title   string // the accessible name when there is no label
	Submit  bool   // submits its form
	// Href makes the button a link: pressing it goes to the address (GET).
	// Disabled, the link has no address.
	Href string
	// Form is the ID of a PostForm the button submits from wherever it
	// stands; the button is a submit button then.
	Form string
	// To is the address this submit button sends its form to instead of the
	// form's own (formaction): «Send invitation» next to «Create link».
	To string
	// Name and Value are the pair a submit button adds to what is sent: which
	// action was pressed.
	Name  string
	Value string
	// Adds is the ID of the Template this button adds a row of, in place,
	// with the library's script; without it the button submits (Name/Value)
	// and the server answers with one more row.
	Adds  string
	Opens string // the ID of the sheet (Scrim) the button opens in place
	// SaveAs is the name of the file the button saves the text of the
	// element SaveFrom names into, with the library's script (Carrel's task
	// 94: a secret shown once has no address to download from). Without a
	// script the button is not shown: Copy and selecting the text remain.
	SaveAs   string
	SaveFrom string
	// Copy is the text the button puts on the clipboard, CopyFrom the ID of
	// the element whose text it puts there, with the library's script
	// (Carrel's task 118). Without a script a button is not shown — the text
	// is selected by hand; one with Href stays a link to the page that shows
	// the text.
	Copy     string
	CopyFrom string
	// Copied is what the button says for a moment after it has copied
	// («Copied»). Its right edge stays where it is and the button grows or
	// shrinks to the left, so the buttons after it do not move.
	Copied string
	// Count is what the button says with the number of the records of its
	// form's Tally whose conditions hold — «{n}» is the number; CountOne is
	// what it says for one («Rewrite 1 record»). The library's script says it
	// again whenever a choice of the form changes, and turns the button off
	// at none; without a script the label stays as printed (the owner's
	// decision of 14.10).
	Count    string
	CountOne string
	// Swap, with Href, names the elements (IDs, separated by spaces) the
	// library's live layer takes from the page at Href and puts in place of
	// the same ones here — no reload; without the layer the link goes there
	// (Source, the width of a note's text; Carrel's task 104).
	Swap string
	// Removes takes away the row it stands in, with the library's script:
	// the row of a picked file, before Save (FileField.Row) — the button
	// sends nothing; or the row of a repeated field in a FieldSet, the fields
	// before it — they are emptied and hidden in place, under their names
	// (Carrel's task 86). Without a script the second one submits (Submit,
	// Name, Value) and the server answers without the row.
	Removes bool
	// File makes the button a label that picks a file for a PostForm
	// (Carrel's task 109): the browser opens the choice without a script.
	File *FileField
	// NoScript shows the button only on a page without a script: the
	// «Upload» that sends a picked file there (Carrel's tasks 109, 90).
	NoScript bool
	// ScriptOnly shows the button only on a page with a script: what it does
	// needs one, and without it a message says so (Msg.NoScript; Carrel's
	// task 90).
	ScriptOnly bool
	Place      Place
	// Secondary is the first to go under «⋯» when its bar narrows.
	Secondary bool
	// Tertiary goes under «⋯» on a phone, after the secondary ones.
	Tertiary bool
	// Side shows or hides a document's side column (DocLayout): where the
	// column stands under the text — on a phone — there is no side to hide
	// it from, and the button is not there (Carrel's task 297).
	Side bool
	// Closes makes the button close the sheet or panel it stands in, with
	// the library's script and without a request: a sheet's Cancel. Without a
	// script it is what it is besides — a link back (Href) or a button.
	Closes bool
	// Target is the name of the zone the button asks its address for with
	// the live layer, instead of loading the page (Carrel's task 84);
	// without the layer it is a plain link or form.
	Target string
	// Plain makes the button say that there is no zone to ask for: a link
	// is left to the browser, a send goes the plain way, whatever its form
	// and the container around it name (Carrel's task 341). A button that
	// is a link says so already when it names no Target; a button that
	// sends says nothing, and asks what its form asks.
	Plain bool
	// Pick makes the button tick the boxes of the form it names (Form) and
	// ask for the selection again: "all" ticks every one, "none" unticks
	// them (Carrel's task 339). With Pick the button does not send the form.
	Pick string
	// Key is the key that presses the button, with the library's script
	// (Carrel's task 87): «n», «?», «Ctrl+S», «Ctrl+Enter». A letter or a sign
	// does nothing while the cursor is in a field; a chord with Ctrl works
	// there too, for a button of that field's form only. A button that
	// destroys (ButtonDanger, ButtonDangerSolid) takes no key: it is not
	// printed.
	Key string
	// Busy is what a submit button says while its form is being sent: with
	// the library's script the button takes these words and is off until
	// the answer, so that a second press does not send twice — «Sending…»
	// on a letter's Send (Carrel's task 242).
	Busy string
	// Marks makes the button mark the text of its edit with Markdown, with
	// the library's script (Carrel's task 286): around the selection (bold,
	// italic, a link) or at the start of its lines (a heading, a list, a
	// tick box); pressed again on marked text, the marks come off. The edit is
	// the form its bar's Save names (Docbar), its text the form's body field.
	Marks TextMark
	// Focuses makes the button an edit's Focus, with the library's script
	// (Carrel's task 286): pressed, the page stands without its rail and the
	// record's column (s-notes-4); pressed again, or Esc, brings them back.
	Focuses bool
}

// TextMark is the Markdown a button of an edit bar puts on the text.
type TextMark string

const (
	MarkBold    TextMark = "bold"    // **…**
	MarkItalic  TextMark = "italic"  // *…*
	MarkLink    TextMark = "link"    // […](…)
	MarkHeading TextMark = "heading" // «## » at the line's start
	MarkList    TextMark = "list"    // «- »
	MarkTick    TextMark = "tick"    // «- [ ] »: a line with a tick box
)

// Render prints the button.
func (b Button) Render() string { return b.html(nil) }

func (b Button) html(m mix) string {
	var s strings.Builder
	typ := "button"
	if b.Submit {
		typ = "submit"
	}
	title := b.Title
	if title == "" && b.State != ButtonReady {
		title = b.Reason
	}
	state := ""
	if b.State == ButtonOff {
		state = "is-off"
	}
	if b.State == ButtonWaits {
		state = "is-wait"
	}
	tag := "button"
	cls := class(m, "tc-btn", b.Kind.class(), is("sm", b.Small), is("folded", b.Folded), state, is("focus", b.Focus), b.Variant.class(), b.Place.class(), rank(b.Secondary), rank3(b.Tertiary), pick(b.Side, "tc-btn--side"), pick(b.ScriptOnly, "tc-js"), pick(b.NoScript, "tc-nojs"))
	common := attr("title", title) + attr("aria-label", pick(b.Label == "", b.Title)) + attr("data-tc-open", b.Opens) +
		attr("data-tc-key", pick(b.Kind != ButtonDanger && b.Kind != ButtonDangerSolid, b.Key)) + attr("data-tc-busy", b.Busy)
	copies := attr("data-tc-copy", b.Copy) + attr("data-tc-copy-from", b.CopyFrom) + attr("data-tc-copied", b.Copied) +
		attr("data-tc-count", b.Count) + attr("data-tc-count-1", b.CountOne)
	if b.File != nil {
		tag = "label"
		s.WriteString(`<label` + cls + common + flag("aria-disabled", b.State == ButtonDisabled) + `>`)
	} else if b.Href != "" {
		tag = "a"
		if b.State == ButtonDisabled {
			s.WriteString(`<a` + cls + common + ` aria-disabled="true">`)
		} else {
			// A link button always says what it asks for: none of its own,
			// unless Target names a zone.
			zone := attr("data-tc-target", b.Target)
			if b.Plain {
				zone = ` data-tc-target=""`
			}
			s.WriteString(`<a` + cls + attr("href", b.Href) + attr("data-tc-swap", b.Swap) + zone + flag("data-tc-close", b.Closes) + copies + common + `>`)
		}
	} else {
		if b.Form != "" && b.Pick == "" {
			typ = "submit"
		}
		s.WriteString(`<button` + cls + ` type="` + typ + `"` + zoneAttr(b.Target, b.Plain) + attr("data-tc-pick", b.Pick) + flag("data-tc-close", b.Closes) + attr("form", b.Form) + attr("formaction", b.To) + attr("name", b.Name) + attr("value", b.Value) + attr("data-tc-add", b.Adds) + flag("data-tc-remove", b.Removes) +
			attr("data-tc-save", b.SaveAs) + attr("data-tc-save-from", b.SaveFrom) + attr("data-tc-marks", string(b.Marks)) + flag("data-tc-focus-mode", b.Focuses) + copies + common + flag("disabled", b.State == ButtonDisabled) + `>`)
	}
	if b.Tick != nil {
		s.WriteString(b.Tick.html(nil))
	}
	if b.Icon != "" {
		s.WriteString(`<svg viewBox="0 0 24 24"` + class(nil, b.IconBox.class(), pick(b.Label == "" && b.Tick == nil, iconAlone)) + `>` + b.Icon.use() + `</svg>`)
	}
	switch {
	case b.Label == "":
	case b.Folds:
		s.WriteString(`<span class="tc-btn__label">` + esc(b.Label) + `</span>`)
	case b.Bold:
		s.WriteString(`<b>` + esc(b.Label) + `</b>`)
	default:
		s.WriteString(esc(b.Label))
	}
	if b.Aside != nil {
		s.WriteString(b.Aside.html(nil))
	}
	if b.After != "" {
		s.WriteString(esc(b.After))
	}
	if b.Menu {
		s.WriteString(`<svg viewBox="0 0 24 24">` + Icon("chev").use() + `</svg>`)
	}
	if b.File != nil {
		file := b.File
		if file != nil && b.State == ButtonDisabled {
			off := *file
			off.Disabled = true
			file = &off
		}
		s.WriteString(file.input())
	}
	s.WriteString(`</` + tag + `>`)
	return s.String()
}

// Close — tc-close
//
// Роль. Крестик, который закрывает панель, лист или сообщение.
// Вход. Close{Label, Place, Href}.
// Состояния. нет.
// Инварианты. У крестика всегда есть доступное имя — что он закрывает; крестик печатает фрагмент своего кадра.
// Поведение. Закрывает свой слой; Esc делает то же, фокус возвращается на вызвавший контрол.
// Эталон. кадр `components-33`, фрагмент `.tc-close`.
// Содержимое. Значок крестика, больше ничего.
// Чего нет. Подписи: крестик без слов, имя — в подсказке.
type Close struct {
	Label string // what it closes: "Close the panel"
	Place Place
	// Href makes the cross a link: "#" closes a sheet opened by its address,
	// without scripts.
	Href string
}

// Render prints the close button.
func (c Close) Render() string { return c.html(nil) }

func (c Close) html(m mix) string {
	if c.Href != "" {
		return `<a` + class(m, "tc-btn", "tc-close", c.Place.class()) + attr("href", c.Href) + attr("title", c.Label) + attr("aria-label", c.Label) + `><svg viewBox="0 0 24 24"` + class(nil, iconAlone) + `>` +
			Icon("close").use() + `</svg></a>`
	}
	return `<button` + class(m, "tc-btn", "tc-close", c.Place.class()) + attr("title", c.Label) + attr("aria-label", c.Label) + ` type="button"><svg viewBox="0 0 24 24"` + class(nil, iconAlone) + `>` +
		Icon("close").use() + `</svg></button>`
}
