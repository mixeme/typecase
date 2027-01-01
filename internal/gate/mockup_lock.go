package gate

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

func checkMockupFrameNamedClass(html string) error {
	var errs []string
	_ = forEachMockupFrame(html, func(id, outer string) error {
		walkMockupFrameNodes(outer, func(n *htmlNode) {
			if len(n.class) > 0 || mockupClasslessOK(n) {
				return
			}
			errs = append(errs, fmt.Sprintf("%s: <%s> has no class", id, n.tag))
		})
		return nil
	})
	return mockupLintErrs("frame-named-class", errs, 8)
}

func mockupClasslessOK(n *htmlNode) bool {
	if n.tag == "svg" || ancestorHasTag(n, "svg") {
		return true
	}
	switch n.tag {
	case "b", "strong", "em", "i", "br",
		"thead", "tbody", "tfoot", "tr", "th", "td",
		"dt", "dd", "li", "option", "label":
		return true
	case "template":
		// The row a button «Add …» adds: not drawn.
		return true
	case "input":
		// A hidden field of a form is data, not a drawn element: CSRF, a
		// version; a file field is the form's that a dropped file goes with.
		return n.attrs["type"] == "hidden" || n.attrs["type"] == "file"
	}
	return false
}

func checkMockupDataAttrs(html string) error {
	product, page, err := mockupSplitCSS(html)
	if err != nil {
		return err
	}
	_ = product
	haveColour := map[string]bool{}
	haveWidth := map[string]bool{}
	for _, m := range mockupDataAttrRuleRe.FindAllStringSubmatch(page, -1) {
		switch m[1] {
		case "colour":
			haveColour[m[2]] = true
		case "width":
			haveWidth[m[2]] = true
		}
	}
	var errs []string
	seenC, seenW := map[string]bool{}, map[string]bool{}
	_ = forEachMockupFrame(html, func(id, outer string) error {
		walkMockupFrameNodes(outer, func(n *htmlNode) {
			if n.attrs == nil {
				return
			}
			if v := n.attrs["data-tc-colour"]; v != "" && !seenC[v] {
				seenC[v] = true
				if !haveColour[v] {
					errs = append(errs, "data-tc-colour="+v+" has no page rule")
				}
			}
			if v := n.attrs["data-tc-width"]; v != "" && !seenW[v] {
				seenW[v] = true
				if !haveWidth[v] {
					errs = append(errs, "data-tc-width="+v+" has no page rule")
				}
			}
		})
		return nil
	})
	return mockupLintErrs("data-attrs", errs, 8)
}

func checkMockupSelfContained(html string) error {
	var errs []string
	forEachHTMLStartTag(html, func(name string, attrs map[string]string) {
		switch name {
		case "script":
			errs = append(errs, "<script>")
		case "link":
			errs = append(errs, "<link>")
		}
	})
	css := ""
	sheets, err := mockupStyleSheets(html)
	if err != nil {
		return err
	}
	for _, s := range sheets {
		css += s.css
	}
	for _, m := range mockupCSSURLRe.FindAllStringSubmatch(css, -1) {
		u := m[1]
		if u == "" {
			u = m[2]
		}
		if u == "" {
			u = m[3]
		}
		u = strings.TrimSpace(u)
		if !mockupLocalURL(u) {
			errs = append(errs, "url("+u+") outside mockup dir")
		}
	}
	return mockupLintErrs("self-contained", errs, 8)
}

func mockupLocalURL(u string) bool {
	if u == "" || strings.Contains(u, "://") || strings.HasPrefix(u, "/") || strings.HasPrefix(u, "data:") {
		return false
	}
	if strings.Contains(u, "..") {
		return false
	}
	u = strings.TrimPrefix(u, "./")
	return strings.HasPrefix(u, "fonts/")
}

// mockupNamesWithoutRule reads the names a sheet declares as named but not
// styled, from "/* names-without-rule: a b c */" comments.
//
// A widget prints a class for the structure it builds whether or not the
// mockup gives that class a look. Writing ".tc-line__item{}" to satisfy
// classes-defined puts a rule with no declarations into the product CSS, and
// the library carries it on; saying the name out loud instead keeps the
// stylesheet free of rules that do nothing.
func mockupNamesWithoutRule(css string) map[string]bool {
	out := map[string]bool{}
	for _, m := range mockupNamesRe.FindAllStringSubmatch(css, -1) {
		for _, f := range strings.Fields(strings.NewReplacer(",", " ", ".", " ").Replace(m[1])) {
			if f == "" || strings.HasPrefix(f, "—") {
				break
			}
			out[f] = true
		}
	}
	return out
}

var mockupNamesRe = regexp.MustCompile(`(?s)/\*\s*names-without-rule:(.*?)\*/`)

func checkMockupClassesDefined(html string) error {
	product, page, err := mockupSplitCSS(html)
	if err != nil {
		return err
	}
	inProduct := cssClassNames(product)
	for n := range mockupNamesWithoutRule(product) {
		inProduct[n] = true
	}
	inPage := cssClassNames(page)
	for n := range mockupNamesWithoutRule(page) {
		inPage[n] = true
	}
	var errs []string
	seen := map[string]bool{}
	_ = forEachMockupFrame(html, func(id, outer string) error {
		walkMockupFrameNodes(outer, func(n *htmlNode) {
			for _, c := range n.class {
				if seen[c] {
					continue
				}
				seen[c] = true
				switch {
				case strings.HasPrefix(c, "tc-"):
					if !inProduct[c] {
						errs = append(errs, c+" used in frames, not in data-tc")
					}
				case strings.HasPrefix(c, "is-"):
					if !inProduct[c] && !inPage[c] {
						errs = append(errs, c+" used in frames, not defined")
					}
				case strings.HasPrefix(c, "mk-") || mockupPageClass[c]:
					if !inPage[c] {
						errs = append(errs, c+" used in frames, not in page style")
					}
				default:
					errs = append(errs, c+" used in frames, not defined")
				}
			}
		})
		return nil
	})
	return mockupLintErrs("classes-defined", errs, 8)
}

// checkMockupEmptyRules keeps rules with no declarations out of both sheets and
// keeps the names-without-rule list honest.
//
// Х-4: rules such as ".tc-line__item{}" were written to satisfy
// classes-defined. They say nothing, they pass dead-rules because the selector
// matches, and the library would carry them into its own CSS. A name that has
// no look is declared in a comment instead, and every declared name has to be
// on a node — otherwise the list outlives the markup.
func checkMockupEmptyRules(html string) error {
	product, page, err := mockupSplitCSS(html)
	if err != nil {
		return err
	}
	var errs []string
	for _, sheet := range []struct {
		name string
		css  string
	}{{"data-tc", product}, {"page", page}} {
		for _, r := range parseCSSRulesDeep(sheet.css) {
			if strings.TrimSpace(r.Body) == "" {
				errs = append(errs, fmt.Sprintf("%s: %s has no declarations", sheet.name, compactSel(r.Selector)))
			}
		}
	}
	used := map[string]bool{}
	_ = forEachMockupProduct(html, func(id, outer string) error {
		walkMockupFrameNodes(outer, func(n *htmlNode) {
			for _, c := range n.class {
				used[c] = true
			}
		})
		return nil
	})
	for _, css := range []string{product, page} {
		for n := range mockupNamesWithoutRule(css) {
			if !used[n] {
				errs = append(errs, n+" is listed as a name without a rule but stands on no node")
			}
		}
	}
	sort.Strings(errs)
	return mockupLintErrs("empty-rules", errs, 8)
}

// scriptFolded says every selector of the list names a state the script's
// fit sets: a bar's fold step or measure, a table's cards — or an edit's
// Focus (data-tc-focus, Carrel's task 286).
func scriptFolded(list string) bool {
	parts := splitSelectors(list)
	for _, p := range parts {
		if !strings.Contains(p, "[data-tc-fold") && !strings.Contains(p, "[data-tc-measure]") && !strings.Contains(p, "[data-tc-cards]") && !strings.Contains(p, "[data-tc-side=") && !strings.Contains(p, "[data-tc-focus]") {
			return false
		}
	}
	return len(parts) > 0
}

// scriptMoved says every selector of the list names a class the script
// sets at the moment of the change (§1 «Движение», Carrel's task 340): a
// layer's exit or the mark of a screen change — the frames are drawn
// without the script, so no frame holds them; the browser's checks of the
// motion (TestLayerExit, TestScreenFades) see these rules at work.
func scriptMoved(list string) bool {
	parts := splitSelectors(list)
	for _, p := range parts {
		switch strings.TrimSpace(p) {
		case ".tc-fade-in", ".tc-fade-out", ".tc-drop-out", ".tc-slide-out":
		default:
			return false
		}
	}
	return len(parts) > 0
}

func checkMockupDeadRules(html string) error {
	product, _, err := mockupSplitCSS(html)
	if err != nil {
		return err
	}
	var frames []mockupFrameIndex
	_ = forEachMockupFrame(html, func(id, outer string) error {
		frames = append(frames, indexMockupFrame(id, outer))
		return nil
	})
	var errs []string
	for _, r := range parseCSSRulesDeep(product) {
		if mockupRuleLive(r.Selector, frames) {
			continue
		}
		// The body of a page of the library (package page) and what stands
		// right in it — the shell as high as the window (Carrel's task 272):
		// a frame holds no body, so these rules are seen on no frame by
		// design; TestShellFillsTheWindow sees them at work.
		if sel := strings.TrimSpace(r.Selector); pageRule(sel) || strings.HasPrefix(sel, "[data-tc-noscript] ") {
			continue
		}
		// A bar as tc.js folds it by measure (data-tc-fold, data-tc-measure),
		// a table it turns into cards (data-tc-cards), a menu it turns to
		// the side with room (data-tc-side), an edit in Focus
		// (data-tc-focus): the frames are drawn
		// without the script, so no frame holds them; the browser's checks of
		// the script see these rules at work.
		if scriptFolded(r.Selector) {
			continue
		}
		if scriptMoved(r.Selector) {
			continue
		}
		// The phone's rows of a compact list inside a shell or an overlay:
		// the mockup draws the compact list as a component of the library and
		// the product's lists carry it in the shell — the combination is
		// styled for the phone and stands on no frame.
		if strings.Contains(r.Selector, ".tc-list.is-compact") {
			continue
		}
		errs = append(errs, compactSel(r.Selector))
	}
	if len(errs) > 8 {
		errs = append(errs[:8], fmt.Sprintf("… %d more", len(errs)-8))
	}
	if len(errs) > 0 {
		return fmt.Errorf("dead-rules: %s", strings.Join(errs, "; "))
	}
	return nil
}

func checkMockupNamedContainer(html string) error {
	product, _, err := mockupSplitCSS(html)
	if err != nil {
		return err
	}
	var errs []string
	walkCSSAtRules(product, func(prelude string) {
		p := compactSel(prelude)
		if !strings.HasPrefix(p, "@container") {
			return
		}
		rest := strings.TrimSpace(strings.TrimPrefix(p, "@container"))
		if rest == "" || strings.HasPrefix(rest, "(") {
			errs = append(errs, "unnamed "+p)
			return
		}
		if strings.HasPrefix(rest, "style(") || strings.HasPrefix(rest, "tcbox ") || rest == "tcbox" || strings.HasPrefix(rest, "tcbox(") {
			return
		}
		errs = append(errs, "unnamed "+p)
	})
	for _, r := range parseCSSRulesDeep(product) {
		for prop, val := range cssProps(r.Body) {
			switch prop {
			case "container-type":
				errs = append(errs, "container-type without name in "+compactSel(r.Selector))
			case "container-name":
				if compactSel(val) != "tcbox" {
					errs = append(errs, "container-name "+val)
				}
			case "container":
				v := compactSel(val)
				if !strings.HasPrefix(v, "tcbox") {
					errs = append(errs, "container:"+val+" in "+compactSel(r.Selector))
				}
			}
		}
	}
	return mockupLintErrs("named-container", errs, 8)
}

func checkMockupTokenVars(html string) error {
	product, _, err := mockupSplitCSS(html)
	if err != nil {
		return err
	}
	var errs []string
	seen := map[string]bool{}
	for _, m := range mockupVarRe.FindAllStringSubmatch(product, -1) {
		name := m[1]
		if mockupAllowedVar[name] || seen[name] {
			continue
		}
		seen[name] = true
		errs = append(errs, name)
	}
	return mockupLintErrs("token-vars", errs, 8)
}

var mockupAllowedVar = map[string]bool{
	"--tc-ink": true, "--tc-surface": true, "--tc-bg": true, "--tc-card": true,
	"--tc-rule": true, "--tc-muted": true, "--tc-accent": true, "--tc-danger": true, "--tc-progress": true,
	"--tc-edge": true, "--tc-hair": true, "--tc-dusty": true,
	"--tc-font-serif": true, "--tc-font-sans": true, "--tc-font-mono": true,
	"--tc-font-size": true, "--tc-row-height": true, "--tc-row-height-touch": true,
	"--tc-page-gutter": true, "--tc-page-gutter-narrow": true,
	"--tc-gap-tight": true, "--tc-gap": true, "--tc-gap-wide": true, "--tc-gap-loose": true, "--tc-fields-gap": true,
	"--tc-radius": true, "--tc-radius-sm": true, "--tc-stroke": true,
	"--tc-rail": true, "--tc-side": true, "--tc-top": true,
	"--tc-colour": true, "--tc-width": true,
}

var (
	mockupDataAttrRuleRe = regexp.MustCompile(`\[data-tc-(colour|width)=["']([^"']+)["']\]`)
	mockupCSSURLRe       = regexp.MustCompile(`url\(\s*(?:'([^']+)'|"([^"]+)"|([^'")\s]+))\s*\)`)
	mockupVarRe          = regexp.MustCompile(`var\(\s*(--[A-Za-z0-9-]+)`)
)

func mockupSplitCSS(html string) (product, page string, err error) {
	sheets, err := mockupStyleSheets(html)
	if err != nil {
		return "", "", err
	}
	var nProduct, nPage int
	for _, s := range sheets {
		if s.dataTC {
			product += s.css
			nProduct++
		} else {
			page += s.css
			nPage++
		}
	}
	if nProduct != 1 || nPage != 1 {
		return "", "", fmt.Errorf("style-blocks: want 1 <style data-tc> and 1 page <style>, got %d/%d", nProduct, nPage)
	}
	return product, page, nil
}

func cssClassNames(css string) map[string]bool {
	out := map[string]bool{}
	for _, sel := range mockupCSSSelectors(css) {
		for _, m := range mockupCSSClassRe.FindAllStringSubmatch(sel, -1) {
			out[m[1]] = true
		}
	}
	return out
}

func forEachMockupProduct(html string, fn func(id, outer string) error) error {
	if err := forEachMockupFrame(html, fn); err != nil {
		return err
	}
	n := 0
	i := 0
	for i < len(html) {
		start, end, name, attrs, ok := nextStartTag(html, i)
		if !ok {
			break
		}
		if !hasClassToken(attrs["class"], "demo") {
			i = end + 1
			continue
		}
		outer, next, err := elementOuter(html, start, name)
		if err != nil {
			return err
		}
		n++
		if err := fn(fmt.Sprintf("demo-%d", n), outer); err != nil {
			return err
		}
		i = next
	}
	return nil
}

func forEachMockupFrame(html string, fn func(id, outer string) error) error {
	i := 0
	for i < len(html) {
		start, end, name, attrs, ok := nextStartTag(html, i)
		if !ok {
			break
		}
		if !hasClassToken(attrs["class"], "frame") {
			i = end + 1
			continue
		}
		outer, next, err := elementOuter(html, start, name)
		if err != nil {
			return err
		}
		if err := fn(attrs["data-frame"], outer); err != nil {
			return err
		}
		i = next
	}
	return nil
}

func walkMockupFrameNodes(outer string, fn func(*htmlNode)) {
	walkHTML(parseHTML(outer), func(n *htmlNode) {
		if n.tag == "#root" || n.tag == "script" || n.tag == "style" {
			return
		}
		if nodeHasClass(n, "frame") || nodeHasClass(n, "frame-label") || ancestorHasClass(n, "frame-label") {
			return
		}
		fn(n)
	})
}

type mockupFrameEl struct {
	tag    string
	class  map[string]bool
	attrs  map[string]string
	parent int // the element's parent in the frame's list, -1 at the top
}

type mockupFrameIndex struct {
	els []mockupFrameEl
}

func indexMockupFrame(id, outer string) mockupFrameIndex {
	_ = id
	var idx mockupFrameIndex
	at := map[*htmlNode]int{}
	walkMockupFrameNodes(outer, func(n *htmlNode) {
		el := mockupFrameEl{tag: n.tag, class: map[string]bool{}, attrs: n.attrs, parent: -1}
		if el.attrs == nil {
			el.attrs = map[string]string{}
		}
		for _, c := range n.class {
			el.class[c] = true
		}
		if p, ok := at[n.parent]; ok {
			el.parent = p
		}
		idx.els = append(idx.els, el)
		at[n] = len(idx.els) - 1
	})
	return idx
}

func (f mockupFrameIndex) matchCompound(c mockupSelCompound) bool {
	if c.root || c.star && len(c.classes) == 0 && c.tag == "" && len(c.attrs) == 0 {
		return true
	}
	for _, el := range f.els {
		if el.matchCompound(c) {
			return true
		}
	}
	return false
}

func (el mockupFrameEl) matchCompound(c mockupSelCompound) bool {
	if c.root {
		return true
	}
	if c.tag != "" && el.tag != c.tag {
		return false
	}
	for _, cl := range c.classes {
		if !el.class[cl] {
			return false
		}
	}
	for _, a := range c.attrs {
		v, ok := el.attrs[a.name]
		if !ok {
			return false
		}
		if a.hasVal && v != a.val {
			return false
		}
	}
	if len(c.alts) > 0 {
		for _, a := range c.alts {
			if el.matchCompound(a) {
				return true
			}
		}
		return false
	}
	return true
}

func mockupRuleLive(sel string, frames []mockupFrameIndex) bool {
	for _, alt := range splitSelectors(sel) {
		_, chain := parseMockupSel(alt)
		if len(chain) == 0 {
			// a bare ":root" is the page itself; anything else that strips
			// to nothing is not shown by any frame
			return strings.Contains(alt, ":root")
		}
		for _, f := range frames {
			if f.matchChain(chain) {
				return true
			}
		}
	}
	return false
}

// mockupChain is one compound and the combinator that joins it to the left.
type mockupChain struct {
	comb byte // ' ' descendant, '>' child, '+' adjacent, '~' sibling
	c    mockupSelCompound
}

// matchChain says whether the frame holds an element the chain describes,
// combinator by combinator (the review of 20.12.2026: the combinators were
// dropped and any selector of two compounds counted as live).
func (f mockupFrameIndex) matchChain(chain []mockupChain) bool {
	for i := range f.els {
		if f.matchFrom(i, chain, len(chain)-1) {
			return true
		}
	}
	return false
}

func (f mockupFrameIndex) matchFrom(at int, chain []mockupChain, step int) bool {
	if !f.els[at].matchCompound(chain[step].c) {
		return false
	}
	if step == 0 {
		return true
	}
	parent := f.els[at].parent
	switch chain[step].comb {
	case '>':
		return parent >= 0 && f.matchFrom(parent, chain, step-1)
	case '+', '~':
		for s := at - 1; s >= 0; s-- {
			if f.els[s].parent != parent {
				continue
			}
			if f.matchFrom(s, chain, step-1) {
				return true
			}
			if chain[step].comb == '+' {
				return false // only the neighbour before
			}
		}
		return false
	default:
		for p := parent; p >= 0; p = f.els[p].parent {
			if f.matchFrom(p, chain, step-1) {
				return true
			}
		}
		return false
	}
}

type mockupSelAttr struct {
	name   string
	hasVal bool
	val    string
}

type mockupSelCompound struct {
	tag     string
	star    bool
	root    bool
	classes []string
	attrs   []mockupSelAttr
	alts    []mockupSelCompound
}

func parseMockupSel(sel string) (root bool, chain []mockupChain) {
	sel = compactSel(sel)
	if sel == ":root" {
		return true, nil
	}
	if strings.HasPrefix(sel, ":root ") || strings.HasPrefix(sel, ":root:") || strings.HasPrefix(sel, ":root.") {
		// the rest of the selector gets its due (the review of 20.12.2026:
		// any :root prefix counted as live before)
		root = true
		sel = strings.TrimSpace(sel[len(":root"):])
	}
	sel = stripSelFunctions(sel)
	sel = stripSelPseudos(sel)
	return root, splitSelCompounds(sel)
}

func stripSelFunctions(s string) string {
	for {
		i := strings.Index(s, ":has(")
		if i < 0 {
			i = strings.Index(s, ":not(")
		}
		if i < 0 {
			i = strings.Index(s, ":nth-child(")
		}
		if i < 0 {
			i = strings.Index(s, ":nth-of-type(")
		}
		if i < 0 {
			i = strings.Index(s, ":nth-last-child(")
		}
		if i < 0 {
			break
		}
		open := strings.IndexByte(s[i:], '(')
		if open < 0 {
			break
		}
		open += i
		depth := 0
		end := -1
		for j := open; j < len(s); j++ {
			switch s[j] {
			case '(':
				depth++
			case ')':
				depth--
				if depth == 0 {
					end = j
				}
			}
			if end >= 0 {
				break
			}
		}
		if end < 0 {
			break
		}
		s = s[:i] + s[end+1:]
	}
	return s
}

func stripSelPseudos(s string) string {
	var b strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == ':' {
			save := i
			i++
			if i < len(s) && s[i] == ':' {
				i++
			}
			name := i
			for i < len(s) && (s[i] == '-' || s[i] == '_' || unicode.IsLetter(rune(s[i])) || unicode.IsDigit(rune(s[i]))) {
				i++
			}
			if (s[name:i] == "is" || s[name:i] == "where") && i < len(s) && s[i] == '(' {
				// the arguments are the selector; the compound reader takes them
				depth := 0
				for i < len(s) {
					if s[i] == '(' {
						depth++
					} else if s[i] == ')' {
						depth--
					}
					i++
					if depth == 0 {
						break
					}
				}
				b.WriteString(s[save:i])
			}
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

func splitSelCompounds(sel string) []mockupChain {
	var parts []mockupChain
	depth := 0
	start := 0
	comb := byte(' ')
	for i := 0; i < len(sel); i++ {
		switch sel[i] {
		case '[', '(':
			depth++
		case ']', ')':
			if depth > 0 {
				depth--
			}
		case ' ', '>', '+', '~':
			if depth == 0 {
				if i > start {
					parts = append(parts, mockupChain{comb: comb, c: parseMockupCompound(sel[start:i])})
					comb = ' '
				}
				if sel[i] != ' ' {
					comb = sel[i]
				}
				start = i + 1
			}
		}
	}
	if start < len(sel) {
		parts = append(parts, mockupChain{comb: comb, c: parseMockupCompound(sel[start:])})
	}
	return parts
}

func parseMockupCompound(s string) mockupSelCompound {
	s = strings.TrimSpace(s)
	var c mockupSelCompound
	if s == "*" {
		c.star = true
		return c
	}
	if s == ":root" {
		c.root = true
		return c
	}
	i := 0
	if i < len(s) && (s[i] == '*' || isSelIdentStart(s[i])) {
		if s[i] == '*' {
			c.star = true
			i++
		} else {
			j := i + 1
			for j < len(s) && isSelIdentChar(s[j]) {
				j++
			}
			c.tag = strings.ToLower(s[i:j])
			i = j
		}
	}
	for i < len(s) {
		switch s[i] {
		case '.':
			j := i + 1
			for j < len(s) && isSelIdentChar(s[j]) {
				j++
			}
			if j > i+1 {
				c.classes = append(c.classes, s[i+1:j])
			}
			i = j
		case '[':
			end := strings.IndexByte(s[i:], ']')
			if end < 0 {
				return c
			}
			c.attrs = append(c.attrs, parseMockupSelAttr(s[i+1:i+end]))
			i = i + end + 1
		case '*':
			c.star = true
			i++
		case '#':
			j := i + 1
			for j < len(s) && isSelIdentChar(s[j]) {
				j++
			}
			if j > i+1 {
				c.attrs = append(c.attrs, mockupSelAttr{name: "id", hasVal: true, val: s[i+1 : j]})
			}
			i = j
		case ':':
			// :is(...) and :where(...) hold the selector in their arguments
			rest := s[i:]
			alt := ""
			for _, fn := range []string{":where(", ":is("} {
				if strings.HasPrefix(rest, fn) {
					alt = fn
				}
			}
			if alt == "" {
				// :not, :nth-* and the rest: their arguments describe the
				// subject's state, not its classes
				i++
				for i < len(s) && (s[i] == '-' || s[i] == '_' || unicode.IsLetter(rune(s[i])) || unicode.IsDigit(rune(s[i]))) {
					i++
				}
				if i < len(s) && s[i] == '(' {
					depth := 0
					for i < len(s) {
						if s[i] == '(' {
							depth++
						} else if s[i] == ')' {
							depth--
						}
						i++
						if depth == 0 {
							break
						}
					}
				}
				continue
			}
			open := i + len(alt)
			depth := 1
			j := open
			for j < len(s) && depth > 0 {
				if s[j] == '(' {
					depth++
				} else if s[j] == ')' {
					depth--
				}
				j++
			}
			for _, arg := range strings.Split(s[open:j-1], ",") {
				if arg = strings.TrimSpace(arg); arg != "" {
					c.alts = append(c.alts, parseMockupCompound(arg))
				}
			}
			i = j
		default:
			i++
		}
	}
	return c
}

func parseMockupSelAttr(s string) mockupSelAttr {
	s = strings.TrimSpace(s)
	name, val, ok := strings.Cut(s, "=")
	a := mockupSelAttr{name: strings.ToLower(strings.TrimSpace(name))}
	if !ok {
		return a
	}
	val = strings.TrimSpace(val)
	val = strings.Trim(val, `"'`)
	a.hasVal = true
	a.val = val
	return a
}

func isSelIdentStart(b byte) bool {
	return b == '_' || b == '-' || unicode.IsLetter(rune(b))
}

func isSelIdentChar(b byte) bool {
	return isSelIdentStart(b) || unicode.IsDigit(rune(b))
}

func walkCSSAtRules(css string, fn func(prelude string)) {
	css = stripCSSComments(css)
	var walk func(string)
	walk = func(s string) {
		i := 0
		for i < len(s) {
			at := strings.IndexByte(s[i:], '@')
			if at < 0 {
				return
			}
			i += at
			brace := strings.Index(s[i:], "{")
			if brace < 0 {
				return
			}
			end := matchBrace(s, i+brace)
			if end < 0 {
				return
			}
			fn(strings.TrimSpace(s[i : i+brace]))
			walk(s[i+brace+1 : end])
			i = end + 1
		}
	}
	walk(css)
}

func mockupLintErrs(rule string, errs []string, capN int) error {
	if len(errs) == 0 {
		return nil
	}
	if len(errs) > capN {
		errs = append(errs[:capN], fmt.Sprintf("… %d more", len(errs)-capN))
	}
	return fmt.Errorf("%s: %s", rule, strings.Join(errs, "; "))
}

// pageRule says every selector of a rule starts at the body of a page of
// the library.
func pageRule(sel string) bool {
	for _, one := range strings.Split(sel, ",") {
		if !strings.HasPrefix(strings.TrimSpace(one), "body[data-tc-root]") {
			return false
		}
	}
	return true
}
