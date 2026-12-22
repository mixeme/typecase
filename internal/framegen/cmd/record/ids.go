package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"

	"gitea.mixdep.ru/mix/typecase/internal/gate"
	"gitea.mixdep.ru/mix/typecase/internal/refs"
)

// The unique-ids gate counts every id of the catalog page at once: a draft
// may not put an id in a record when another record already holds it (the
// s-notes-3 pitfall — a refresh put `ID: "note-main"` back and the page had
// it twice, so it was cut out by hand after every full refresh). A form's or
// a template's id is exempt — the same form shows alone and in its dialog
// (gate.ClashingIDs). So the first record in entry order keeps the id, and
// the drafts that follow drop theirs.

// exemptID is a widget whose id is a form's or a template's, wherever the
// widget prints it (w.Form and w.PostForm print <form id>, w.Template a
// <template id>).
var exemptID = map[string]bool{"Form": true, "PostForm": true, "Template": true}

// claimIDs takes up the ids the entries already show, of every record but
// the ones named in skip: their drafts speak for themselves.
func claimIDs(skip map[refs.Pos]bool) map[string]bool {
	return claimIDsOf(refs.Entries, skip)
}

// claimIDsOf is claimIDs over a table of records of its own (the tests).
func claimIDsOf(entries []refs.Entry, skip map[refs.Pos]bool) map[string]bool {
	claims := map[string]bool{}
	for _, e := range entries {
		if skip[e.Pos] {
			continue
		}
		claimOld(claims, e)
	}
	return claims
}

// claimOld takes up the ids of a record that keeps the fixture it has: one
// the run does not redraft, or one the run refused — later drafts may not
// take its id either.
func claimOld(claims map[string]bool, e refs.Entry) {
	for _, id := range gate.ClashingIDs(e.Fixture.Render()) {
		claims[id] = true
	}
}

// dropClaimedID cuts every ID of the draft that claims holds — the widget's
// field is the element's id attribute — and takes up the ones that stay, so
// one run's drafts do not clash with each other either. Forms and templates
// keep theirs whatever claims holds. It reports the ids it cut.
func dropClaimedID(expr string, claims map[string]bool) (string, []string) {
	fset := token.NewFileSet()
	node, err := parser.ParseExprFrom(fset, "draft.go", expr, 0)
	if err != nil {
		return expr, nil
	}
	root, ok := node.(*ast.CompositeLit)
	if !ok {
		return expr, nil
	}
	var cuts []edit
	var dropped []string
	var walk func(lit *ast.CompositeLit)
	walk = func(lit *ast.CompositeLit) {
		typ := ""
		if sel, ok := lit.Type.(*ast.SelectorExpr); ok {
			typ = sel.Sel.Name
		}
		for _, elt := range lit.Elts {
			if inner, ok := elt.(*ast.CompositeLit); ok {
				walk(inner)
				continue
			}
			kv, ok := elt.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			if v, ok := kv.Value.(*ast.CompositeLit); ok {
				walk(v)
			}
			id, ok := kv.Key.(*ast.Ident)
			if !ok || id.Name != "ID" {
				continue
			}
			lit, ok := kv.Value.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				continue
			}
			s, err := strconv.Unquote(lit.Value)
			if err != nil || exemptID[typ] {
				continue
			}
			if claims[s] {
				cuts = append(cuts, edit{from: fset.Position(kv.Pos()).Offset, to: fset.Position(kv.End()).Offset})
				dropped = append(dropped, s)
				continue
			}
			claims[s] = true
		}
	}
	walk(root)
	out := expr
	for i := len(cuts) - 1; i >= 0; i-- {
		from, to := cuts[i].from, cuts[i].to
		// The field goes with its comma: the one after it, else the one before.
		if to+2 <= len(out) && out[to:to+2] == ", " {
			to += 2
		} else if from >= 2 && out[from-2:from] == ", " {
			from -= 2
		}
		out = out[:from] + out[to:]
	}
	return out, dropped
}
