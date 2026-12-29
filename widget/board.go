package widget

import (
	"strconv"
	"strings"
)

// BoardCard is a card of a board: one kind of material — its icon, name and
// count — over the face of that kind, with a link to the rest when the face
// shows only the latest.
type BoardCard struct {
	Icon  Icon
	Title string
	Count int
	More  string // «Show all»: the rest of the kind, when there is more than the face shows
	Href  string // where More goes
	Face  Faces
}

func (c BoardCard) html() string {
	s := `<div class="tc-board__card"><div class="tc-board__head"><svg viewBox="0 0 24 24">` + c.Icon.use() +
		`</svg><span class="tc-board__title">` + esc(c.Title) + `</span><span class="tc-board__count">` + strconv.Itoa(c.Count) + `</span>`
	if c.More != "" {
		s += `<a class="tc-board__more"` + attr("href", c.Href) + `>` + esc(c.More) + `</a>`
	}
	return s + `</div>` + c.Face.html(nil) + `</div>`
}

// Board — tc-board
//
// Роль. Доска: состав темы по родам — карточка рода с его лицом.
// Вход. Board{Cards}.
// Состояния. нет.
// Инварианты. В доске только карточки; доска печатает фрагмент своего кадра.
// Поведение. нет.
// Эталон. кадр `s-album-1`, фрагмент `.tc-board`.
// Содержимое. Карточки: значок рода, название, число, ссылка «Show all» и лицо рода.
// Чего нет. Своего порядка: карточки стоят в том порядке, в каком пришли.
type Board struct {
	Cards []BoardCard
}

// Render prints the board.
func (b Board) Render() string { return b.html(nil) }

func (b Board) html(m mix) string {
	var s strings.Builder
	s.WriteString(`<div` + class(m, "tc-board") + `>`)
	for _, c := range b.Cards {
		s.WriteString(c.html())
	}
	s.WriteString(`</div>`)
	return s.String()
}

func (Board) mainPart() {}

// FacePart is what a face holds: one material in the face of its kind.
type FacePart interface {
	part
	facePart()
}

// faceTitle is the name line of a face: the mark of the collection the
// material lies in, then the name. The tag follows the drawing of the kind.
func faceTitle(tag string, mark *Mark, text string) string {
	s := `<` + tag + ` class="tc-face__title">`
	if mark != nil {
		s += mark.html(nil)
	}
	return s + esc(text) + `</` + tag + `>`
}

// faceDetail is what stands under the name of a face, or beside it.
func faceDetail(tag, text string) string {
	return `<` + tag + ` class="tc-face__detail">` + esc(text) + `</` + tag + `>`
}

// FaceChip is the face of a person: an avatar, the name with the mark of
// the collection it lies in, and what stands under the name.
type FaceChip struct {
	Avatar Avatar
	Mark   *Mark
	Title  string
	Detail string
}

func (FaceChip) facePart() {}

func (c FaceChip) html(m mix) string {
	return `<div class="tc-face__chip">` + c.Avatar.html(nil) + `<div class="tc-face__body">` +
		faceTitle("div", c.Mark, c.Title) + faceDetail("div", c.Detail) + `</div></div>`
}

// FaceEvent is the face of an event: a badge of its day, then the name and
// what stands under it.
type FaceEvent struct {
	Day    string // "15"
	Month  string // "Aug"
	Mark   *Mark
	Title  string
	Detail string
}

func (FaceEvent) facePart() {}

func (e FaceEvent) html(m mix) string {
	return `<div class="tc-face__event"><span class="tc-face__day"><span class="tc-face__daynum">` + esc(e.Day) +
		`</span><span class="tc-face__daymon">` + esc(e.Month) + `</span></span><div class="tc-face__body">` +
		faceTitle("div", e.Mark, e.Title) + faceDetail("div", e.Detail) + `</div></div>`
}

// FaceCheck is the face of a to-do: its box, the name, and what stands at
// the end of the line.
type FaceCheck struct {
	Mark   *Mark
	Title  string
	Detail string
}

func (FaceCheck) facePart() {}

func (c FaceCheck) html(m mix) string {
	return `<div class="tc-face__check"><span class="tc-face__box"></span>` +
		faceTitle("span", c.Mark, c.Title) + faceDetail("span", c.Detail) + `</div>`
}

// FaceText is the face of a written piece: its name, then its text.
type FaceText struct {
	Mark  *Mark
	Title string
	Text  string
}

func (FaceText) facePart() {}

func (t FaceText) html(m mix) string {
	return `<div class="tc-face__note">` + faceTitle("div", t.Mark, t.Title) +
		`<div class="tc-face__text">` + esc(t.Text) + `</div></div>`
}

// FaceThumb is the face of a thing kept as a file: its thumbnail, name and
// what stands under the name.
type FaceThumb struct {
	Thumb  Thumb
	Mark   *Mark
	Title  string
	Detail string
	Fill   bool // the thumbnail takes the whole tile: a picture of its own
}

func (FaceThumb) facePart() {}

func (t FaceThumb) html(m mix) string {
	return `<div` + class(nil, "tc-face__thumb", pick(t.Fill, "tc-face__thumb--fill")) + `>` + t.Thumb.html(nil) +
		faceTitle("span", t.Mark, t.Title) + faceDetail("span", t.Detail) + `</div>`
}

// FaceThumbs is a row of such faces.
type FaceThumbs struct {
	Items []FaceThumb
}

func (FaceThumbs) facePart() {}

func (t FaceThumbs) html(m mix) string {
	var s strings.Builder
	s.WriteString(`<div class="tc-face__thumbs">`)
	for _, it := range t.Items {
		s.WriteString(it.html(nil))
	}
	s.WriteString(`</div>`)
	return s.String()
}

// FaceLetter is the face of a letter: who wrote it and when, its subject and
// the beginning of its text.
type FaceLetter struct {
	Mark  *Mark
	From  string
	Date  string
	Topic string
	Text  string
}

func (FaceLetter) facePart() {}

func (l FaceLetter) html(m mix) string {
	return `<div class="tc-face__letter"><div class="tc-face__from">` + faceTitle("span", l.Mark, l.From) +
		faceDetail("span", l.Date) + `</div><div class="tc-face__topic">` + esc(l.Topic) +
		`</div><div class="tc-face__text">` + esc(l.Text) + `</div></div>`
}

// Faces — tc-face
//
// Роль. Лица рода: материалы одного рода, каждый в лице своего рода — человек, событие, задача, заметка, файл, письмо.
// Вход. Faces{Items, People}.
// Состояния. chip | event | check | text | thumbs | letter | thumb | people.
// Инварианты. Лицо держит только лица рода; лицо печатает фрагмент своего кадра.
// Поведение. нет.
// Эталон. кадр `s-album-1`, фрагмент `.tc-face`.
// Содержимое. Лица: аватар, метка коллекции, имя, подробности, день, текст, миниатюра.
// Чего нет. Выравнивания родов: у каждого рода своё лицо, и лицо рода одно на все виды.
type Faces struct {
	Items  []FacePart
	People bool // the chips stand in a row, not a column
}

// Render prints the faces.
func (f Faces) Render() string { return f.html(nil) }

func (f Faces) html(m mix) string {
	var s strings.Builder
	s.WriteString(`<div` + class(m, "tc-face", pick(f.People, "tc-face--people")) + `>`)
	for _, it := range f.Items {
		s.WriteString(it.html(nil))
	}
	s.WriteString(`</div>`)
	return s.String()
}

// MosaicTile is a tile of a mosaic: the icon of the kind of the material in
// the corner, and its face.
type MosaicTile struct {
	Kind Icon
	Half bool // a tile without a large preview stands at half width, beside the next one
	Face Faces
}

func (t MosaicTile) html() string {
	return `<div` + class(nil, "tc-mosaic__tile", pick(t.Half, "tc-mosaic__tile--half")) +
		`><svg class="tc-mosaic__kind" viewBox="0 0 24 24">` + t.Kind.use() + `</svg>` + t.Face.html(nil) + `</div>`
}

// Mosaic — tc-mosaic
//
// Роль. Мозаика: каждый материал своей плиткой с лицом рода и значком рода в углу.
// Вход. Mosaic{Tiles}.
// Состояния. нет.
// Инварианты. В мозаике только плитки; мозаика печатает фрагмент своего кадра.
// Поведение. нет.
// Эталон. кадр `s-album-2`, фрагмент `.tc-mosaic`.
// Содержимое. Плитки: значок рода и лицо; плитка без крупного превью — вполшины.
// Чего нет. Строк: ритм задаёт форма вещи, а не строка.
type Mosaic struct {
	Tiles []MosaicTile
}

// Render prints the mosaic.
func (o Mosaic) Render() string { return o.html(nil) }

func (o Mosaic) html(m mix) string {
	var s strings.Builder
	s.WriteString(`<div` + class(m, "tc-mosaic") + `>`)
	for _, t := range o.Tiles {
		s.WriteString(t.html())
	}
	s.WriteString(`</div>`)
	return s.String()
}

func (Mosaic) mainPart() {}
