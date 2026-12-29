package gate

import (
	"fmt"
	"strings"
)

// invariantBindings maps each widget to executable checks for its invariant clauses
// (semicolon-separated in L-3.2 «Инварианты»). Order matches clause order.
var invariantBindings = map[string][]string{
	"Msg":          {"gate:enumerations", "gate:widget-fragments"},
	"Diag":         {"gate:widget-fragments", "gate:widget-fragments", "gate:inv-diag-collapsed-default"},
	"Danger":       {"gate:widget-fragments", "gate:widget-fragments", "gate:widget-fragments"},
	"Meter":        {"gate:typed-input", "gate:widget-fragments", "gate:inv-meter-has-value"},
	"Runbar":       {"gate:widget-fragments", "gate:widget-fragments", "gate:widget-fragments", "gate:widget-fragments", "gate:widget-fragments", "gate:inv-runbar-meter-hidden-idle"},
	"Notices":      {"gate:widget-fragments", "gate:widget-fragments", "gate:widget-fragments"},
	"Queue":        {"gate:widget-fragments", "gate:widget-fragments", "gate:widget-fragments", "gate:inv-queue-meter", "gate:inv-queue-question"},
	"Stat":         {"gate:typed-input", "gate:widget-fragments"},
	"Stats":        {"gate:css-from-mockup", "gate:widget-fragments", "gate:inv-stats-no-wrap"},
	"Steps":        {"gate:typed-input", "gate:widget-fragments", "gate:widget-fragments", "gate:inv-steps-one-current"},
	"Diff":         {"gate:container-pairs", "gate:widget-fragments", "gate:widget-fragments", "gate:inv-diff-one-chosen", "gate:inv-diff-options-column"},
	"Empty":        {"gate:widget-fragments", "gate:enumerations", "gate:widget-fragments"},
	"Thumb":        {"gate:enumerations", "gate:widget-fragments", "gate:inv-thumb-icon-fallback", "gate:inv-thumb-placeholder"},
	"Tile":         {"gate:css-from-mockup", "gate:widget-fragments", "gate:inv-tile-has-name"},
	"Grid":         {"gate:container-pairs", "gate:widget-fragments", "gate:inv-grid-tiles", "gate:inv-grid-uniform"},
	"Board":        {"gate:container-pairs", "gate:widget-fragments"},
	"Faces":        {"gate:container-pairs", "gate:widget-fragments"},
	"Mosaic":       {"gate:container-pairs", "gate:widget-fragments"},
	"Pad":          {"gate:css-from-mockup", "gate:widget-fragments"},
	"Fields":       {"gate:widget-fragments", "gate:enumerations", "gate:widget-fragments", "gate:inv-fields-dl-structure"},
	"Sec":          {"gate:widget-fragments", "gate:css-from-mockup", "gate:widget-fragments"},
	"Card":         {"gate:enumerations", "gate:container-pairs", "gate:widget-fragments"},
	"Table":        {"gate:enumerations", "gate:css-from-mockup", "gate:widget-fragments", "gate:inv-table-column-kind", "gate:inv-table-scrollable", "gate:table-number-columns"},
	"Docmeta":      {"gate:widget-fragments", "gate:widget-fragments", "gate:widget-fragments", "gate:inv-docmeta-sections"},
	"Prose":        {"gate:css-from-mockup", "gate:enumerations", "gate:widget-fragments"},
	"Doc":          {"gate:widget-fragments", "gate:container-pairs", "gate:widget-fragments"},
	"Docbar":       {"browser:bar-one-row", "gate:widget-fragments", "gate:widget-fragments", "gate:inv-docbar-actions", "gate:inv-docbar-dirty-flag"},
	"Menu":         {"gate:a11y", "gate:enumerations", "gate:widget-fragments"},
	"Drop":         {"gate:widget-fragments", "gate:widget-fragments", "gate:widget-fragments", "gate:inv-drop-disabled-trigger"},
	"Sheet":        {"gate:widget-fragments", "gate:widget-fragments", "gate:enumerations", "gate:widget-fragments"},
	"Scrim":        {"gate:container-pairs", "gate:enumerations", "gate:widget-fragments"},
	"Overlay":      {"gate:container-pairs", "gate:widget-fragments"},
	"Dialog":       {"gate:enumerations", "gate:widget-fragments", "gate:widget-fragments"},
	"Auth":         {"gate:container-pairs", "gate:widget-fragments"},
	"Page":         {"gate:container-pairs", "gate:enumerations", "gate:widget-fragments"},
	"Head":         {"gate:widget-fragments", "gate:widget-fragments", "gate:enumerations", "gate:widget-fragments", "gate:inv-head-title"},
	"Bar":          {"browser:bar-one-row", "gate:widget-fragments", "gate:widget-fragments"},
	"Main":         {"gate:css-from-mockup", "gate:widget-fragments", "gate:widget-fragments"},
	"Side":         {"gate:css-from-mockup", "browser:esc-layers", "gate:widget-fragments"},
	"Shell":        {"gate:widget-fragments", "gate:css-from-mockup", "gate:widget-fragments", "gate:inv-rail-foot", "gate:inv-shell-four-zones"},
	"Brand":        {"gate:a11y", "gate:widget-fragments", "gate:inv-brand-no-dup-word", "gate:inv-brand-single-mark"},
	"Search":       {"gate:a11y", "gate:enumerations", "gate:widget-fragments", "gate:inv-search-no-empty-submit", "gate:inv-search-popover-below"},
	"UserMenu":     {"gate:widget-fragments", "gate:widget-fragments", "gate:inv-usermenu-open-state"},
	"Emblem":       {"gate:widget-fragments", "gate:a11y", "gate:widget-fragments"},
	"Split":        {"gate:container-pairs", "gate:widget-fragments"},
	"Zone":         {"gate:container-pairs", "gate:widget-fragments"},
	"Crumbs":       {"gate:widget-fragments", "gate:widget-fragments", "gate:crumbs-last-not-link"},
	"Acts":         {"gate:widget-fragments", "gate:widget-fragments"},
	"Nav":          {"gate:typed-input", "gate:a11y", "gate:widget-fragments", "gate:inv-nav-one-current"},
	"RailSec":      {"gate:widget-fragments", "gate:widget-fragments", "gate:widget-fragments"},
	"RailStatus":   {"gate:widget-fragments", "gate:widget-fragments", "gate:widget-fragments"},
	"RailFoot":     {"gate:widget-fragments", "gate:widget-fragments", "gate:widget-fragments", "gate:inv-railfoot-build"},
	"Top":          {"gate:widget-fragments", "gate:widget-fragments", "gate:widget-fragments", "gate:inv-top-brand-once"},
	"TickRow":      {"gate:a11y", "gate:enumerations", "gate:widget-fragments", "gate:inv-tickrow-count-optional"},
	"Skel":         {"gate:enumerations", "gate:widget-fragments"},
	"Tree":         {"gate:enumerations", "gate:typed-input", "gate:widget-fragments", "gate:inv-tree-one-chosen"},
	"List":         {"gate:container-pairs", "gate:widget-fragments", "gate:inv-list-empty-action"},
	"TimeRow":      {"gate:container-pairs", "gate:widget-fragments", "gate:widget-fragments", "gate:inv-row-mark", "gate:inv-row-menu-in-tail"},
	"ColumnRow":    {"gate:widget-fragments", "gate:widget-fragments", "gate:widget-fragments", "gate:inv-row-mark", "gate:inv-row-menu-in-tail"},
	"SkelRow":      {"gate:container-pairs", "gate:widget-fragments", "gate:widget-fragments", "gate:inv-row-mark", "gate:inv-row-menu-in-tail"},
	"FaceRow":      {"gate:container-pairs", "gate:widget-fragments", "gate:widget-fragments", "gate:inv-row-mark", "gate:inv-row-menu-in-tail"},
	"FindRow":      {"gate:container-pairs", "gate:widget-fragments", "gate:widget-fragments", "gate:inv-row-mark", "gate:inv-row-menu-in-tail"},
	"LinkedRow":    {"gate:container-pairs", "gate:widget-fragments", "gate:inv-row-mark", "gate:inv-row-menu-in-tail"},
	"ExcerptRow":   {"gate:container-pairs", "gate:widget-fragments", "gate:widget-fragments", "gate:inv-row-mark", "gate:inv-row-menu-in-tail"},
	"BriefRow":     {"gate:widget-fragments", "gate:widget-fragments", "gate:inv-row-mark", "gate:inv-row-menu-in-tail"},
	"DueRow":       {"gate:widget-fragments", "gate:container-pairs", "gate:widget-fragments", "gate:inv-row-mark", "gate:inv-row-menu-in-tail"},
	"MailRow":      {"gate:a11y", "gate:widget-fragments", "gate:inv-row-mark", "gate:inv-row-menu-in-tail"},
	"SlimRow":      {"gate:a11y", "gate:widget-fragments", "gate:inv-row-mark", "gate:inv-row-menu-in-tail"},
	"PhoneRow":     {"gate:widget-fragments", "gate:a11y", "gate:widget-fragments", "gate:inv-row-mark", "gate:inv-row-menu-in-tail"},
	"tc-push":      {"gate:widget-fragments", "gate:widget-fragments"},
	"tc-grow":      {"gate:widget-fragments", "gate:widget-fragments"},
	"tc-stack":     {"gate:enumerations", "gate:widget-fragments"},
	"tc-line":      {"gate:enumerations", "gate:widget-fragments", "gate:widget-fragments"},
	"tc-q":         {"gate:widget-fragments", "gate:a11y", "gate:widget-fragments"},
	"Area":         {"gate:widget-fragments", "gate:widget-fragments", "gate:widget-fragments"},
	"TagInput":     {"gate:container-pairs", "gate:widget-fragments"},
	"Filter":       {"gate:widget-fragments", "gate:widget-fragments"},
	"Pick":         {"gate:widget-fragments", "gate:widget-fragments", "gate:widget-fragments"},
	"Input":        {"gate:widget-fragments", "gate:enumerations", "gate:a11y", "gate:widget-fragments"},
	"tc-plain":     {"gate:widget-fragments", "gate:widget-fragments"},
	"tc-mono":      {"gate:enumerations", "gate:widget-fragments"},
	"tc-say":       {"gate:css-from-mockup", "gate:widget-fragments"},
	"tc-dim":       {"gate:widget-fragments", "gate:enumerations", "gate:widget-fragments"},
	"tc-avatar":    {"gate:widget-fragments", "gate:enumerations", "gate:widget-fragments", "gate:inv-avatar-not-empty", "gate:inv-avatar-square"},
	"tc-badge":     {"gate:inv-badge-has-text", "gate:inv-badge-not-link", "gate:widget-fragments"},
	"tc-btn":       {"gate:enumerations", "gate:a11y", "gate:widget-fragments"},
	"tc-post":      {"gate:widget-fragments", "gate:widget-fragments"},
	"tc-check":     {"gate:enumerations", "gate:a11y", "gate:widget-fragments"},
	"tc-checkform": {"gate:widget-fragments", "gate:widget-fragments", "gate:widget-fragments", "gate:widget-fragments"},
	"tc-barform":   {"gate:widget-fragments", "gate:widget-fragments", "gate:widget-fragments", "gate:widget-fragments"},
	"tc-close":     {"gate:a11y", "gate:widget-fragments"},
	"tc-field":     {"gate:enumerations", "gate:a11y", "gate:widget-fragments"},
	"tc-form":      {"gate:widget-fragments", "gate:enumerations", "gate:widget-fragments"},
	"tc-formfoot":  {"gate:widget-fragments", "gate:widget-fragments"},
	"tc-fset":      {"gate:container-pairs", "gate:widget-fragments", "gate:widget-fragments", "gate:inv-fset-rubric"},
	"tc-in":        {"gate:a11y", "gate:a11y"},
	"tc-kbd":       {"gate:inv-kbd-not-button", "gate:widget-fragments"},
	"tc-mark":      {"gate:no-inline", "gate:enumerations", "gate:widget-fragments"},
	"tc-num":       {"gate:typed-input", "gate:widget-fragments", "gate:inv-num-unknown-hidden"},
	"tc-range":     {"gate:widget-fragments", "gate:widget-fragments", "gate:inv-range-field-width", "gate:range-order"},
	"tc-rubric":    {"gate:widget-fragments", "gate:widget-fragments", "gate:widget-fragments", "gate:inv-rubric-not-heading"},
	"tc-seg":       {"gate:widget-fragments", "gate:a11y", "gate:widget-fragments", "gate:seg-one-chosen"},
	"tc-segfold":   {"gate:widget-fragments", "gate:widget-fragments", "browser:bar-one-row", "gate:widget-fragments"},
	"tc-tag":       {"gate:inv-tag-not-editable", "gate:widget-fragments"},
	"tc-tick":      {"gate:a11y", "gate:enumerations", "gate:widget-fragments"},
}

func splitInvariantClauses(text string) []string {
	text = strings.TrimSpace(text)
	low := strings.ToLower(text)
	if text == "" || low == "нет" || strings.HasPrefix(low, "нет ") {
		return nil
	}
	parts := strings.Split(text, ";")
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func checkRefValid(ref string) bool {
	switch {
	case strings.HasPrefix(ref, "gate:"):
		name := strings.TrimPrefix(ref, "gate:")
		if isRunnableInvGate(name) {
			return true
		}
		return gateImplemented(Name(name))
	case strings.HasPrefix(ref, "browser:"):
		name := strings.TrimPrefix(ref, "browser:")
		for _, c := range browserChecks {
			if c == name {
				return true
			}
		}
		return false
	case strings.HasPrefix(ref, "todo:"):
		return false
	case ref == "widget:smoke":
		return false
	default:
		return false
	}
}

// CheckInvariantCoverage ensures every invariant clause has a named executable check.
func CheckInvariantCoverage(widgetDir string, catalog []CatalogEntry) error {
	widgets, err := LoadWidgets(widgetDir)
	if err != nil {
		return err
	}
	var problems []string
	todos := 0
	for goType, spec := range widgets {
		name := spec.Name
		clauses := splitInvariantClauses(spec.Sections["Инварианты"])
		if len(clauses) == 0 {
			continue
		}
		// A binding names the Go type when a block has several (tc-in).
		checks, ok := invariantBindings[goType]
		if !ok {
			checks, ok = invariantBindings[name]
		}
		if !ok {
			problems = append(problems, name+": no invariant bindings")
			continue
		}
		// A list may carry the widget's markup invariants beyond its clauses:
		// one clause can need several checks («В сетке только плитки»).
		if len(checks) < len(clauses) {
			problems = append(problems, fmt.Sprintf("%s: %d clauses, %d checks", name, len(clauses), len(checks)))
			continue
		}
		for i, ref := range checks {
			if strings.HasPrefix(ref, "todo:") {
				todos++
				continue
			}
			if !checkRefValid(ref) {
				problems = append(problems, fmt.Sprintf("%s[%d]: unknown check %q", name, i, ref))
			}
		}
	}
	// Every markup invariant runs on the real catalog, whoever names it in the
	// bindings: 69 of 74 lived only in the bites (the review of 20.12.2026).
	for _, name := range RunnableInvGateNames() {
		if err := checkInvariantGate("gate:"+name, invGateWidget(name), catalog, widgetDir); err != nil {
			problems = append(problems, err.Error())
		}
	}
	if todos > maxInvariantTodos {
		problems = append(problems, fmt.Sprintf("%d todos exceed ceiling %d", todos, maxInvariantTodos))
	}
	if len(problems) > 0 {
		return fmt.Errorf("invariant-coverage: %s", strings.Join(problems, "; "))
	}
	return nil
}
