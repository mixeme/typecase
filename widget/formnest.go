package widget

// A form holds no form (the review of 20.12.2026): the rule lived in four
// places and each was incomplete — Form killed one nested case, Dialog and
// Sheet searched their own output for the "<form" string (so any part with a
// form of its own silently demoted the whole sheet), Card did not look at
// all. opensForm is the one trait «часть — форма»; demoteForm is the one
// place a nested form stands down.

// opensForm says whether the part prints a <form> of its own or holds one
// that does.
func opensForm(p part) bool {
	switch v := p.(type) {
	case Form:
		return v.Action != "" || anyForm(v.Items)
	case Field:
		return v.Action != "" || anyForm(v.Parts)
	case SpacedField:
		return opensForm(v.Field)
	case Group:
		return anyForm(v.Items)
	case FieldSet:
		return v.Action != "" || anyForm(v.Items)
	case Template:
		return anyForm(v.Items)
	case FormCols:
		return anyForm(v.Items)
	case FormColumn:
		return anyForm(v.Items)
	case Card:
		return v.Action != "" || anyForm(v.Items)
	case Menu:
		return v.Action != "" || anyForm(v.Items)
	case Drop:
		return opensForm(v.Menu)
	case Dialog:
		return v.Action != "" || anyForm(v.Items)
	case Sheet:
		return v.Action != "" || anyForm(v.Head) || anyForm(v.Body) || anyForm(v.Foot)
	case SheetPick:
		return anyForm(v.List)
	case SheetFields:
		return anyForm(v.Items)
	case Sec:
		return anyForm(v.Items)
	case Doc:
		return v.Action != "" || anyForm(v.Items)
	case Docmeta:
		for _, sec := range v.Sections {
			if anyForm(sec.Items) {
				return true
			}
		}
		return false
	case CheckForm, BarForm, PostForm:
		return true
	case Diff:
		return v.Action != ""
	case Range:
		return v.Action != ""
	}
	return false
}

// anyForm says whether one of the parts opens a form.
func anyForm[T part](xs []T) bool {
	for _, x := range xs {
		if opensForm(x) {
			return true
		}
	}
	return false
}

// demoteForm returns the part with every form of its own and its parts'
// printed as the plain tag: the action is dropped, and with it the hidden
// sends of a field (they would go with the form around it).
func demoteForm(p part) part {
	switch v := p.(type) {
	case Form:
		v.Action, v.Fields = "", nil
		v.Items = demoteAll(v.Items)
		return v
	case Field:
		v.Action, v.Sends = "", nil
		v.Parts = demoteAll(v.Parts)
		return v
	case SpacedField:
		v.Field = demoteForm(v.Field).(Field)
		return v
	case Group:
		v.Items = demoteAll(v.Items)
		return v
	case FieldSet:
		v.Action, v.Fields = "", nil
		v.Items = demoteAll(v.Items)
		return v
	case Template:
		v.Items = demoteAll(v.Items)
		return v
	case FormCols:
		v.Items = demoteAll(v.Items)
		return v
	case FormColumn:
		v.Items = demoteAll(v.Items)
		return v
	case Card:
		v.Action, v.Fields = "", nil
		v.Items = demoteAll(v.Items)
		return v
	case Menu:
		v.Action, v.Hidden = "", nil
		v.Items = demoteAll(v.Items)
		return v
	case Drop:
		v.Menu = demoteForm(v.Menu).(Menu)
		return v
	case Diff:
		v.Action, v.Fields = "", nil
		return v
	case Range:
		v.Action, v.Hidden = "", nil
		return v
	case SheetPick:
		v.List = demoteAll(v.List)
		return v
	case SheetFields:
		v.Items = demoteAll(v.Items)
		return v
	case Sec:
		v.Items = demoteAll(v.Items)
		return v
	case Doc:
		v.Action = ""
		v.Items = demoteAll(v.Items)
		return v
	case Docmeta:
		secs := append([]DocmetaSec(nil), v.Sections...)
		for i, sec := range secs {
			sec.Items = demoteAll(sec.Items)
			secs[i] = sec
		}
		v.Sections = secs
		return v
	}
	return p
}

// demoteAll demotes every part of a list on a copy of it.
func demoteAll[T part](xs []T) []T {
	out := append([]T(nil), xs...)
	for i, x := range out {
		out[i] = demoteForm(x).(T)
	}
	return out
}
