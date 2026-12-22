package gate

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gitea.mixdep.ru/mix/typecase/internal/mockcss/cut"
)

// CheckCSSFromMockup fails when css/typecase.css is not the mockup's
// <style data-tc> block byte for byte (Р-20), or icons/sprite.svg not its
// sprite. They are the generated files in the repository; this gate is why
// they cannot drift unnoticed.
func CheckCSSFromMockup(p ModulePaths) error {
	want, err := cut.FromRoot(p.Root)
	if err != nil {
		return fmt.Errorf("css-from-mockup: %w", err)
	}
	got, err := os.ReadFile(filepath.Join(p.Root, filepath.FromSlash(cut.Target)))
	if err != nil {
		return fmt.Errorf("css-from-mockup: %w", err)
	}
	if err := compareCut(cut.Target, want, string(got)); err != nil {
		return err
	}
	wantSprite, err := cut.SpriteFromRoot(p.Root)
	if err != nil {
		return fmt.Errorf("css-from-mockup: %w", err)
	}
	gotSprite, err := os.ReadFile(filepath.Join(p.Root, filepath.FromSlash(cut.SpriteTarget)))
	if err != nil {
		return fmt.Errorf("css-from-mockup: %w", err)
	}
	if err := compareCut(cut.SpriteTarget, wantSprite, string(gotSprite)); err != nil {
		return err
	}
	return CheckNoForeignCSS(p.Root)
}

func compareCut(target, want, got string) error {
	if want == got {
		return nil
	}
	n := len(want)
	if len(got) < n {
		n = len(got)
	}
	at := n
	for i := 0; i < n; i++ {
		if want[i] != got[i] {
			at = i
			break
		}
	}
	line := 1
	for i := 0; i < at && i < len(want); i++ {
		if want[i] == '\n' {
			line++
		}
	}
	return fmt.Errorf("css-from-mockup: %s differs from its cut of the mockup at byte %d (line %d); run go generate ./css",
		target, at, line)
}

// selectorSubject is the last compound of a selector: what the rule styles.
var (
	cssCommentRe = regexp.MustCompile(`(?s)/\*.*?\*/`)
	cssRuleRe    = regexp.MustCompile(`([^{}@;]+)\{`)
	parenRe      = regexp.MustCompile(`\([^()]*\)`)
	tcSubjectRe  = regexp.MustCompile(`\.tc-[a-z0-9_-]+`)
)

// foreignUICSS returns the rules of a stylesheet whose subject is a class of
// the library: CSS of the interface written outside css/.
func foreignUICSS(css string) []string {
	css = cssCommentRe.ReplaceAllString(css, "")
	var bad []string
	for _, m := range cssRuleRe.FindAllStringSubmatch(css, -1) {
		for _, sel := range splitTopCommas(m[1]) {
			chain := splitSelCompounds(strings.TrimSpace(sel))
			if len(chain) == 0 {
				continue
			}
			if subjectHasWidget(chain[len(chain)-1].c) {
				bad = append(bad, strings.TrimSpace(m[1]))
				break
			}
		}
	}
	return bad
}

// splitTopCommas splits a selector list on its own commas: the commas inside
// :is(...) and :where(...) arguments are not breaks (the review of
// 20.12.2026).
func splitTopCommas(s string) []string {
	var out []string
	depth := 0
	start := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(', '[':
			depth++
		case ')', ']':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				out = append(out, s[start:i])
				start = i + 1
			}
		}
	}
	return append(out, s[start:])
}

// subjectHasWidget says whether the subject of a selector carries a class of
// the library: its own classes and those of its :is/:where arguments — not
// the words of an attribute's value.
func subjectHasWidget(c mockupSelCompound) bool {
	for _, cl := range c.classes {
		if strings.HasPrefix(cl, "tc-") {
			return true
		}
	}
	for _, a := range c.alts {
		if subjectHasWidget(a) {
			return true
		}
	}
	return false
}

// CheckNoForeignCSS fails when a stylesheet of the module outside css/ styles
// a widget of the library: the interface's CSS is the mockup's cut and only
// that. Pages that show widgets — the catalog, the demo
// screens — may lay out their own boxes around them, not the widgets.
func CheckNoForeignCSS(root string) error {
	var bad []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			switch {
			case rel == ".git", rel == "css", rel == "docs", rel == "dev", strings.HasSuffix(rel, "/testdata"), rel == "node_modules":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(rel, ".css") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, r := range foreignUICSS(string(data)) {
			bad = append(bad, rel+": "+r)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("css-from-mockup: %w", err)
	}
	if len(bad) > 0 {
		return fmt.Errorf("css-from-mockup: interface CSS outside css/: %s", strings.Join(bad, "; "))
	}
	return nil
}
