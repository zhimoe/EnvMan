package app

import "testing"

func TestSheetPreservesValueAcrossModes(t *testing.T) {
	for _, value := range []string{"a;;b;", " a ; b ", "", ";;", "a\r\nb;c"} {
		t.Run(value, func(t *testing.T) {
			a, _ := newTestApp(t)
			a.openEdit(Variable{Name: "CUSTOM", Value: value}, true)
			if a.sheetDirty() || a.sheet.currentValue() != value {
				t.Fatalf("opening changed %q to %q", value, a.sheet.currentValue())
			}
			for _, mode := range []int{0, 1, 0, 1} {
				a.sheet.mode.Set(mode)
				a.sheet.syncValueMode()
				if a.sheetDirty() || a.sheet.currentValue() != value {
					t.Fatalf("mode %d changed value to %q", mode, a.sheet.currentValue())
				}
			}
			a.closeSheet()
			if a.sheet.open.Get() || a.modalOpen.Get() {
				t.Fatal("clean editor requested discard confirmation")
			}
		})
	}
}

func TestSheetListSavePreservesUntouchedItems(t *testing.T) {
	a, tt := newTestApp(t)
	backend := memoryBackend(t, a)
	backend.Replace(ScopeUser, []Variable{{Name: "CUSTOM", Value: " a ;;b;", Type: "REG_SZ"}})
	a.reload()
	v, _ := a.findVariable(ScopeUser, "CUSTOM")
	a.openEdit(v, true)
	a.saveSheet()
	if len(a.snapshots.Get()) != 0 {
		t.Fatal("unchanged save created backup")
	}
	a.sheet.entries.Peek()[2].Text.Set("changed")
	tt.Frame()
	if err := tt.Click("保存更改"); err != nil {
		t.Fatal(err)
	}
	got, _ := a.findVariable(ScopeUser, "CUSTOM")
	if got.Value != " a ;;changed;" {
		t.Fatalf("untouched items changed: %q", got.Value)
	}
}

func TestCloseGuardsUnsavedEditors(t *testing.T) {
	for _, mode := range []string{"sheet", "batch"} {
		t.Run(mode, func(t *testing.T) {
			a, tt := newTestApp(t)
			if mode == "sheet" {
				a.openCreate("UNSAVED")
				a.sheet.value.Set("draft")
			} else {
				a.openBatch("Path")
				a.batch.text.Set("UNSAVED")
			}
			closed := false
			closeWindow := func() { closed = true }
			if a.allowClose(closeWindow) {
				t.Fatal("dirty editor allowed close")
			}
			tt.Frame()
			if err := tt.Click("继续编辑"); err != nil {
				t.Fatal(err)
			}
			if closed || (!a.sheetDirty() && !a.batchDirty()) {
				t.Fatal("cancel lost edits")
			}
			if a.allowClose(closeWindow) {
				t.Fatal("second close skipped confirmation")
			}
			tt.Frame()
			if err := tt.Click("放弃并退出"); err != nil {
				t.Fatal(err)
			}
			if !closed || a.sheet.open.Get() || a.batch.open.Get() {
				t.Fatal("discard did not close")
			}
			if !a.allowClose(closeWindow) {
				t.Fatal("clean close prompted again")
			}
		})
	}
}

func TestBatchTargetSwitchRetainsDraftUntilConfirmed(t *testing.T) {
	a, _ := newTestApp(t)
	a.openBatch("Path")
	a.batch.text.Set("draft")
	a.switchBatchTarget("PYTHONPATH")
	if a.batch.targetName != "Path" || a.batch.text.Get() != "draft" || !a.modalOpen.Get() {
		t.Fatal("switch lost draft before confirmation")
	}
	a.dismissModal(false)
	if a.batch.targetName != "Path" || a.batch.text.Get() != "draft" {
		t.Fatal("cancel lost draft")
	}
	a.switchBatchTarget("PYTHONPATH")
	a.dismissModal(true)
	if a.batch.targetName != "PYTHONPATH" || a.batchDirty() {
		t.Fatal("confirmed switch did not load target")
	}
}
