package gate

import (
	"regexp"
	"strings"
)

var (
	buttonBlockRe = regexp.MustCompile(`(?is)<button\b[^>]*>.*?</button>`)
	btnLinkRe     = regexp.MustCompile(`(?is)<a\b[^>]*class="[^"]*\btc-btn\b[^"]*"[^>]*>.*?</a>`)
	linkRe        = regexp.MustCompile(`(?is)<a\b[^>]*>.*?</a>`)
	inputTagRe    = regexp.MustCompile(`<(?:input|textarea|select)\b[^>]*>`)
	ariaLabelRe   = regexp.MustCompile(`aria-label="([^"]*)"`)
	attrIDRe      = regexp.MustCompile(`\sid="([^"]+)"`)
	altRe         = regexp.MustCompile(`\balt="([^"]*)"`)
	valueRe       = regexp.MustCompile(`\bvalue="([^"]*)"`)
	valueIsNameRe = regexp.MustCompile(`\btype="(?:submit|button|reset)"`)
	labelTextRe   = regexp.MustCompile(`tc-(?:btn|menu|usermenu|tree|chip)__label">([^<]+)</`)
	buttonBodyRe  = regexp.MustCompile(`(?is)<(?:button|a)\b[^>]*>(.*)</(?:button|a)>`)
	tagStripRe    = regexp.MustCompile(`<[^>]*>`)
)

func eachControl(html string, re *regexp.Regexp, fn func(tag string) bool) {
	for _, m := range re.FindAllString(html, -1) {
		if !fn(m) {
			return
		}
	}
}

func buttonHasAccessibleName(buttonHTML string) bool {
	if m := ariaLabelRe.FindStringSubmatch(buttonHTML); m != nil && strings.TrimSpace(m[1]) != "" {
		return true
	}
	if m := labelTextRe.FindStringSubmatch(buttonHTML); m != nil && strings.TrimSpace(m[1]) != "" {
		return true
	}
	if m := buttonBodyRe.FindStringSubmatch(buttonHTML); m != nil {
		body := strings.TrimSpace(tagStripRe.ReplaceAllString(m[1], ""))
		if body != "" {
			return true
		}
	}
	return false
}

func inputInsideLabel(html string, at int) bool {
	before := html[:at]
	return strings.LastIndex(before, "<label") > strings.LastIndex(before, "</label>")
}

func inputHasAccessibleName(html, tag string, at int) bool {
	if m := ariaLabelRe.FindStringSubmatch(tag); m != nil && strings.TrimSpace(m[1]) != "" {
		return true
	}
	if inputInsideLabel(html, at) {
		return true
	}
	if m := attrIDRe.FindStringSubmatch(tag); m != nil {
		id := m[1]
		if strings.Contains(html, `for="`+id+`"`) {
			return true
		}
	}
	if m := altRe.FindStringSubmatch(tag); m != nil && strings.TrimSpace(m[1]) != "" {
		return true
	}
	if m := valueRe.FindStringSubmatch(tag); m != nil && strings.TrimSpace(m[1]) != "" && valueIsNameRe.MatchString(tag) {
		return true
	}
	return false
}

func checkEntryA11y(html string) []string {
	var bad []string
	eachControl(html, buttonBlockRe, func(tag string) bool {
		if !buttonHasAccessibleName(tag) {
			bad = append(bad, "button")
		}
		return true
	})
	eachControl(html, btnLinkRe, func(tag string) bool {
		if !buttonHasAccessibleName(tag) {
			bad = append(bad, "button-link")
		}
		return true
	})
	eachControl(html, linkRe, func(tag string) bool {
		if btnLinkRe.MatchString(tag) {
			return true
		}
		if !buttonHasAccessibleName(tag) {
			bad = append(bad, "link")
		}
		return true
	})
	for _, loc := range inputTagRe.FindAllStringIndex(html, -1) {
		tag := html[loc[0]:loc[1]]
		if strings.Contains(tag, `type="hidden"`) {
			continue
		}
		if !inputHasAccessibleName(html, tag, loc[0]) {
			bad = append(bad, "field")
		}
	}
	return append(bad, nestedInteractive(html)...)
}

var interactiveHTML = map[string]bool{
	"a": true, "button": true, "input": true, "select": true, "textarea": true,
}

// nestedInteractive reports a control inside a link or a button: invalid HTML,
// and a press on the inner control also fires the outer one. A template's
// contents are not the button's: they wait inert for a script (the tag a
// suggestion adds, Carrel's task 77).
func nestedInteractive(html string) []string {
	var bad []string
	var inside func(outer, n *htmlNode)
	inside = func(outer, n *htmlNode) {
		if n.tag == "template" {
			return
		}
		if interactiveHTML[n.tag] {
			bad = append(bad, "nested-interactive "+describeNode(outer)+" > "+describeNode(n))
		}
		for _, k := range n.children {
			inside(outer, k)
		}
	}
	walkHTML(parseHTML(html), func(outer *htmlNode) {
		if outer.tag != "a" && outer.tag != "button" {
			return
		}
		for _, kid := range outer.children {
			inside(outer, kid)
		}
	})
	return bad
}

func describeNode(n *htmlNode) string {
	if len(n.class) == 0 {
		return n.tag
	}
	return n.tag + "." + n.class[0]
}
