// Package fragment compares a widget's output with the fragment of the mockup
// frame it prints. The comparison is static: the same CSS on
// the same tree gives the same picture, so what is compared is what changes
// the picture — tags, classes, text, the values of fields and the data the
// script turns into style — and not accessibility attributes, which a widget
// adds on top of the frame.
package fragment

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Source is the mockup copy, relative to the module root.
const Source = "docs/visual/carrel-ui-mockups.html"

// Ref addresses a block in the mockup: the frame's data-frame, the block's
// class and which occurrence of that block in the frame it is, from 1, in
// document order. An element counts when the class is its block (see Block),
// not when it merely carries the class as a mixin.
//
// A reference record has no N: it stands for the occurrence of its class in
// its frame that prints as its widget does, found by that form (Locate) —
// a stable key, so a block put in before it does not move it, and no record
// holds a number that a frame's edit makes wrong (the owner, 20.11.2026).
// N is a place: a shape's occurrence, a pending form, what a tool redrafts.
type Ref struct {
	Frame string
	Class string
	N     int
}

func (r Ref) String() string {
	if r.N == 0 {
		return fmt.Sprintf("%s .%s", r.Frame, r.Class)
	}
	return fmt.Sprintf("%s .%s #%d", r.Frame, r.Class, r.N)
}

// Mockup is the parsed mockup: its frames by data-frame, in document order.
type Mockup struct {
	Frames     []*Frame
	byID       map[string]*Frame
	pre        map[string]bool // classes whose text keeps its white space
	shapeCache map[string][]Shape
}

// Frame is one .frame: its id and the root of the drawing (the frame without
// its label, which is page chrome).
type Frame struct {
	ID   string
	Node *html.Node
	// Page says the frame is a page without a shell (a route of Р-16 whose
	// drawing's root is a plain tc-root): there, and only there, the root is
	// the block tc-root — the page widget's. Elsewhere tc-root is the box a
	// frame draws in, as a catalog cell is, and never a block.
	Page bool
}

// catalogOnly are frames without a mark that still go to the catalog, not to
// a route (Р-16, docs/development.md): the desktop app's user menu and the tray menu.
var catalogOnly = map[string]bool{"desktop-2": true, "desktop-8": true}

// Route says whether a frame is a route of the demo screens (Р-16): its
// label carries no mark (span.frag: компонент, фрагмент, список, меню,
// кандидат, отложена) and it is not one of the menus kept for the catalog.
func (f *Frame) Route() bool {
	if catalogOnly[f.ID] {
		return false
	}
	for c := f.Node.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && hasClass(c, "frame-label") {
			for s := c.FirstChild; s != nil; s = s.NextSibling {
				if s.Type == html.ElementNode && hasClass(s, "frag") {
					return false
				}
			}
		}
	}
	return true
}

// Deferred says whether a frame belongs to a function approved and put off
// (mark «отложена»): drawn now, built later. Its forms need no reference
// record and its nestings no widget until the function is taken into work.
func (f *Frame) Deferred() bool {
	for c := f.Node.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && hasClass(c, "frame-label") {
			for s := c.FirstChild; s != nil; s = s.NextSibling {
				if s.Type == html.ElementNode && hasClass(s, "frag") && strings.TrimSpace(text(s)) == "отложена" {
					return true
				}
			}
		}
	}
	return false
}

// Built is the mockup without its deferred frames: what the widgets and the
// records must cover now.
func (m *Mockup) Built() *Mockup {
	c := *m
	c.Frames = nil
	for _, f := range m.Frames {
		if !f.Deferred() {
			c.Frames = append(c.Frames, f)
		}
	}
	return &c
}

// blockOf is Block, with a page's root read as the block tc-root.
func (f *Frame) blockOf(n *html.Node) string {
	if f.Page {
		if r, err := f.Root(); err == nil && r == n {
			return "tc-root"
		}
	}
	return Block(n)
}

var (
	loadOnce sync.Once
	loaded   *Mockup
	loadErr  error
)

// Load parses the mockup under the module root once per process.
func Load(root string) (*Mockup, error) {
	loadOnce.Do(func() {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(Source)))
		if err != nil {
			loadErr = err
			return
		}
		loaded, loadErr = Parse(string(data))
	})
	return loaded, loadErr
}

// FindRoot walks up from dir to the directory holding go.mod.
func FindRoot(dir string) (string, error) {
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("fragment: module root not found")
		}
		dir = parent
	}
}

var preRule = regexp.MustCompile(`([^{}]+)\{[^}]*white-space:\s*pre(?:-wrap|-line)?\b`)
var singleClass = regexp.MustCompile(`\.([a-zA-Z0-9_-]+)\s*$`)

// Parse reads the mockup markup.
func Parse(markup string) (*Mockup, error) {
	doc, err := html.Parse(strings.NewReader(markup))
	if err != nil {
		return nil, err
	}
	m := &Mockup{byID: map[string]*Frame{}, pre: map[string]bool{}}
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			if n.DataAtom == atom.Style && hasAttr(n, "data-tc") {
				m.readPre(text(n))
			}
			if id := attr(n, "data-frame"); id != "" && hasClass(n, "frame") {
				f := &Frame{ID: id, Node: n}
				if _, dup := m.byID[id]; dup {
					err = fmt.Errorf("fragment: duplicate data-frame %q", id)
					return
				}
				m.byID[id] = f
				m.Frames = append(m.Frames, f)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	if err != nil {
		return nil, err
	}
	if len(m.Frames) == 0 {
		return nil, errors.New("fragment: no frames")
	}
	for _, f := range m.Frames {
		if r, err := f.Root(); err == nil && f.Route() && hasClass(r, "tc-root") && Block(r) == "" {
			f.Page = true
		}
	}
	return m, nil
}

func (m *Mockup) readPre(css string) {
	for _, g := range preRule.FindAllStringSubmatch(css, -1) {
		for _, sel := range strings.Split(g[1], ",") {
			if c := singleClass.FindStringSubmatch(strings.TrimSpace(sel)); c != nil {
				m.pre[c[1]] = true
			}
		}
	}
}

// Frame returns the frame with this data-frame.
func (m *Mockup) Frame(id string) (*Frame, bool) {
	f, ok := m.byID[id]
	return f, ok
}

// Block returns the element Ref points at.
func (m *Mockup) Block(r Ref) (*html.Node, error) {
	f, ok := m.byID[r.Frame]
	if !ok {
		return nil, fmt.Errorf("fragment: no frame %q", r.Frame)
	}
	if r.N < 1 {
		return nil, fmt.Errorf("fragment: %s: a record has no place of its own — Locate finds it by its form", r)
	}
	found := f.all(r.Class)
	if r.N > len(found) {
		return nil, fmt.Errorf("fragment: %s: the frame has %d .%s", r, len(found), r.Class)
	}
	return found[r.N-1], nil
}

// all returns the elements with class cls inside the drawing, in document order.
// refOf names the node the way Block counts: the n-th element whose block
// is the class (the review of 20.12.2026 — the pair's own count of the
// node's every block class drifted from the numbering).
func (f *Frame) refOf(cls string, n *html.Node) Ref {
	for i, el := range f.all(cls) {
		if el == n {
			return Ref{Frame: f.ID, Class: cls, N: i + 1}
		}
	}
	return Ref{Frame: f.ID, Class: cls}
}

func (f *Frame) all(cls string) []*html.Node {
	var out []*html.Node
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			if hasClass(n, "frame-label") || chrome(n) {
				return
			}
			if hasClass(n, cls) && f.blockOf(n) == cls {
				out = append(out, n)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	for c := f.Node.FirstChild; c != nil; c = c.NextSibling {
		walk(c)
	}
	return out
}

// Node is a normalized element or text.
// sliceHas says whether the list holds the word.
func sliceHas(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

type Node struct {
	Tag      string // "" for text
	Classes  []string
	Attrs    []string // "name=value", sorted; only attributes that change the picture
	Text     string
	Children []*Node
	// Hidden says the element has the hidden attribute: shape does not
	// count it as drawn (Carrel's task 161); fragments do not compare it.
	Hidden bool
}

// compared lists the attributes kept per tag; data-tc-* data is kept on any tag.
var compared = map[string][]string{
	"input":    {"type", "value", "placeholder", "disabled", "checked"},
	"textarea": {"placeholder", "disabled"},
	"button":   {"disabled"},
	"td":       {"colspan", "rowspan"},
	"th":       {"colspan", "rowspan"},
	"svg":      {"viewBox", "width", "height", "stroke", "stroke-width", "fill"},
	"use":      {"href"},
	"img":      {"src", "width", "height"},
}

var dataAttrs = []string{"data-tc-colour", "data-tc-width"}

// Normalize turns an element into the compared form.
func (m *Mockup) Normalize(n *html.Node) *Node {
	return m.norm(n, false)
}

func (m *Mockup) norm(n *html.Node, pre bool) *Node {
	out := &Node{Tag: n.Data}
	for _, c := range strings.Fields(attr(n, "class")) {
		if strings.HasPrefix(c, "mk-") {
			continue // the desktop window's frame is page chrome, not product
		}
		out.Classes = append(out.Classes, c)
		if m.pre[c] {
			pre = true
		}
	}
	sort.Strings(out.Classes)
	if n.DataAtom == atom.Textarea || n.DataAtom == atom.Pre {
		pre = true
	}
	for _, name := range compared[n.Data] {
		if v, ok := attrOK(n, name); ok {
			out.Attrs = append(out.Attrs, name+"="+v)
		}
	}
	for _, name := range dataAttrs {
		if v, ok := attrOK(n, name); ok {
			out.Attrs = append(out.Attrs, name+"="+v)
		}
	}
	sort.Strings(out.Attrs)
	_, out.Hidden = attrOK(n, "hidden")
	for _, c := range children(n) {
		switch c.Type {
		case html.ElementNode:
			out.Children = append(out.Children, m.norm(c, pre))
		case html.TextNode:
			t := c.Data
			if !pre {
				t = squash(t)
			}
			if t == "" {
				continue
			}
			out.Children = append(out.Children, &Node{Text: t})
		}
	}
	return out
}

// Own normalizes a block down to its own elements. A nested element that is
// another block becomes a place: its block name (or "*" when anonymous) and
// the mixins this container puts on it, without its variants, states,
// attributes or insides — those are that block's own forms.
func (m *Mockup) Own(n *html.Node, anonymous bool) *Node {
	return m.own(n, false, true, anonymous)
}

func (m *Mockup) own(n *html.Node, pre, root, anonymous bool) *Node {
	if b := Block(n); b != "" && !root {
		place := &Node{Tag: b}
		if anonymous {
			place.Tag = "*"
		}
		for _, cls := range strings.Fields(attr(n, "class")) {
			if !OwnClass(b, cls) {
				place.Classes = append(place.Classes, cls)
			}
		}
		sort.Strings(place.Classes)
		return place
	}
	out := m.norm(n, pre)
	out.Children = nil
	for _, c := range strings.Fields(attr(n, "class")) {
		if m.pre[c] {
			pre = true
		}
	}
	if n.DataAtom == atom.Textarea || n.DataAtom == atom.Pre {
		pre = true
	}
	for _, c := range children(n) {
		switch c.Type {
		case html.ElementNode:
			place := m.own(c, pre, false, anonymous)
			if len(out.Children) > 0 {
				if prev := out.Children[len(out.Children)-1]; prev.Tag == "*" && place.Tag == "*" {
					// подряд идущие места — одно место: сколько детей в
					// слоте и какие — содержимое, а не форма (mockup.md)
					for _, cl := range place.Classes {
						if !sliceHas(prev.Classes, cl) {
							prev.Classes = append(prev.Classes, cl)
						}
					}
					sort.Strings(prev.Classes)
					continue
				}
			}
			out.Children = append(out.Children, place)
		case html.TextNode:
			t := c.Data
			if !pre {
				t = squash(t)
			}
			if t == "" {
				continue
			}
			out.Children = append(out.Children, &Node{Text: t})
		}
	}
	return out
}

// OwnClass says whether cls belongs to block itself on the block's root: the
// block, its variants --…, and its states is-*, except is-2nd, the rank a bar
// gives its items. Anything else on the root — another block (tc-push,
// tc-grow), another block's element (tc-bar__more, tc-sec__acts), is-2nd —
// is a mixin the container prints.
func OwnClass(block, cls string) bool {
	switch {
	case cls == block, strings.HasPrefix(cls, block+"--"), cls == Base[block]:
		return true
	case block != "tc-line" && block != "tc-stack" &&
		(cls == "tc-line" || cls == "tc-stack" || strings.HasPrefix(cls, "tc-line--") || strings.HasPrefix(cls, "tc-stack--")):
		return true // a named block laid out as a row or a column: its own layout
	case cls == "is-2nd":
		return false
	case strings.HasPrefix(cls, "is-"):
		return true
	}
	return false
}

// WithoutMixins drops the root's mixins: the form the block prints by itself.
func WithoutMixins(block string, n *Node) *Node {
	c := *n
	c.Classes = nil
	for _, cls := range n.Classes {
		if OwnClass(block, cls) {
			c.Classes = append(c.Classes, cls)
		}
	}
	return &c
}

// Fragment parses a widget's output: one element, or several siblings.
func Fragment(markup string) ([]*html.Node, error) {
	ctx := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
	nodes, err := html.ParseFragment(strings.NewReader(markup), ctx)
	if err != nil {
		return nil, err
	}
	var out []*html.Node
	for _, n := range nodes {
		if n.Type == html.ElementNode {
			out = append(out, n)
		} else if n.Type == html.TextNode && strings.TrimSpace(n.Data) != "" {
			return nil, fmt.Errorf("fragment: text %q outside an element", strings.TrimSpace(n.Data))
		}
	}
	return out, nil
}

// Compare checks a widget's markup against the block r stands for (see
// Locate). The root is compared by its block's own classes — the class
// name and the mixins this block puts on it, and its insides are checked by
// its own records. The mixins on the frame's root come from the frame's
// container and are not the widget's to print. The error names the first
// path where the trees part.
func (m *Mockup) Compare(r Ref, rendered string) error {
	_, err := m.Locate(r, rendered)
	return err
}

// Locate returns the place of the block r stands for. With N, it is that
// occurrence, and the widget's markup must be it. Without N — a record — it
// is the first occurrence of the class in the frame that the markup is;
// when none is, the error names the nearest one (the same tree without
// text first, then the fewest differing places) and how they part, so a
// frame's edit is redrafted from where the record stood (record -refresh).
func (m *Mockup) Locate(r Ref, rendered string) (Ref, error) {
	el, got, err := m.printed(r, rendered)
	if err != nil {
		return r, err
	}
	if r.N > 0 {
		block, err := m.Block(r)
		if err != nil {
			return r, err
		}
		if d := m.differs(r.Class, block, el, got); d != "" {
			return r, fmt.Errorf("%s: %s", r, d)
		}
		return r, nil
	}
	f, ok := m.byID[r.Frame]
	if !ok {
		return r, fmt.Errorf("fragment: no frame %q", r.Frame)
	}
	found := f.all(r.Class)
	if len(found) == 0 {
		return r, fmt.Errorf("%s: the frame has no .%s", r, r.Class)
	}
	// The nearest: one whose own tree the markup is and only a nested block
	// parts; else the same tree without text; then the one that shares the
	// most words and places with it; then the fewest differences. Diffs
	// stops at a different number of children, so it alone ties every field
	// that gained a hint (the review of 23.11: «Colour» was redrafted from
	// «On which server»).
	near, nearN, nearRank, nearShared := 0, 0, -1, -1
	shape := Skeleton(got)
	mine := tokens(got)
	for i, b := range found {
		want, have := m.wanted(r.Class, b, got)
		k, rank := 0, 2
		if Diff(want, have) == "" {
			if m.nested(b, el, "") == "" {
				r.N = i + 1
				return r, nil
			}
		} else {
			k, rank = len(Diffs(want, have, 1000)), 0
			if Skeleton(want) == shape {
				rank = 1
			}
		}
		shared := sharedTokens(mine, tokens(want))
		if rank > nearRank || rank == nearRank && (shared > nearShared || shared == nearShared && k < near) {
			near, nearN, nearRank, nearShared = k, i+1, rank, shared
		}
	}
	at := r
	at.N = nearN
	return r, &NotFound{At: at, Diff: m.differs(r.Class, found[nearN-1], el, got)}
}

// differs is where a widget's markup parts from a frame's block: the
// block's own tree first, then each block nested in it by the same rule, in
// turn — a record is the whole fragment, the words and forms of its nested
// blocks included (20.11.2026: compared by place only, 275 records had
// drifted from their frames unseen). "" when the markup is the block.
func (m *Mockup) differs(cls string, block, el *html.Node, got *Node) string {
	if d := Diff(m.wanted(cls, block, got)); d != "" {
		return d
	}
	return m.nested(block, el, "")
}

// nested compares the blocks nested in want and got pairwise, in document
// order — their places are equal, the own trees around them having been
// compared: each by its own tree without the mixins (the container's, and
// compared as its places), then its own nested blocks.
func (m *Mockup) nested(want, got *html.Node, path string) string {
	ws, gs := innerBlocks(want), innerBlocks(got)
	if len(ws) != len(gs) {
		return fmt.Sprintf("%s: the frame nests %d blocks, the widget %d", path, len(ws), len(gs))
	}
	for i, wb := range ws {
		cls := Block(wb)
		at := fmt.Sprintf("%s › .%s[%d]", path, cls, i+1)
		g := WithoutMixins(cls, m.Own(gs[i], false))
		w, g := m.wanted(cls, wb, g)
		if d := Diff(w, g); d != "" {
			return at + ": " + d
		}
		if d := m.nested(wb, gs[i], at); d != "" {
			return d
		}
	}
	return ""
}

// innerBlocks are the blocks nested in n, outermost only, in document
// order: what Own makes places of.
func innerBlocks(n *html.Node) []*html.Node {
	var out []*html.Node
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		for _, c := range children(n) { // the desktop's window frame left out, as Own leaves it
			if c.Type != html.ElementNode {
				continue
			}
			if Block(c) != "" {
				out = append(out, c)
				continue
			}
			walk(c)
		}
	}
	walk(n)
	return out
}

// tokens are a tree's words and its elements by tag and classes, counted:
// what two forms of a block share.
func tokens(n *Node) map[string]int {
	out := map[string]int{}
	var walk func(*Node)
	walk = func(n *Node) {
		if n.Tag == "" {
			out["#"+n.Text]++
			return
		}
		out[n.Tag+"."+strings.Join(n.Classes, ".")]++
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(n)
	return out
}

func sharedTokens(a, b map[string]int) int {
	n := 0
	for k, v := range a {
		n += min(v, b[k])
	}
	return n
}

// NotFound is Locate's error for a record no occurrence prints as: At is
// the nearest occurrence, Diff where they part.
type NotFound struct {
	At   Ref
	Diff string
}

func (e *NotFound) Error() string {
	return fmt.Sprintf("%s .%s: no occurrence prints so; the nearest, #%d: %s", e.At.Frame, e.At.Class, e.At.N, e.Diff)
}

// printed is a widget's markup in the compared form, checked to be one
// element of r's block.
func (m *Mockup) printed(r Ref, rendered string) (*html.Node, *Node, error) {
	nodes, err := Fragment(rendered)
	if err != nil {
		return nil, nil, err
	}
	if len(nodes) != 1 {
		return nil, nil, fmt.Errorf("%s: the widget printed %d top elements, want 1", r, len(nodes))
	}
	if b := Block(nodes[0]); b != r.Class && !(r.Class == "tc-root" && b == "" && hasClass(nodes[0], "tc-root")) {
		return nil, nil, fmt.Errorf("%s: the widget prints block %q, want %q", r, b, r.Class)
	}
	return nodes[0], m.Own(nodes[0], false), nil
}

// wanted is a frame's block in the compared form, and the widget's markup
// as it is compared with it (a summary the frame draws is a button the
// widget prints).
func (m *Mockup) wanted(cls string, block *html.Node, got *Node) (*Node, *Node) {
	want := WithoutMixins(cls, m.Own(block, false))
	if want.Tag == "summary" && got.Tag == "button" {
		got = asSummary(got)
	}
	return want, got
}

// RootState is the classes the block at r has of its own on its root — its
// variants and states (is-on, tc-badge--…), not the container's mixins:
// what a record must keep when it is redrafted.
func (m *Mockup) RootState(r Ref) ([]string, error) {
	b, err := m.Block(r)
	if err != nil {
		return nil, err
	}
	return state(r.Class, m.Own(b, false)), nil
}

// RenderedState is RootState of a widget's markup.
func RenderedState(block, rendered string) ([]string, error) {
	nodes, err := Fragment(rendered)
	if err != nil {
		return nil, err
	}
	if len(nodes) != 1 {
		return nil, fmt.Errorf("the widget printed %d top elements, want 1", len(nodes))
	}
	m := &Mockup{}
	return state(block, m.Own(nodes[0], false)), nil
}

func state(block string, n *Node) []string {
	var out []string
	for _, c := range n.Classes {
		if c != block && OwnClass(block, c) {
			out = append(out, c)
		}
	}
	return out
}

// asSummary is a button as the summary of a closed menu: Drop prints its
// trigger so (a details opens without a script), and the trigger's own record
// is checked there.
func asSummary(n *Node) *Node {
	c := *n
	c.Tag = "summary"
	c.Attrs = nil
	for _, a := range n.Attrs {
		if a != "type=button" {
			c.Attrs = append(c.Attrs, a)
		}
	}
	return &c
}

// Diff returns "" when the trees are equal, else the first difference with
// its path, written as the frame's side (want) against the widget's (got).
func Diff(want, got *Node) string {
	return diff(want, got, label(want))
}

func diff(want, got *Node, path string) string {
	if want.Tag == "" || got.Tag == "" {
		if want.Tag != got.Tag {
			return fmt.Sprintf("%s: frame has %s, widget has %s", path, describe(want), describe(got))
		}
		if want.Text != got.Text {
			return fmt.Sprintf("%s: text %q, widget %q", path, want.Text, got.Text)
		}
		return ""
	}
	if want.Tag != got.Tag {
		return fmt.Sprintf("%s: tag <%s>, widget <%s>", path, want.Tag, got.Tag)
	}
	if a, b := strings.Join(want.Classes, " "), strings.Join(got.Classes, " "); a != b {
		return fmt.Sprintf("%s: class %q, widget %q", path, a, b)
	}
	if a, b := strings.Join(want.Attrs, " "), strings.Join(got.Attrs, " "); a != b {
		return fmt.Sprintf("%s: attributes [%s], widget [%s]", path, a, b)
	}
	n := len(want.Children)
	if len(got.Children) < n {
		n = len(got.Children)
	}
	for i := 0; i < n; i++ {
		p := path + " > " + label(want.Children[i])
		if i > 0 {
			p = fmt.Sprintf("%s > %s[%d]", path, label(want.Children[i]), i+1)
		}
		if d := diff(want.Children[i], got.Children[i], p); d != "" {
			return d
		}
	}
	if len(want.Children) != len(got.Children) {
		if len(want.Children) > n {
			return fmt.Sprintf("%s: frame has %d children, widget %d; first missing: %s", path, len(want.Children), len(got.Children), describe(want.Children[n]))
		}
		return fmt.Sprintf("%s: frame has %d children, widget %d; first extra: %s", path, len(want.Children), len(got.Children), describe(got.Children[n]))
	}
	return ""
}

func label(n *Node) string {
	if n.Tag == "" {
		return "#text"
	}
	if len(n.Classes) == 0 {
		return n.Tag
	}
	return n.Tag + "." + strings.Join(n.Classes, ".")
}

func describe(n *Node) string {
	if n.Tag == "" {
		return fmt.Sprintf("text %q", n.Text)
	}
	return "<" + label(n) + ">"
}

func attr(n *html.Node, name string) string {
	v, _ := attrOK(n, name)
	return v
}

func attrOK(n *html.Node, name string) (string, bool) {
	for _, a := range n.Attr {
		if a.Key == name {
			return a.Val, true
		}
	}
	return "", false
}

func hasAttr(n *html.Node, name string) bool {
	_, ok := attrOK(n, name)
	return ok
}

func hasClass(n *html.Node, cls string) bool {
	for _, c := range strings.Fields(attr(n, "class")) {
		if c == cls {
			return true
		}
	}
	return false
}

// chrome says whether n is the desktop drawing's own: the window's title bar
// or status line, or a notification of the operating system. It is page
// chrome, not product — the system draws it, not the library — and is not
// seen with its contents.
func chrome(n *html.Node) bool {
	if n.Type != html.ElementNode {
		return false
	}
	for _, c := range strings.Fields(attr(n, "class")) {
		if c == "mk-titlebar" || c == "mk-status" || c == "mk-toast" {
			return true
		}
	}
	return false
}

// window says whether n is another element of the desktop drawing (mk-*):
// the window, a notification, the tray menu. It is transparent — its children
// stand in its place — because what it holds is the product's.
func window(n *html.Node) bool {
	if n.Type != html.ElementNode || chrome(n) {
		return false
	}
	for _, c := range strings.Fields(attr(n, "class")) {
		if strings.HasPrefix(c, "mk-") {
			return true
		}
	}
	return false
}

// children lists n's child nodes with the desktop drawing unwrapped — the
// window's children stand in its place — and the window's frame left out.
func children(n *html.Node) []*html.Node {
	var out []*html.Node
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		switch {
		case window(c):
			out = append(out, children(c)...)
		case chrome(c):
		default:
			out = append(out, c)
		}
	}
	return out
}

// squash collapses HTML's white space in a text run to one space and trims
// it. A no-break space is not HTML's white space: it is kept, as the browser
// keeps it, so a record that prints a plain space where the frame holds a
// no-break one differs (s-davloom-1's «server&nbsp;·» broke the line in
// another place on a phone, and the records did not see it).
func squash(t string) string {
	return strings.Join(strings.FieldsFunc(t, func(r rune) bool {
		return r == 0x20 || r == 0x09 || r == 0x0a || r == 0x0c || r == 0x0d
	}), " ")
}

func text(n *html.Node) string {
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.TextNode {
			b.WriteString(c.Data)
		}
	}
	return b.String()
}

// Root returns the root of the frame's drawing: its one element besides the
// label, the tc-root.
func (f *Frame) Root() (*html.Node, error) {
	var out []*html.Node
	for c := f.Node.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && !hasClass(c, "frame-label") {
			out = append(out, c)
		}
	}
	if len(out) != 1 {
		return nil, fmt.Errorf("fragment: frame %s has %d drawings, want 1", f.ID, len(out))
	}
	return out[0], nil
}

// CompareFrame compares a whole frame with a screen printed for it: the
// same tree, classes, compared attributes and text, top to bottom. It says which widget was chosen and in what order, which the check
// of one widget against its fragment does not.
func (m *Mockup) CompareFrame(id, rendered string) error {
	f, ok := m.byID[id]
	if !ok {
		return fmt.Errorf("fragment: no frame %q", id)
	}
	root, err := f.Root()
	if err != nil {
		return err
	}
	nodes, err := Fragment(rendered)
	if err != nil {
		return err
	}
	if len(nodes) != 1 {
		return fmt.Errorf("%s: the screen printed %d top elements, want 1", id, len(nodes))
	}
	if d := Diff(m.Normalize(root), m.Normalize(nodes[0])); d != "" {
		return fmt.Errorf("%s: %s", id, d)
	}
	return nil
}

// Diffs is Diff that goes on past a difference: every differing place, up
// to max. A place whose tag differs is reported and not entered; elsewhere
// the children are compared pairwise.
func Diffs(want, got *Node, max int) []string {
	var out []string
	var walk func(want, got *Node, path string)
	walk = func(want, got *Node, path string) {
		if len(out) >= max {
			return
		}
		if want.Tag == "" || got.Tag == "" || want.Tag != got.Tag {
			if d := diff(want, got, path); d != "" {
				out = append(out, d)
			}
			return
		}
		if a, b := strings.Join(want.Classes, " "), strings.Join(got.Classes, " "); a != b {
			out = append(out, fmt.Sprintf("%s: class %q, widget %q", path, a, b))
		} else if a, b := strings.Join(want.Attrs, " "), strings.Join(got.Attrs, " "); a != b {
			out = append(out, fmt.Sprintf("%s: attributes [%s], widget [%s]", path, a, b))
		}
		n := min(len(want.Children), len(got.Children))
		if len(want.Children) != len(got.Children) {
			d := fmt.Sprintf("%s: frame has %d children, widget %d", path, len(want.Children), len(got.Children))
			if len(want.Children) > n {
				d += "; first missing: " + describe(want.Children[n])
			} else {
				d += "; first extra: " + describe(got.Children[n])
			}
			out = append(out, d)
			return
		}
		for i := 0; i < n; i++ {
			p := fmt.Sprintf("%s > %s[%d]", path, label(want.Children[i]), i+1)
			walk(want.Children[i], got.Children[i], p)
		}
	}
	walk(want, got, label(want))
	return out
}

// FrameDiffs lists up to max differences between a frame and its screen.
func (m *Mockup) FrameDiffs(id, rendered string, max int) ([]string, error) {
	f, ok := m.byID[id]
	if !ok {
		return nil, fmt.Errorf("fragment: no frame %q", id)
	}
	root, err := f.Root()
	if err != nil {
		return nil, err
	}
	nodes, err := Fragment(rendered)
	if err != nil {
		return nil, err
	}
	if len(nodes) != 1 {
		return []string{fmt.Sprintf("the screen printed %d top elements, want 1", len(nodes))}, nil
	}
	return Diffs(m.Normalize(root), m.Normalize(nodes[0]), max), nil
}
