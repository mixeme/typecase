package gate

import (
	"fmt"
	"regexp"
	"strings"

	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

type invGateSpec struct {
	widget string
	fn     func(widget string, html []string, widgetDir string) error
}

var invGateChecks = map[string]invGateSpec{
	"seg-one-chosen":               {widget: "tc-seg", fn: checkSegOneChosen},
	"crumbs-last-not-link":         {widget: "tc-crumbs", fn: checkCrumbsLastNotLink},
	"range-order":                  {widget: "tc-range", fn: checkRangeOrder},
	"table-number-columns":         {widget: "tc-table", fn: checkTableNumberColumns},
	"inv-stats-no-wrap":            {widget: "tc-stats", fn: checkInvStatsNoWrap},
	"inv-avatar-not-empty":         {widget: "tc-avatar", fn: checkInvAvatarNotEmpty},
	"inv-avatar-square":            {widget: "tc-avatar", fn: checkInvAvatarSquare},
	"inv-badge-has-text":           {widget: "tc-badge", fn: checkInvBadgeHasText},
	"inv-badge-not-link":           {widget: "tc-badge", fn: checkInvBadgeNotLink},
	"inv-brand-single-mark":        {widget: "tc-brand", fn: checkInvBrandSingleMark},
	"inv-brand-no-dup-word":        {widget: "tc-brand", fn: checkInvBrandNoDupWord},
	"inv-diag-collapsed-default":   {widget: "tc-diag", fn: checkInvDiagCollapsedDefault},
	"inv-diff-options-column":      {widget: "tc-diff", fn: checkInvDiffOptionsColumn},
	"inv-diff-one-chosen":          {widget: "tc-diff", fn: checkInvDiffOneChosen},
	"inv-docbar-actions":           {widget: "tc-docbar", fn: checkInvDocbarActions},
	"inv-docbar-dirty-flag":        {widget: "tc-docbar", fn: checkInvDocbarDirtyFlag},
	"inv-docmeta-sections":         {widget: "tc-docmeta", fn: checkInvDocmetaSections},
	"inv-fields-dl-structure":      {widget: "tc-fields", fn: checkInvFieldsDLStructure},
	"inv-fset-rubric":              {widget: "tc-fset", fn: checkInvFsetRubric},
	"inv-grid-tiles":               {widget: "tc-grid", fn: checkInvGridTiles},
	"inv-grid-uniform":             {widget: "tc-grid", fn: checkInvGridUniform},
	"inv-head-title":               {widget: "tc-head", fn: checkInvHeadTitle},
	"inv-kbd-not-button":           {widget: "tc-kbd", fn: checkInvKbdNotButton},
	"inv-list-empty-action":        {widget: "tc-list", fn: checkInvListEmptyAction},
	"inv-meter-has-value":          {widget: "tc-meter", fn: checkInvMeterHasValue},
	"inv-nav-one-current":          {widget: "tc-nav", fn: checkInvNavOneCurrent},
	"inv-num-unknown-hidden":       {widget: "tc-num", fn: checkInvNumUnknownHidden},
	"inv-queue-question":           {widget: "tc-queue", fn: checkInvQueueQuestion},
	"inv-queue-meter":              {widget: "tc-queue", fn: checkInvQueueMeter},
	"inv-rail-foot":                {widget: "tc-shell", fn: checkInvRailFoot},
	"inv-railfoot-build":           {widget: "tc-railfoot", fn: checkInvRailfootBuild},
	"inv-range-field-width":        {widget: "tc-range", fn: checkInvRangeFieldWidth},
	"inv-row-mark":                 {widget: "tc-row", fn: checkInvRowMark},
	"inv-row-menu-in-tail":         {widget: "tc-row", fn: checkInvRowMenuInTail},
	"inv-rubric-not-heading":       {widget: "tc-rubric", fn: checkInvRubricNotHeading},
	"inv-runbar-meter-hidden-idle": {widget: "tc-runbar", fn: checkInvRunbarMeterHiddenIdle},
	"inv-drop-disabled-trigger":    {widget: "tc-drop", fn: checkInvDropDisabledTrigger},
	"inv-search-popover-below":     {widget: "tc-search", fn: checkInvSearchPopoverBelow},
	"inv-search-no-empty-submit":   {widget: "tc-search", fn: checkInvSearchNoEmptySubmit},
	"inv-shell-four-zones":         {widget: "tc-shell", fn: checkInvShellFourZones},
	"inv-steps-one-current":        {widget: "tc-steps", fn: checkInvStepsOneCurrent},
	"inv-table-column-kind":        {widget: "tc-table", fn: checkInvTableColumnKind},
	"inv-table-scrollable":         {widget: "tc-table", fn: checkInvTableScrollable},
	"inv-tag-not-editable":         {widget: "tc-tag", fn: checkInvTagNotEditable},
	"inv-thumb-placeholder":        {widget: "tc-thumb", fn: checkInvThumbPlaceholder},
	"inv-thumb-icon-fallback":      {widget: "tc-thumb", fn: checkInvThumbIconFallback},
	"inv-tickrow-count-optional":   {widget: "tc-tickrow", fn: checkInvTickrowCountOptional},
	"inv-tile-has-name":            {widget: "tc-tile", fn: checkInvTileHasName},
	"inv-top-brand-once":           {widget: "tc-top", fn: checkInvTopBrandOnce},
	"inv-tree-one-chosen":          {widget: "tc-tree", fn: checkInvTreeOneChosen},
	"inv-usermenu-open-state":      {widget: "tc-usermenu", fn: checkInvUsermenuOpenState},
}

var (
	crumbsCurrentRe = regexp.MustCompile(`class="tc-crumbs__current"`)
)

func isRunnableInvGate(name string) bool {
	_, ok := invGateChecks[name]
	return ok
}

func invGateWidget(name string) string {
	if spec, ok := invGateChecks[name]; ok {
		return spec.widget
	}
	return ""
}

// RunnableInvGateNames returns sorted inv gate check names for bite tests.
func RunnableInvGateNames() []string {
	names := make([]string, 0, len(invGateChecks))
	for name := range invGateChecks {
		names = append(names, name)
	}
	sortStrings(names)
	return names
}

// InvGateWidget returns the widget a gate check applies to.
func InvGateWidget(name string) string {
	return invGateWidget(name)
}

// CheckInvGate runs one markup invariant gate check.
func CheckInvGate(name, widget string, catalog []CatalogEntry, widgetDir string) error {
	return checkInvariantGate("gate:"+name, widget, catalog, widgetDir)
}

func sortStrings(ss []string) {
	for i := 1; i < len(ss); i++ {
		for j := i; j > 0 && ss[j] < ss[j-1]; j-- {
			ss[j], ss[j-1] = ss[j-1], ss[j]
		}
	}
}

// widgetHTML returns the catalog entries declared for the widget. Structural
// invariants — «rail must include foot» — only make sense on the widget's own
// entry, so this stays narrow.
func widgetHTML(catalog []CatalogEntry, widget string) []string {
	var html []string
	for _, e := range catalog {
		if e.Widget == widget {
			html = append(html, e.HTML)
		}
	}
	return html
}

// compositeInvariants are per-occurrence checks: they hold wherever the widget
// is drawn, including inside another widget. tc-usermenu shipped an empty
// tc-badge for an unset tag, and the badge check never saw it because it only
// read entries named "tc-badge" (В-19).
var compositeInvariants = map[string]bool{
	"inv-badge-has-text": true,
	"inv-badge-not-link": true,
}

// composedHTML returns every catalog entry in which the widget is drawn,
// whoever owns the entry. The class is matched at its boundary so that
// tc-rail does not swallow tc-railsec.
func composedHTML(catalog []CatalogEntry, widget string) []string {
	var html []string
	for _, e := range catalog {
		if hasClass(e.HTML, widget) {
			html = append(html, e.HTML)
		}
	}
	return html
}

func hasClass(html, widget string) bool {
	needle := `class="` + widget
	for i := 0; ; {
		j := strings.Index(html[i:], needle)
		if j < 0 {
			return false
		}
		i += j + len(needle)
		if i >= len(html) {
			return false
		}
		switch c := html[i]; c {
		case '"', ' ', '-':
			return true
		}
	}
}

// fragNodes parses one catalog entry's HTML into its top-level nodes.
func fragNodes(h string) ([]*xhtml.Node, error) {
	ctx := &xhtml.Node{Type: xhtml.ElementNode, DataAtom: atom.Body, Data: "body"}
	return xhtml.ParseFragment(strings.NewReader(h), ctx)
}

// eachEl walks every element in the trees.
func eachEl(nodes []*xhtml.Node, fn func(*xhtml.Node)) {
	for _, n := range nodes {
		if n.Type == xhtml.ElementNode {
			fn(n)
		}
		eachEl(childEls(n), fn)
	}
}

func childEls(n *xhtml.Node) []*xhtml.Node {
	var out []*xhtml.Node
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		out = append(out, c)
	}
	return out
}

// elHasClass says whether the element carries the class.
func elHasClass(n *xhtml.Node, cls string) bool {
	for _, a := range n.Attr {
		if a.Key != "class" {
			continue
		}
		for _, f := range strings.Fields(a.Val) {
			if f == cls {
				return true
			}
		}
	}
	return false
}

// subHasClass says whether the element or its descendants carry the class.
func elAttr(n *xhtml.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

// subHasInput says whether the element holds an input the predicate accepts.
// elHasAttr says whether the attribute is set, even without a value.
func elHasAttr(n *xhtml.Node, key string) bool {
	for _, a := range n.Attr {
		if a.Key == key {
			return true
		}
	}
	return false
}

func subHasInput(n *xhtml.Node, pred func(*xhtml.Node) bool) bool {
	found := false
	eachEl([]*xhtml.Node{n}, func(m *xhtml.Node) {
		if m.DataAtom == atom.Input && pred(m) {
			found = true
		}
	})
	return found
}

func subHasClass(n *xhtml.Node, cls string) bool {
	found := false
	eachEl([]*xhtml.Node{n}, func(m *xhtml.Node) {
		if elHasClass(m, cls) {
			found = true
		}
	})
	return found
}

func forEachHTML(widget string, html []string, fn func(h string) error) error {
	if len(html) == 0 {
		return fmt.Errorf("%s: no catalog HTML for invariant check", widget)
	}
	for _, h := range html {
		if err := fn(h); err != nil {
			return err
		}
	}
	return nil
}

func checkSegOneChosen(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		nodes, err := fragNodes(h)
		if err != nil {
			return fmt.Errorf("%s: %v", widget, err)
		}
		// «Выбран ровно один вариант, у ряда флажков (Multiple) — любые»:
		// the chosen one is the link's is-on, the button's aria-pressed or
		// the input's checked
		var multi, chosen int
		eachEl(nodes, func(n *xhtml.Node) {
			if n.DataAtom == atom.Input && elAttr(n, "type") == "checkbox" {
				multi++
			}
			if !elHasClass(n, "tc-seg__opt") {
				return
			}
			if elHasClass(n, "is-on") || elAttr(n, "aria-pressed") == "true" ||
				subHasInput(n, func(m *xhtml.Node) bool { return elHasAttr(m, "checked") }) {
				chosen++
			}
		})
		if multi > 0 {
			return nil
		}
		if chosen != 1 {
			return fmt.Errorf("%s: seg must have exactly one chosen option", widget)
		}
		return nil
	})
}

func checkCrumbsLastNotLink(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		nodes, err := fragNodes(h)
		if err != nil {
			return fmt.Errorf("%s: %v", widget, err)
		}
		// «Последний шаг — не ссылка»: the current step is the bold one and
		// no link follows it
		var bad bool
		eachEl(nodes, func(n *xhtml.Node) {
			if !elHasClass(n, "tc-crumbs") {
				return
			}
			seenCurrent := false
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Type != xhtml.ElementNode {
					continue
				}
				if elHasClass(c, "tc-crumbs__link") && seenCurrent {
					bad = true
				}
				if c.DataAtom == atom.B {
					seenCurrent = true
				}
			}
			if !seenCurrent {
				bad = true
			}
		})
		if bad {
			return fmt.Errorf("%s: crumbs last item must not be a link", widget)
		}
		return nil
	})
}

func checkRangeOrder(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		if strings.Contains(h, "is-invalid") {
			return fmt.Errorf("%s: range must not be invalid in catalog", widget)
		}
		return nil
	})
}

func checkTableNumberColumns(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		if strings.Contains(h, "tc-table__th--number") && !strings.Contains(h, "tc-table__td--number") {
			return fmt.Errorf("%s: number columns must align in header and body", widget)
		}
		return nil
	})
}

func checkInvStatsNoWrap(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		if !strings.Contains(h, `class="tc-stats"`) {
			return fmt.Errorf("%s: stats must use tc-stats root", widget)
		}
		if strings.Count(h, `class="tc-stat"`) < 2 {
			return fmt.Errorf("%s: stats must contain tc-stat items", widget)
		}
		return nil
	})
}

func checkInvAvatarNotEmpty(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		if strings.Contains(h, "tc-avatar__empty") {
			return fmt.Errorf("%s: avatar must not be empty", widget)
		}
		return nil
	})
}

func checkInvAvatarSquare(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		if !strings.Contains(h, `class="tc-avatar"`) && !strings.Contains(h, `class="tc-avatar `) {
			return fmt.Errorf("%s: avatar must use tc-avatar root", widget)
		}
		return nil
	})
}

func checkInvBadgeHasText(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		if !strings.Contains(h, `class="tc-badge`) {
			return fmt.Errorf("%s: badge must have visible text", widget)
		}
		// Каждый бейдж, а не только первый: пустой мог прийти из составного
		// виджета вторым или третьим.
		for rest := h; ; {
			start := strings.Index(rest, `class="tc-badge`)
			if start < 0 {
				return nil
			}
			rest = rest[start:]
			open := strings.Index(rest, ">")
			end := strings.Index(rest, "</span>")
			if open < 0 || end <= open+1 || strings.TrimSpace(rest[open+1:end]) == "" {
				return fmt.Errorf("%s: badge must have visible text", widget)
			}
			rest = rest[end:]
		}
	})
}

// badgeTag finds the tag that carries a badge's class: the badge itself.
var badgeTag = regexp.MustCompile(`<([a-z]+)\s[^>]*\bclass="(?:[^"]* )?tc-badge[" ]`)

func checkInvBadgeNotLink(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		// The badge itself, not whatever holds it: a badge may sit in a
		// row whose name is a link.
		for _, m := range badgeTag.FindAllStringSubmatch(h, -1) {
			if m[1] == "a" || m[1] == "button" {
				return fmt.Errorf("%s: badge must not be a link", widget)
			}
		}
		return nil
	})
}

func checkInvBrandSingleMark(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		nodes, err := fragNodes(h)
		if err != nil {
			return fmt.Errorf("%s: %v", widget, err)
		}
		// «Знак — одна картинка с именем»: at most one logo
		var logos int
		eachEl(nodes, func(n *xhtml.Node) {
			if elHasClass(n, "tc-brand__logo") {
				logos++
			}
		})
		if logos > 1 {
			return fmt.Errorf("%s: brand must render mark once", widget)
		}
		return nil
	})
}

func checkInvBrandNoDupWord(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		if strings.Contains(h, "tc-brand--mark-only") {
			return nil
		}
		mark := extractBetween(h, `tc-brand__mark`, "</span>")
		word := extractBetween(h, `tc-brand__word`, "</span>")
		if mark != "" && mark == word {
			return fmt.Errorf("%s: brand mark and word must not duplicate", widget)
		}
		return nil
	})
}

func checkInvDiagCollapsedDefault(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		if strings.Contains(h, "is-expanded") && !strings.Contains(h, " open") {
			return fmt.Errorf("%s: expanded diag must use open attribute", widget)
		}
		return nil
	})
}

func checkInvDiffOptionsColumn(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		if !strings.Contains(h, "tc-diff__options") {
			return fmt.Errorf("%s: diff options must stack in a column", widget)
		}
		return nil
	})
}

func checkInvDiffOneChosen(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		nodes, err := fragNodes(h)
		if err != nil {
			return fmt.Errorf("%s: %v", widget, err)
		}
		// «У свойства выбран ровно один вариант»: at most one checked input
		// per property (tc-diff__item)
		var bad bool
		eachEl(nodes, func(n *xhtml.Node) {
			if !elHasClass(n, "tc-diff__item") {
				return
			}
			var chosen int
			eachEl([]*xhtml.Node{n}, func(m *xhtml.Node) {
				if m.DataAtom == atom.Input && elHasAttr(m, "checked") {
					chosen++
				}
			})
			if chosen > 1 {
				bad = true
			}
		})
		if bad {
			return fmt.Errorf("%s: diff must have at most one chosen option per property", widget)
		}
		return nil
	})
}

func checkInvDocbarActions(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		if strings.Contains(h, "tc-btn") && !strings.Contains(h, "tc-bar") {
			return fmt.Errorf("%s: docbar actions must use tc-bar", widget)
		}
		return nil
	})
}

func checkInvDocbarDirtyFlag(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		if strings.Contains(h, "is-dirty") && !strings.Contains(h, "tc-docbar__dirty") {
			return fmt.Errorf("%s: dirty docbar must show dirty flag", widget)
		}
		return nil
	})
}

func checkInvDocmetaSections(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		nodes, err := fragNodes(h)
		if err != nil {
			return fmt.Errorf("%s: %v", widget, err)
		}
		// «Каждая секция — рубрика и то, что под ней»: the content lives in
		// tc-docmeta__sec blocks
		var bad bool
		eachEl(nodes, func(n *xhtml.Node) {
			if !elHasClass(n, "tc-docmeta") {
				return
			}
			var loose, sec bool
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Type != xhtml.ElementNode {
					continue
				}
				if elHasClass(c, "tc-docmeta__sec") {
					sec = true
				} else {
					loose = true
				}
			}
			if loose && !sec {
				bad = true
			}
		})
		if bad {
			return fmt.Errorf("%s: docmeta must use sections", widget)
		}
		return nil
	})
}

func checkInvFieldsDLStructure(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		nodes, err := fragNodes(h)
		if err != nil {
			return fmt.Errorf("%s: %v", widget, err)
		}
		// «Имя и значение — пара»: the fields block is a dl
		var bad bool
		eachEl(nodes, func(n *xhtml.Node) {
			if elHasClass(n, "tc-fields") && n.DataAtom != atom.Dl {
				bad = true
			}
		})
		if bad {
			return fmt.Errorf("%s: fields must use dl.tc-fields", widget)
		}
		return nil
	})
}

func checkInvFsetRubric(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		nodes, err := fragNodes(h)
		if err != nil {
			return fmt.Errorf("%s: %v", widget, err)
		}
		// «Рубрика — первой, поля — после неё»: the rubric, when drawn, leads
		var bad bool
		eachEl(nodes, func(n *xhtml.Node) {
			if !elHasClass(n, "tc-fset") {
				return
			}
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Type != xhtml.ElementNode {
					continue
				}
				if c.DataAtom == atom.Input && elAttr(c, "type") == "hidden" {
					continue
				}
				if c.DataAtom == atom.Template {
					continue
				}
				if elHasClass(c, "tc-rubric") || elHasClass(c, "tc-fset__legend") {
					return
				}
				// «Рубрика — первой» only where a rubric is drawn
				var rubric bool
				eachEl(childEls(n), func(m *xhtml.Node) {
					if elHasClass(m, "tc-rubric") {
						rubric = true
					}
				})
				if rubric {
					bad = true
				}
				return
			}
		})
		if bad {
			return fmt.Errorf("%s: fieldset must lead with its rubric", widget)
		}
		return nil
	})
}

func checkInvGridTiles(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		if !strings.Contains(h, "tc-tile") {
			return fmt.Errorf("%s: grid must contain tiles", widget)
		}
		return nil
	})
}

// checkInvGridUniform: «В сетке только плитки» — the grid's element children
// are all tiles. Read as elements (the review of 20.12.2026: the string split
// looked for a literal `class="tc-grid">` and passed every real grid).
func checkInvGridUniform(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		nodes, err := fragNodes(h)
		if err != nil {
			return fmt.Errorf("%s: %v", widget, err)
		}
		var bad string
		eachEl(nodes, func(n *xhtml.Node) {
			if !elHasClass(n, "tc-grid") {
				return
			}
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Type == xhtml.ElementNode && !elHasClass(c, "tc-tile") && bad == "" {
					bad = c.Data
				}
			}
		})
		if bad != "" {
			return fmt.Errorf("%s: grid children must be uniform tc-tile, has %s", widget, bad)
		}
		return nil
	})
}

func checkInvHeadTitle(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		nodes, err := fragNodes(h)
		if err != nil {
			return fmt.Errorf("%s: %v", widget, err)
		}
		// «Заголовок — один»: not more than one title in a head
		var titles int
		eachEl(nodes, func(n *xhtml.Node) {
			if elHasClass(n, "tc-head__title") {
				titles++
			}
		})
		if titles > 1 {
			return fmt.Errorf("%s: head must render one title", widget)
		}
		return nil
	})
}

func checkInvKbdNotButton(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		if strings.Contains(h, "<button") && strings.Contains(h, "tc-kbd") {
			return fmt.Errorf("%s: kbd must not be a button", widget)
		}
		if !strings.Contains(h, "tc-kbd") {
			return fmt.Errorf("%s: kbd must use tc-kbd root", widget)
		}
		return nil
	})
}

func checkInvListEmptyAction(widget string, html []string, _ string) error {
	for _, h := range html {
		if strings.Contains(h, "tc-list--empty") && !strings.Contains(h, "tc-empty") {
			return fmt.Errorf("%s: empty list must show tc-empty with action", widget)
		}
	}
	return nil
}

func checkInvMeterHasValue(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		if !strings.Contains(h, "tc-meter__label") && !strings.Contains(h, "aria-valuenow") {
			return fmt.Errorf("%s: meter must show numeric progress", widget)
		}
		return nil
	})
}

func checkInvNavOneCurrent(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		nodes, err := fragNodes(h)
		if err != nil {
			return fmt.Errorf("%s: %v", widget, err)
		}
		// «Текущий раздел — один»: exactly one current item
		var on int
		eachEl(nodes, func(n *xhtml.Node) {
			if elHasClass(n, "tc-nav__item") && elHasClass(n, "is-on") {
				on++
			}
		})
		if on > 1 {
			return fmt.Errorf("%s: nav must not flag every item as current", widget)
		}
		return nil
	})
}

func checkInvNumUnknownHidden(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		if strings.Contains(h, "tc-num--unknown") && !strings.Contains(h, `aria-hidden="true"`) {
			return fmt.Errorf("%s: unknown num must be aria-hidden", widget)
		}
		return nil
	})
}

func checkInvQueueQuestion(widget string, html []string, _ string) error {
	for _, h := range html {
		if strings.Contains(h, "tc-queue__question") {
			if !strings.Contains(h, "tc-queue__row--waiting") && !strings.Contains(h, "tc-btn") {
				return fmt.Errorf("%s: queue question must offer choices", widget)
			}
		}
	}
	return nil
}

func checkInvQueueMeter(widget string, html []string, _ string) error {
	for _, h := range html {
		if strings.Contains(h, "tc-queue__row--running") && !strings.Contains(h, "tc-meter") {
			return fmt.Errorf("%s: running queue row must show meter", widget)
		}
	}
	return nil
}

// checkInvRailFoot: the rail the shell draws carries its foot. There is no
// tc-rail class — the rail is tc-shell__rail (the review of 20.12.2026: the
// check pointed at a class no widget prints).
func checkInvRailFoot(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		nodes, err := fragNodes(h)
		if err != nil {
			return fmt.Errorf("%s: %v", widget, err)
		}
		var bad bool
		eachEl(nodes, func(n *xhtml.Node) {
			if !elHasClass(n, "tc-shell__rail") {
				return
			}
			if !subHasClass(n, "tc-railfoot") {
				bad = true
			}
		})
		if bad {
			return fmt.Errorf("%s: rail must include foot", widget)
		}
		return nil
	})
}

func checkInvRailfootBuild(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		nodes, err := fragNodes(h)
		if err != nil {
			return fmt.Errorf("%s: %v", widget, err)
		}
		// «Сборка — последней строкой»: the about link (name and build) is
		// the foot's last element
		var bad bool
		eachEl(nodes, func(n *xhtml.Node) {
			if !elHasClass(n, "tc-railfoot") {
				return
			}
			var last, about *xhtml.Node
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Type != xhtml.ElementNode {
					continue
				}
				last = c
				if elHasClass(c, "tc-railfoot__about") {
					about = c
				}
			}
			if about != nil && about != last {
				bad = true
			}
		})
		if bad {
			return fmt.Errorf("%s: railfoot build must be its last line", widget)
		}
		return nil
	})
}

func checkInvRangeFieldWidth(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		nodes, err := fragNodes(h)
		if err != nil {
			return fmt.Errorf("%s: %v", widget, err)
		}
		// «Начало — слева, конец — справа, между ними стрелка»: the dash
		// stands between the two fields
		var bad bool
		eachEl(nodes, func(n *xhtml.Node) {
			if !elHasClass(n, "tc-range") {
				return
			}
			before, dash, after := 0, 0, 0
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Type != xhtml.ElementNode {
					continue
				}
				if elHasClass(c, "tc-range__dash") {
					dash++
					continue
				}
				if dash == 0 {
					before++
				} else {
					after++
				}
			}
			if before < 1 || dash != 1 || after < 1 {
				bad = true
			}
		})
		if bad {
			return fmt.Errorf("%s: range must place its dash between the two fields", widget)
		}
		return nil
	})
}

func checkInvRowMark(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		if strings.Contains(h, "tc-mark") {
			mark := strings.Index(h, "tc-mark")
			cells := strings.Index(h, "tc-row__cells")
			if cells >= 0 && mark > cells {
				return fmt.Errorf("%s: row mark must be left of cells", widget)
			}
		}
		return nil
	})
}

func checkInvRowMenuInTail(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		if strings.Contains(h, "tc-menu") {
			tail := strings.Index(h, "tc-row__tail")
			menu := strings.Index(h, "tc-menu")
			if tail < 0 || menu < tail {
				return fmt.Errorf("%s: row menu must live in tail", widget)
			}
		}
		return nil
	})
}

func checkInvRubricNotHeading(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		if strings.Contains(h, "<h1") || strings.Contains(h, "<h2") || strings.Contains(h, "<h3") {
			return fmt.Errorf("%s: rubric must not use heading tags", widget)
		}
		if !strings.Contains(h, "tc-rubric") {
			return fmt.Errorf("%s: rubric must use tc-rubric", widget)
		}
		return nil
	})
}

func checkInvRunbarMeterHiddenIdle(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		// «Шкала — первой, пока опрос идёт; кончившийся опрос вместо шкалы
		// несёт точку итога»: the meter and the result dot never stand together
		if strings.Contains(h, "tc-meter") && strings.Contains(h, "tc-dot--") {
			return fmt.Errorf("%s: runbar must hide its meter once the run is over", widget)
		}
		return nil
	})
}

func checkInvSearchPopoverBelow(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		if strings.Contains(h, "is-suggesting") && !strings.Contains(h, "tc-search__popover") {
			return fmt.Errorf("%s: search popover must sit below field", widget)
		}
		return nil
	})
}

func checkInvSearchNoEmptySubmit(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		if strings.Contains(h, `value=""`) && strings.Contains(h, `type="submit"`) && !strings.Contains(h, "is-suggesting") {
			return fmt.Errorf("%s: empty search must not submit", widget)
		}
		return nil
	})
}

func checkInvShellFourZones(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		nodes, err := fragNodes(h)
		if err != nil {
			return fmt.Errorf("%s: %v", widget, err)
		}
		// «Зон четыре, и каждая на своём месте: полоса сверху, рейл слева,
		// страница, панель справа»: the body is there, the rail stands in it
		// before the page and the side panel after
		var bad bool
		eachEl(nodes, func(n *xhtml.Node) {
			if !elHasClass(n, "tc-shell") {
				return
			}
			state := 0 // 0 before body, 1 in body before rail, 2 after rail, 3 after page
			sawBody := false
			eachEl([]*xhtml.Node{n}, func(m *xhtml.Node) {
				switch {
				case elHasClass(m, "tc-top") && sawBody:
					bad = true
				case elHasClass(m, "tc-shell__body"):
					if sawBody {
						bad = true
					}
					sawBody = true
					state = 1
				case elHasClass(m, "tc-shell__rail"):
					if !sawBody || state != 1 {
						bad = true
					}
					state = 2
				case elHasClass(m, "tc-shell__side"):
					if state < 2 {
						bad = true
					}
					state = 3
				}
			})
			if !sawBody {
				bad = true
			}
		})
		if bad {
			return fmt.Errorf("%s: shell must place its zones: top, rail, page, side", widget)
		}
		return nil
	})
}

func checkInvStepsOneCurrent(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		// «Текущий шаг — один»: exactly one step is current
		if strings.Count(h, `aria-current="step"`) != 1 {
			return fmt.Errorf("%s: steps must mark exactly one current step", widget)
		}
		return nil
	})
}

func checkInvTableColumnKind(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		if strings.Contains(h, "tc-table__grid") && !strings.Contains(h, "tc-table__th--") {
			return fmt.Errorf("%s: table columns must declare kind", widget)
		}
		return nil
	})
}

func checkInvTableScrollable(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		if strings.Contains(h, "tc-table__grid") && !strings.Contains(h, `class="tc-table"`) {
			return fmt.Errorf("%s: table must scroll inside tc-table wrapper", widget)
		}
		return nil
	})
}

func checkInvTagNotEditable(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		if strings.Contains(h, "contenteditable") {
			return fmt.Errorf("%s: tag must not be editable in place", widget)
		}
		return nil
	})
}

func checkInvThumbPlaceholder(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		if !strings.Contains(h, "tc-thumb") {
			return fmt.Errorf("%s: thumb must always occupy space", widget)
		}
		return nil
	})
}

func checkInvThumbIconFallback(widget string, html []string, _ string) error {
	for _, h := range html {
		if strings.Contains(h, "tc-thumb--icon") && !strings.Contains(h, "tc-thumb__icon") {
			return fmt.Errorf("%s: icon thumb must render fallback icon", widget)
		}
	}
	return nil
}

func checkInvTickrowCountOptional(widget string, html []string, _ string) error {
	for _, h := range html {
		if strings.Contains(h, "tc-tickrow") && strings.Contains(h, "tc-num--unknown") && !strings.Contains(h, `aria-hidden="true"`) {
			return fmt.Errorf("%s: absent tickrow count must hide unknown num", widget)
		}
	}
	return nil
}

func checkInvTileHasName(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		if !strings.Contains(h, "tc-tile__name") {
			return fmt.Errorf("%s: tile must show name", widget)
		}
		return nil
	})
}

func checkInvTopBrandOnce(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		nodes, err := fragNodes(h)
		if err != nil {
			return fmt.Errorf("%s: %v", widget, err)
		}
		// «Знак — один и первый, после кнопки рейла на телефоне»: one brand,
		// and it leads the bar
		var bad bool
		eachEl(nodes, func(n *xhtml.Node) {
			if !elHasClass(n, "tc-top") {
				return
			}
			var brands, lead int
			place := 0
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Type != xhtml.ElementNode {
					continue
				}
				place++
				if elHasClass(c, "tc-brand") {
					brands++
					if place > 2 {
						bad = true
					}
				}
				if elHasClass(c, "tc-nav__all") {
					lead++
				}
			}
			if brands != 1 || lead > 1 {
				bad = true
			}
		})
		if bad {
			return fmt.Errorf("%s: top must render its brand once and first", widget)
		}
		return nil
	})
}

func checkInvTreeOneChosen(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		if strings.Count(h, "is-chosen") > 1 {
			return fmt.Errorf("%s: tree must have at most one chosen node", widget)
		}
		return nil
	})
}

func checkInvUsermenuOpenState(widget string, html []string, _ string) error {
	for _, h := range html {
		if strings.Contains(h, "is-open") && !strings.Contains(h, `aria-expanded="true"`) {
			return fmt.Errorf("%s: open usermenu must expose expanded state", widget)
		}
	}
	return nil
}

func extractBetween(h, startMarker, endMarker string) string {
	start := strings.Index(h, startMarker)
	if start < 0 {
		return ""
	}
	rest := h[start:]
	open := strings.Index(rest, ">")
	if open < 0 {
		return ""
	}
	close := strings.Index(rest[open:], endMarker)
	if close < 0 {
		return ""
	}
	return strings.TrimSpace(rest[open+1 : open+close])
}

// checkInvDropDisabledTrigger: a disabled trigger stays a button and opens
// nothing (Carrel's task 312) — the browser ignores disabled on a summary.
// The attribute is read as an attribute: «disabled» inside a title or another
// value is not one.
func checkInvDropDisabledTrigger(widget string, html []string, _ string) error {
	return forEachHTML(widget, html, func(h string) error {
		var bad bool
		forEachHTMLStartTag(h, func(name string, attrs map[string]string) {
			if name != "summary" {
				return
			}
			if _, off := attrs["disabled"]; off {
				bad = true
			}
		})
		if bad {
			return fmt.Errorf("%s: a disabled trigger must stay a button, not a summary", widget)
		}
		return nil
	})
}
