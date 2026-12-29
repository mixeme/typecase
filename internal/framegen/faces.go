package framegen

import "strconv"

// faceMark is the mark of the collection a material of a face lies in, when
// it has one.
func (g *gen) faceMark(e *El) string {
	if m := e.Kid("tc-mark"); m != nil {
		return "Mark: &" + g.mark(m) + ", "
	}
	return ""
}

// facePart is one material in the face of its kind.
func (g *gen) facePart(e *El) string {
	switch {
	case e.Has("tc-face__chip"):
		body := e.Kid("tc-face__body")
		title := body.Kid("tc-face__title")
		return "w.FaceChip{Avatar: " + g.avatar(e.Kid("tc-avatar")) + ", " + g.faceMark(title) +
			"Title: " + q(title.OwnText()) + ", Detail: " + q(body.Kid("tc-face__detail").OwnText()) + "}"
	case e.Has("tc-face__event"):
		day := e.Kid("tc-face__day")
		body := e.Kid("tc-face__body")
		title := body.Kid("tc-face__title")
		return "w.FaceEvent{Day: " + q(day.Kid("tc-face__daynum").Text()) + ", Month: " + q(day.Kid("tc-face__daymon").Text()) + ", " + g.faceMark(title) +
			"Title: " + q(title.OwnText()) + ", Detail: " + q(body.Kid("tc-face__detail").OwnText()) + "}"
	case e.Has("tc-face__check"):
		title := e.Kid("tc-face__title")
		return "w.FaceCheck{" + g.faceMark(title) + "Title: " + q(title.OwnText()) + ", Detail: " + q(e.Kid("tc-face__detail").OwnText()) + "}"
	case e.Has("tc-face__note"):
		title := e.Kid("tc-face__title")
		return "w.FaceText{" + g.faceMark(title) + "Title: " + q(title.OwnText()) + ", Text: " + q(e.Kid("tc-face__text").Text()) + "}"
	case e.Has("tc-face__thumbs"):
		return "w.FaceThumbs{Items: []w.FaceThumb{" + g.each(e.Els(), g.faceThumb) + "}}"
	case e.Has("tc-face__thumb"):
		return g.faceThumb(e)
	case e.Has("tc-face__letter"):
		from := e.Kid("tc-face__from")
		title := from.Kid("tc-face__title")
		return "w.FaceLetter{" + g.faceMark(title) + "From: " + q(title.OwnText()) + ", Date: " + q(from.Kid("tc-face__detail").OwnText()) +
			", Topic: " + q(e.Kid("tc-face__topic").Text()) + ", Text: " + q(e.Kid("tc-face__text").Text()) + "}"
	}
	stop("face? " + join(e.Cls(), " "))
	return ""
}

func (g *gen) faceThumb(e *El) string {
	if !e.Has("tc-face__thumb") {
		stop("face thumb? " + join(e.Cls(), " "))
	}
	title := e.Kid("tc-face__title")
	s := "w.FaceThumb{Thumb: " + g.thumb(e.Kid("tc-thumb")) + ", " + g.faceMark(title) +
		"Title: " + q(title.OwnText()) + ", Detail: " + q(e.Kid("tc-face__detail").OwnText())
	if e.Has("tc-face__thumb--fill") {
		s += ", Fill: true"
	}
	return s + "}"
}

// faceBlock is tc-face: the materials of one kind, each in the face of its kind.
func (g *gen) faceBlock(e *El) string {
	s := "w.Faces{Items: []w.FacePart{" + g.each(e.Els(), g.facePart) + "}"
	if e.Has("tc-face--people") {
		s += ", People: true"
	}
	return s + "}"
}

// board is tc-board: a card per kind, over the face of that kind.
func (g *gen) board(e *El) string {
	return "w.Board{Cards: []w.BoardCard{" + g.each(e.Els(), g.boardCard) + "}}"
}

func (g *gen) boardCard(e *El) string {
	h := e.Kid("tc-board__head")
	n, err := strconv.Atoi(h.Kid("tc-board__count").Text())
	if err != nil {
		stop("board count: " + h.Kid("tc-board__count").Text())
	}
	f := []string{"Icon: " + icon(svgs(h)[0]), "Title: " + q(h.Kid("tc-board__title").Text()), "Count: " + itoa(n)}
	if a := h.Kid("tc-board__more"); a != nil {
		f = append(f, "More: "+q(a.Text()), "Href: "+q(a.Attr("href")))
	}
	f = append(f, "Face: "+g.faceBlock(e.Kid("tc-face")))
	return "{" + join(f, ", ") + "}"
}

// mosaic is tc-mosaic: a tile per material.
func (g *gen) mosaic(e *El) string {
	return "w.Mosaic{Tiles: []w.MosaicTile{" + g.each(e.Els(), g.mosaicTile) + "}}"
}

func (g *gen) mosaicTile(e *El) string {
	s := "{Kind: " + icon(e.Kid("tc-mosaic__kind")) + ", Face: " + g.faceBlock(e.Kid("tc-face"))
	if e.Has("tc-mosaic__tile--half") {
		s += ", Half: true"
	}
	return s + "}"
}
