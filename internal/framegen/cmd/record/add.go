package main

import (
	"fmt"
	"go/ast"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"gitea.mixdep.ru/mix/typecase/internal/framegen"
)

// addRecords drafts and inserts records, as add.py did before it lived here:
//
//	go run ./internal/framegen/cmd/record -add s-dup-7:tc-btn:3:disabled …
//
// For each frame:class:n:state it drafts the n-th occurrence of the block,
// gives up the ids a record already holds, and puts the record on a line of
// its own beside the first record of the same widget type, with that
// record's helper. The record holds no number: it finds its occurrence by
// what it prints.
func addRecords(args []string) error {
	paths, err := filepath.Glob("internal/refs/*.go")
	if err != nil {
		return err
	}
	sort.Strings(paths)
	return addRecordsTo(paths, args, func(frame, class string, n int) (string, error) {
		return framegen.Record(".", frame, class, n)
	})
}

// addRecordsTo is addRecords over the record files it is given (the tests).
func addRecordsTo(paths []string, args []string, draft func(frame, class string, n int) (string, error)) error {
	claims := claimIDs(nil)
	ed := editor{}
	for _, a := range args {
		parts := strings.SplitN(a, ":", 4)
		if len(parts) != 4 {
			return fmt.Errorf("%s: want frame:class:n:state", a)
		}
		n, err := strconv.Atoi(parts[2])
		if err != nil {
			return fmt.Errorf("%s: %v", a, err)
		}
		frame, class, state := parts[0], parts[1], parts[3]
		expr, err := draft(frame, class, n)
		if err != nil {
			return fmt.Errorf("%s: %v", a, err)
		}
		expr, _ = dropClaimedID(expr, claims)
		typ := widgetType(expr)
		if typ == "" {
			return fmt.Errorf("%s: the draft is no widget: %.40s…", a, expr)
		}
		done := false
		for _, path := range paths {
			s, err := ed.load(path)
			if err != nil {
				return err
			}
			for _, c := range s.calls {
				helper, at, ok := beside(s, c, typ)
				if !ok {
					continue
				}
				rec := fmt.Sprintf("\t%s(%q, %s, %q, %q),\n", helper, state, expr, frame, class)
				s.edits = append(s.edits, edit{from: at, to: at, text: rec})
				fmt.Printf("added %s as %s in %s\n", a, helper, filepath.ToSlash(path))
				done = true
				break
			}
			if done {
				break
			}
		}
		if !done {
			return fmt.Errorf("%s: no record of %s to stand beside", a, typ)
		}
	}
	return ed.write()
}

// widgetType is the "w.Button" a draft starts with.
func widgetType(expr string) string {
	i := strings.IndexByte(expr, '{')
	if i <= 0 {
		return ""
	}
	typ := expr[:i]
	if strings.HasPrefix(typ, "w.") && strings.Count(typ, ".") == 1 {
		return typ
	}
	return ""
}

// beside finds where a new record of the same widget stands: the helper and
// the line start of the first record call whose fixture is of the type.
func beside(s *source, c *ast.CallExpr, typ string) (helper string, at int, ok bool) {
	if len(c.Args) < 4 {
		return "", 0, false
	}
	lit, isLit := c.Args[1].(*ast.CompositeLit)
	if !isLit {
		return "", 0, false
	}
	sel, isSel := lit.Type.(*ast.SelectorExpr)
	if !isSel || "w."+sel.Sel.Name != typ {
		return "", 0, false
	}
	id, isID := c.Fun.(*ast.Ident)
	if !isID {
		return "", 0, false
	}
	at = s.fset.Position(c.Pos()).Offset
	for at > 0 && s.src[at-1] != '\n' {
		at--
	}
	return id.Name, at, true
}
