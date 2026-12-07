package app

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
)

// ViewFilter selects which variables the table shows.
type ViewFilter int

const (
	ViewAll ViewFilter = iota
	ViewPath
	ViewMulti
	ViewRefs
)

func varKey(scope Scope, name string) string {
	return fmt.Sprintf("%d\x00%s", scope, strings.ToLower(name))
}

var refPattern = regexp.MustCompile(`%[^%\s]+%`)

func splitValue(value string) []string {
	if value == "" {
		return []string{""}
	}
	value = strings.ReplaceAll(value, "\r\n", "\n")
	var parts []string
	for p := range strings.FieldsFuncSeq(value, func(r rune) bool { return r == ';' || r == '\n' || r == '\r' }) {
		p = strings.TrimSpace(p)
		if p != "" {
			parts = append(parts, p)
		}
	}
	if len(parts) == 0 {
		return []string{""}
	}
	return parts
}

func isMultiValue(value string) bool {
	return len(splitValue(value)) > 1
}

func hasRef(value string) bool {
	return refPattern.MatchString(value)
}

func isListLike(name string) bool {
	switch strings.ToLower(name) {
	case "path", "psmodulepath", "pathext", "pythonpath", "classpath", "include", "lib", "cmakeprefixpath", "node_path":
		return true
	}
	return false
}

func isBatchEditable(v Variable) bool {
	return isMultiValue(v.Value) || isListLike(v.Name)
}

func (a *App) variables(scope Scope) []Variable {
	return a.vars.Get()[scope]
}

func (a *App) findVariable(scope Scope, name string) (Variable, bool) {
	for _, v := range a.variables(scope) {
		if strings.EqualFold(v.Name, name) {
			return v, true
		}
	}
	return Variable{}, false
}

func (a *App) overlap(scope Scope, name string) int {
	// 0: none, 1: overridden by user (system view), 2: overrides system (user view)
	other := ScopeSystem
	if scope == ScopeSystem {
		other = ScopeUser
	}
	if _, ok := a.findVariable(other, name); !ok {
		return 0
	}
	if scope == ScopeUser {
		return 2
	}
	return 1
}

// filtered returns the variables of scope that pass the current filter and
// query, sorted. It reads the filter, query and sort signals, so a binding or
// memo reading it follows them.
func (a *App) filtered(scope Scope) []Variable {
	vars := append([]Variable(nil), a.variables(scope)...)
	switch a.filter.Get() {
	case ViewPath:
		filtered := vars[:0]
		for _, v := range vars {
			if strings.EqualFold(v.Name, "Path") {
				filtered = append(filtered, v)
			}
		}
		vars = filtered
	case ViewMulti:
		filtered := vars[:0]
		for _, v := range vars {
			if isMultiValue(v.Value) {
				filtered = append(filtered, v)
			}
		}
		vars = filtered
	case ViewRefs:
		filtered := vars[:0]
		for _, v := range vars {
			if hasRef(v.Value) {
				filtered = append(filtered, v)
			}
		}
		vars = filtered
	}
	if q := strings.TrimSpace(a.query.Get()); q != "" {
		q = strings.ToLower(q)
		filtered := vars[:0]
		for _, v := range vars {
			if strings.Contains(strings.ToLower(v.Name), q) || strings.Contains(strings.ToLower(v.Value), q) {
				filtered = append(filtered, v)
			}
		}
		vars = filtered
	}
	desc := a.sortDesc.Get()
	sort.SliceStable(vars, func(i, j int) bool {
		ai, aj := strings.ToLower(vars[i].Name), strings.ToLower(vars[j].Name)
		if desc {
			return ai > aj
		}
		return ai < aj
	})
	return vars
}

// rows returns the rows the active scope shows, reading the signals that
// decide them.
func (a *App) rows() []Variable {
	return a.filtered(a.scope.Get())
}

func (a *App) scopeCount(scope Scope) int {
	return len(a.variables(scope))
}

func (a *App) multiCount(scope Scope) int {
	n := 0
	for _, v := range a.variables(scope) {
		if isMultiValue(v.Value) {
			n++
		}
	}
	return n
}

func (a *App) refCount(scope Scope) int {
	n := 0
	for _, v := range a.variables(scope) {
		if hasRef(v.Value) {
			n++
		}
	}
	return n
}

func (a *App) batchTargets(scope Scope) []Variable {
	var out []Variable
	for _, v := range a.variables(scope) {
		if isBatchEditable(v) {
			out = append(out, v)
		}
	}
	return out
}

func (a *App) checkedCount() int {
	n := 0
	prefix := fmt.Sprintf("%d\x00", a.scope.Get())
	for _, k := range a.checked.Keys() {
		if strings.HasPrefix(k, prefix) {
			n++
		}
	}
	return n
}

func (a *App) isChecked(v Variable) bool {
	return a.checked.Has(v.Key(a.scope.Get()))
}

func (a *App) setChecked(v Variable, on bool) {
	a.checked.Set(v.Key(a.scope.Get()), on)
}

func (a *App) clearChecked() {
	prefix := fmt.Sprintf("%d\x00", a.scope.Get())
	var keep []string
	for _, k := range a.checked.Keys() {
		if !strings.HasPrefix(k, prefix) {
			keep = append(keep, k)
		}
	}
	a.checked.Replace(keep...)
}

func (a *App) expandKey(scope Scope, name string) string {
	return varKey(scope, name)
}

func (a *App) isExpanded(scope Scope, name string) bool {
	return a.expanded.Has(a.expandKey(scope, name))
}

func (a *App) toggleExpanded(scope Scope, name string) {
	a.expanded.Toggle(a.expandKey(scope, name))
}

func (a *App) expand(scope Scope, name string) {
	a.expanded.Add(a.expandKey(scope, name))
}

func (a *App) collapse(scope Scope, name string) {
	a.expanded.Delete(a.expandKey(scope, name))
}

func (a *App) selection(scope Scope) *ui.Signal[string] {
	if scope == ScopeSystem {
		return a.selSystem
	}
	return a.selUser
}

// focusName selects the row of name in scope, if it shows.
func (a *App) focusName(scope Scope, name string) {
	for _, v := range a.filtered(scope) {
		if strings.EqualFold(v.Name, name) {
			a.selection(scope).Set(v.Key(scope))
			return
		}
	}
	a.selection(scope).Set("")
}

func (a *App) focusValue() int {
	scope := a.scope.Get()
	key := a.selection(scope).Get()
	for i, v := range a.filtered(scope) {
		if v.Key(scope) == key {
			return i
		}
	}
	return -1
}

func (a *App) setFocus(v int) {
	rows := a.filtered(a.scope.Get())
	if v >= 0 && v < len(rows) {
		a.selection(a.scope.Get()).Set(rows[v].Key(a.scope.Get()))
	} else {
		a.selection(a.scope.Get()).Set("")
	}
}

// selectedRow returns the row the list has chosen.
func (a *App) selectedRow() (Variable, bool) {
	scope := a.scope.Get()
	key := a.selection(scope).Get()
	for _, v := range a.filtered(scope) {
		if v.Key(scope) == key {
			return v, true
		}
	}
	return Variable{}, false
}
