package app

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// entryState is one item of the sheet's list editor: its text in a signal of
// its own, so an edit updates that field alone, and an id, so reordering moves
// the row with its text.
type entryState struct {
	ID   int
	Text *ui.Signal[string]
}

type sheetState struct {
	open *ui.Signal[bool]

	create        bool
	scope         Scope
	originalName  string
	originalValue string

	name      *ui.Signal[string]
	value     *ui.Signal[string]
	mode      *ui.Signal[int] // 0 text, 1 list
	entries   *ui.Signal[[]entryState]
	nameError *ui.Signal[string]
	nextID    int
}

func (s *sheetState) init() {
	s.open = ui.NewSignal(false)
	s.name = ui.NewSignal("")
	s.value = ui.NewSignal("")
	s.mode = ui.NewSignal(0)
	s.entries = ui.NewSignalFunc([]entryState(nil), nil)
	s.nameError = ui.NewSignal("")
}

func (s *sheetState) reset() {
	s.nameError.Set("")
	s.nextID = 0
}

func (s *sheetState) closeNow() {
	s.open.Set(false)
}

func (s *sheetState) setEntries(parts []string) {
	out := make([]entryState, 0, len(parts))
	for _, part := range parts {
		out = append(out, entryState{ID: s.nextID, Text: ui.NewSignal(part)})
		s.nextID++
	}
	s.entries.Set(out)
}

func (s *sheetState) entryTexts() []string {
	entries := s.entries.Get()
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.Text.Get()
	}
	return out
}

func (s *sheetState) moveEntry(id, delta int) {
	entries := append([]entryState(nil), s.entries.Get()...)
	for i := range entries {
		if entries[i].ID != id {
			continue
		}
		j := i + delta
		if j < 0 || j >= len(entries) {
			return
		}
		entries[i], entries[j] = entries[j], entries[i]
		s.entries.Set(entries)
		return
	}
}

func (s *sheetState) removeEntry(id int) {
	entries := s.entries.Get()
	out := make([]entryState, 0, len(entries))
	for _, e := range entries {
		if e.ID != id {
			out = append(out, e)
		}
	}
	if len(out) == 0 {
		out = []entryState{{ID: s.nextID, Text: ui.NewSignal("")}}
		s.nextID++
	}
	s.entries.Set(out)
}

func (s *sheetState) addEntry() {
	entries := append([]entryState(nil), s.entries.Get()...)
	entries = append(entries, entryState{ID: s.nextID, Text: ui.NewSignal("")})
	s.nextID++
	s.entries.Set(entries)
}

// List editing preserves empty items and whitespace. Display/search parsing
// deliberately lives separately: opening an editor must never rewrite a value.
func (s *sheetState) currentValue() string {
	if s.mode.Get() == 1 {
		return strings.Join(s.entryTexts(), ";")
	}
	return s.value.Get()
}

func (s *sheetState) syncValueMode() {
	if s.mode.Get() == 1 {
		s.setEntries(strings.Split(s.value.Get(), ";"))
	} else {
		s.value.Set(strings.Join(s.entryTexts(), ";"))
	}
}

func (a *App) sheetDirty() bool {
	s := &a.sheet
	if !s.open.Get() {
		return false
	}
	if s.create {
		return strings.TrimSpace(s.name.Get()) != "" || s.currentValue() != ""
	}
	return strings.TrimSpace(s.name.Get()) != s.originalName || s.currentValue() != s.originalValue
}

type batchState struct {
	open          *ui.Signal[bool]
	scope         Scope
	target        *ui.Signal[string]
	targetName    string
	originalValue string
	text          *ui.Signal[string]
}

func (b *batchState) init() {
	b.open = ui.NewSignal(false)
	b.target = ui.NewSignal("")
	b.text = ui.NewSignal("")
}

func (b *batchState) closeNow() {
	b.open.Set(false)
}

func (a *App) batchDirty() bool {
	b := &a.batch
	return b.open.Get() && analyzeBatch(b.originalValue, b.text.Get()).hasChanges
}

// confirmDiscard is shared by editor navigation and native window closing.
// The continuation runs only after approval, or immediately for a clean editor.
func (a *App) confirmDiscard(dirty bool, title, message, confirm string, next func()) {
	if !dirty {
		next()
		return
	}
	a.setModal(&modalState{
		icon: iconInfo, title: title, message: message,
		confirm: confirm, cancel: "继续编辑", danger: true, onConfirm: next,
	})
}

func (a *App) closeBatch() {
	if !a.batch.open.Get() {
		return
	}
	a.confirmDiscard(a.batchDirty(), "放弃批量编辑？", "粘贴的内容还没有应用，离开后会丢失。", "放弃更改", func() { a.batch.closeNow() })
}

func (a *App) switchBatchTarget(name string) {
	b := &a.batch
	if !b.open.Get() || name == b.targetName {
		return
	}
	target, ok := a.findVariable(b.scope, name)
	if !ok {
		b.target.Set(b.targetName)
		return
	}
	apply := func() {
		b.targetName = target.Name
		b.originalValue = target.Value
		b.target.Set(target.Name)
		b.text.Set(batchTextFor(target.Value))
	}
	if !a.batchDirty() {
		apply()
		return
	}
	a.setModal(&modalState{
		icon: iconInfo, title: "切换变量？",
		message: "切换后，当前粘贴的内容不会保留。",
		confirm: "放弃并切换", cancel: "继续编辑", danger: true,
		onConfirm: apply,
		onCancel:  func() { b.target.Set(b.targetName) },
	})
}

func batchTextFor(value string) string {
	if value == "" {
		return ""
	}
	return strings.Join(splitValue(value), "\n")
}

// allowClose is also used for application quit, which emits window close events.
func (a *App) allowClose(closeWindow func()) bool {
	if !a.sheetDirty() && !a.batchDirty() {
		return true
	}
	a.confirmDiscard(true, "放弃更改并退出？", "尚有未保存的编辑，退出后会丢失。", "放弃并退出", func() {
		a.sheet.closeNow()
		a.batch.closeNow()
		closeWindow()
	})
	return false
}
