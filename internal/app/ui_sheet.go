package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) openEdit(v Variable, listMode bool) {
	if a.sheet.open.Get() {
		return
	}
	s := &a.sheet
	s.reset()
	mode := 0
	if listMode || isMultiValue(v.Value) {
		mode = 1
	}
	entries := strings.Split(v.Value, ";")
	if len(entries) == 0 {
		entries = []string{""}
	}
	s.create = false
	s.scope = a.scope.Get()
	s.originalName = v.Name
	s.originalValue = v.Value
	s.name.Set(v.Name)
	s.value.Set(v.Value)
	s.mode.Set(mode)
	s.setEntries(entries)
	s.open.Set(true)
	a.batch.closeNow()
	a.backupsOpen.Set(false)
}

func (a *App) openCreate(prefill string) {
	if a.sheet.open.Get() {
		return
	}
	s := &a.sheet
	s.reset()
	s.create = true
	s.scope = a.scope.Get()
	s.originalName = ""
	s.originalValue = ""
	s.name.Set(prefill)
	s.value.Set("")
	s.mode.Set(0)
	s.setEntries([]string{""})
	s.open.Set(true)
	a.batch.closeNow()
	a.backupsOpen.Set(false)
}

func (a *App) closeSheet() {
	if !a.sheet.open.Get() {
		return
	}
	a.confirmDiscard(a.sheetDirty(), "放弃未保存的更改？", "关闭后，这个面板中的修改不会写入环境变量。", "放弃更改", func() { a.sheet.open.Set(false) })
}

func (a *App) sheetView() {
	s := &a.sheet
	if !s.open.Peek() {
		return
	}
	p := a.pal
	ui.Overlay(func() {
		back := ui.Row().Style(
			style.Position(style.Absolute), style.Left(0), style.Top(a.metrics.titleBarH),
			style.Right(0), style.Bottom(0), style.Justify(style.End),
			style.Background(style.RGBA(0, 0, 0, 0.32)),
		).Modal()
		back.Children(func() {
			panel := ui.Column().Style(
				style.Width(490), style.MinWidth(0), style.Height(style.Fill),
				style.Background(p.surface), style.BorderColor(p.line),
				style.BorderWidth(0, 1, 0, 0),
			).Role(ui.RoleDialog).Label("变量编辑")
			panel.Children(func() {
				a.sheetContent(s)
			})
			panel.OnPressOutside(func() {
				if !a.modalOpen.Get() {
					a.closeSheet()
				}
			})
			back.OverlayShortcut(ui.Cmd, ui.KeyS, func() {
				if !a.modalOpen.Get() {
					a.saveSheet()
				}
			})
			back.OverlayShortcut(ui.Cmd, ui.KeyEnter, func() {
				if !a.modalOpen.Get() {
					a.saveSheet()
				}
			})
			back.OverlayShortcut(0, ui.KeyEscape, func() {
				if !a.modalOpen.Get() {
					a.closeSheet()
				}
			})
		})
	})
}

func (a *App) sheetContent(s *sheetState) {
	p := a.pal
	// Header
	ui.Row().Style(
		style.Height(a.metrics.pageHeaderH), style.Width(style.Fill),
		style.Padding(0, space12, 0, space16), style.BorderColor(p.line),
		style.Align(style.Center), style.Gap(space8), style.BorderWidth(0, 0, 1, 0),
	).Children(func() {
		title := "编辑变量"
		if s.create {
			title = "新建变量"
		}
		ui.Text(title).Style(
			style.FontSize(a.metrics.fontSubtitle),
			style.FontWeight(style.Weight(weightSemibold)),
			style.TextColor(p.text),
		)
		a.scopePill(s.scope)
		ui.Spacer().Style(style.Grow(1))
		a.iconButton(iconX, "关闭（Esc）", a.metrics.controlXs, func() { a.closeSheet() })
	})

	ui.ScrollView().Style(style.Grow(1), style.MinWidth(0), style.Padding(space16, space16, space24, space16)).Children(func() {
		// Name
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
			ui.Text("变量名").Style(
				style.FontSize(a.metrics.fontSmall),
				style.FontWeight(style.Weight(weightSemibold)),
				style.TextColor(p.text2),
			)
			hint := "不区分大小写"
			if !s.create {
				hint = "名称不可修改"
			}
			ui.Text(hint).Style(style.FontSize(a.metrics.fontCaption), style.TextColor(p.text3))
		})
		ui.Box().Style(style.Height(space6))
		nameInput := ui.TextInput(s.name).
			Placeholder("例如：JAVA_HOME").
			Label("变量名")
		nameInput.ReadOnly(!s.create)
		if s.create {
			nameInput.AutoFocus()
		}
		nameInput.Style(style.Height(a.metrics.controlMd), style.Font(monoFont), style.FontSize(a.metrics.fontBody))
		ui.Show(func() bool { return s.nameError.Get() != "" }, func() {
			ui.Box().Style(style.Height(space4))
			ui.Row().Style(style.Gap(space4), style.Align(style.Center)).Children(func() {
				ui.Icon(iconAlert).Style(style.Width(11), style.Height(11), style.TextColor(p.danger))
				ui.Text(s.nameError).Style(style.FontSize(a.metrics.fontSmall), style.TextColor(p.danger))
			})
		})

		// Value label and mode
		ui.Box().Style(style.Height(space16))
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
			ui.Text("值").Style(
				style.FontSize(a.metrics.fontSmall),
				style.FontWeight(style.Weight(weightSemibold)),
				style.TextColor(p.text2),
			)
			seg := ui.Segmented(s.mode, "文本", "列表")
			seg.OnChange(s.syncValueMode)
			seg.Label("值编辑方式")
		})
		ui.Box().Style(style.Height(space6))

		ui.Show(func() bool { return s.mode.Get() == 1 }, func() {
			a.sheetValueList(s)
		}, func() {
			ui.TextArea(s.value).
				Placeholder("可以是空值，也可以包含 %USERPROFILE% 这样的引用").
				Label("变量值").
				Style(
					style.Height(8*a.metrics.lineBody), style.Font(monoFont),
					style.FontSize(a.metrics.fontBody),
				)
		})

		ui.Dynamic(func() {
			mode := s.mode.Get()
			value := s.currentValue()
			entries := splitValue(value)
			if value == "" {
				entries = nil
			}
			ui.Box().Style(style.Height(space4))
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
				count := len(entries)
				meta := "当前为空值"
				if mode == 1 {
					meta = fmt.Sprintf("%d 个条目", count)
				} else if count > 1 {
					meta = fmt.Sprintf("%d 个条目 · 以 ; 分隔", count)
				} else if value != "" {
					meta = fmt.Sprintf("单值 · %d 个字符", len([]rune(value)))
				}
				ui.Text(meta).Style(style.FontSize(a.metrics.fontCaption), style.TextColor(p.text3))
				ui.Text("保存前自动备份").Style(style.FontSize(a.metrics.fontCaption), style.TextColor(p.text3))
			})

			a.sheetWarnings(entries)

			if hasRef(value) {
				ui.Box().Style(style.Height(space8))
				a.resolvePreview(value)
			}

			if isListLike(s.name.Get()) {
				a.sheetCallout(iconInfo, p.surface2, p.line, p.text3,
					"PATH 按从左到右的顺序查找程序。修改后会对新打开的终端生效。")
			}

			// Advanced facts: they fill out the form and make the value type visible.
			ui.Box().Style(style.Height(space12))
			ui.Box().Style(style.Height(1), style.Width(style.Fill), style.Background(p.lineSoft))
			ui.Box().Style(style.Height(space8))
			typ := valueType("", value)
			if !s.create {
				if v, ok := a.findVariable(s.scope, s.originalName); ok && v.Type != "" {
					typ = v.Type
				}
			}
			typeLabel := "字符串（REG_SZ）"
			if typ == "REG_EXPAND_SZ" {
				typeLabel = "可展开字符串（REG_EXPAND_SZ）"
			}
			a.sheetInfoRow("值类型", typeLabel)
			a.sheetInfoRow("作用范围", s.scope.String()+" · 新终端生效")

			if !s.create {
				ui.Box().Style(style.Height(space16))
				ui.Row().Style(
					style.Width(style.Fill), style.BorderColor(p.line),
					style.Padding(space12, 0, 0, 0), style.Align(style.Center),
					style.BorderWidth(1, 0, 0, 0),
				).Children(func() {
					ui.Text("删除后，新终端不再包含此变量").Style(
						style.FontSize(a.metrics.fontCaption), style.TextColor(p.text3), style.Grow(1),
					)
					a.dangerTextButton("删除变量", func() {
						if v, ok := a.findVariable(s.scope, s.originalName); ok {
							a.confirmDelete([]Variable{v})
						}
					})
				})
			}
		})
	})

	// Footer
	ui.Row().Style(
		style.Height(a.metrics.sheetFooterH), style.Width(style.Fill),
		style.Padding(0, space16), style.BorderColor(p.line),
		style.Align(style.Center), style.Gap(space8), style.BorderWidth(1, 0, 0, 0),
	).Children(func() {
		ui.Row().Style(style.Gap(space4), style.Align(style.Center)).Children(func() {
			ui.Icon(iconShieldDone).Style(style.Width(12), style.Height(12), style.TextColor(p.success))
			ui.Text("保存前自动备份").Style(style.FontSize(a.metrics.fontCaption), style.TextColor(p.text3))
		})
		ui.Spacer().Style(style.Grow(1))
		a.button("取消", nil, buttonSecondary, true, func() { a.closeSheet() })
		label := "保存更改"
		if s.create {
			label = "创建变量"
		}
		a.button(label, nil, buttonPrimary, func() bool { return s.create || a.sheetDirty() }, func() { a.saveSheet() })
	})
}

func (a *App) sheetInfoRow(label, value string) {
	p := a.pal
	ui.Row().Style(style.Width(style.Fill), style.Padding(space2, 0), style.Gap(space8)).Children(func() {
		ui.Text(label).Style(style.FontSize(a.metrics.fontCaption), style.TextColor(p.text3), style.Width(58))
		ui.Text(value).Style(style.FontSize(a.metrics.fontCaption), style.TextColor(p.text2), style.Grow(1))
	})
}

func (s *sheetState) entryIndex(id int) int {
	for i, e := range s.entries.Get() {
		if e.ID == id {
			return i
		}
	}
	return -1
}

func (a *App) sheetValueList(s *sheetState) {
	p := a.pal
	ui.Column().Style(
		style.Width(style.Fill), style.Radius(radiusOverlay),
		style.Background(p.surface2), style.BorderWidth(1), style.BorderColor(p.line),
		style.Padding(space2),
	).Children(func() {
		ui.For(s.entries, func(e entryState) int { return e.ID }, func(e entryState) {
			row := ui.Row().Style(
				style.Height(a.metrics.rowH), style.Width(style.Fill),
				style.Radius(radiusControl), style.Padding(0, space4),
				style.Gap(space8), style.Align(style.Center),
				style.Hover(style.Background(p.surface)),
			)
			row.Children(func() {
				ui.Text(func() string {
					return fmt.Sprintf("%02d", s.entryIndex(e.ID)+1)
				}).Style(
					style.Font(monoFont),
					style.FontSize(a.metrics.fontCaption),
					style.TextColor(p.text3),
					style.Width(func() float64 {
						return float64(numberColumnWidth(len(s.entries.Get()), a.metrics.fontCaption))
					}),
					style.TextAlign(style.End),
					style.SingleLine(true),
				)
				ui.TextInput(e.Text).
					Label("条目").
					Style(style.Height(a.metrics.controlSm), style.Font(monoFont),
						style.FontSize(a.metrics.fontBody), style.Grow(1), style.MinWidth(0))
				up := a.iconButtonBase(iconChevronDown, "上移", 18)
				up.Style(style.Rotate(180))
				up.Disabled(func() bool { return s.entryIndex(e.ID) <= 0 })
				up.OnClick(func() { s.moveEntry(e.ID, -1) })
				down := a.iconButtonBase(iconChevronDown, "下移", 18)
				down.Disabled(func() bool {
					i := s.entryIndex(e.ID)
					return i < 0 || i >= len(s.entries.Get())-1
				})
				down.OnClick(func() { s.moveEntry(e.ID, 1) })
				remove := a.iconButtonBase(iconX, "移除条目", 18)
				remove.OnClick(func() { s.removeEntry(e.ID) })
			})
		})
		ui.Box().Style(style.Height(space4))
		add := ui.ButtonBase().Style(
			style.Height(a.metrics.controlSm), style.Width(style.Fill), style.Radius(radiusControl),
			style.Align(style.Center), style.Justify(style.Center), style.Gap(space4),
			style.Cursor(style.CursorPointer),
			style.Hover(style.Background(p.surface)),
		)
		add.Label("添加条目")
		add.Children(func() {
			ui.Icon(iconPlus).Style(style.Width(12), style.Height(12), style.TextColor(p.text3))
			ui.Text("添加条目").Style(style.FontSize(a.metrics.fontCaption), style.TextColor(p.text3))
		})
		add.OnClick(s.addEntry)
	})
}

func (a *App) sheetWarnings(entries []string) {
	p := a.pal
	seen := make(map[string]bool)
	var dup []string
	for _, e := range entries {
		k := strings.ToLower(strings.TrimSpace(e))
		if seen[k] {
			dup = append(dup, e)
		}
		seen[k] = true
	}
	if len(dup) > 0 {
		ui.Box().Style(style.Height(space8))
		a.sheetCallout(iconAlert, p.warnSoft, p.warnSoft, p.warn,
			fmt.Sprintf("%d 个重复条目 · %s。重复项通常不会再次生效。", len(dup), strings.Join(dup[:min(2, len(dup))], "、")))
	}
}

func (a *App) sheetCallout(icon *ui.SVG, bg, border, fg style.Color, text string) {
	ui.Row().Style(
		style.Width(style.Fill), style.Padding(space6, space8), style.Radius(radiusControl),
		style.Background(bg), style.BorderWidth(1), style.BorderColor(border),
		style.Gap(space6), style.Align(style.Start),
	).Children(func() {
		ui.Icon(icon).Style(style.Width(11), style.Height(11), style.TextColor(fg))
		ui.Text(text).Style(style.FontSize(a.metrics.fontCaption), style.TextColor(fg), style.MaxLines(4))
	})
}

func (a *App) resolvePreview(value string) {
	p := a.pal
	expanded := a.expandValue(value)
	if expanded == value {
		return
	}
	ui.Row().Style(
		style.Width(style.Fill), style.Padding(space6, space8), style.Radius(radiusControl),
		style.Background(p.surface2), style.BorderWidth(1), style.BorderColor(p.line),
	).Children(func() {
		ui.Column().Style(style.Grow(1), style.Gap(space2)).Children(func() {
			ui.Text("解析预览").Style(
				style.FontSize(a.metrics.fontCaption),
				style.FontWeight(style.Weight(weightSemibold)),
				style.LetterSpacing(0.4),
				style.TextColor(p.text3),
			)
			ui.Text(expanded).Style(style.Font(monoFont), style.FontSize(a.metrics.fontSmall), style.TextColor(p.text2))
		})
	})
}

func (a *App) expandValue(value string) string {
	known := make(map[string]string)
	// User variables override system variables in the effective environment.
	for _, scope := range []Scope{ScopeSystem, ScopeUser} {
		for _, v := range a.variables(scope) {
			known[strings.ToLower(v.Name)] = v.Value
		}
	}
	result := value
	for i := 0; i < 3; i++ {
		before := result
		result = refPattern.ReplaceAllStringFunc(result, func(ref string) string {
			name := strings.ToLower(ref[1 : len(ref)-1])
			value, ok := known[name]
			if !ok {
				return ref
			}
			return value
		})
		if result == before {
			break
		}
	}
	return result
}

func (a *App) saveSheet() {
	s := &a.sheet
	if !s.open.Get() {
		return
	}
	name := strings.TrimSpace(s.name.Get())
	s.name.Set(name)
	if name == "" {
		s.nameError.Set("请输入变量名")
		return
	}
	if strings.Contains(name, "=") {
		s.nameError.Set("变量名不能包含 =")
		return
	}
	scope := s.scope
	for _, v := range a.variables(scope) {
		if strings.EqualFold(v.Name, name) && !(s.create == false && strings.EqualFold(v.Name, s.originalName)) {
			s.nameError.Set(fmt.Sprintf("此范围中已存在变量 “%s”", v.Name))
			return
		}
	}
	s.nameError.Set("")
	if !s.create && !a.sheetDirty() {
		return
	}
	value := s.currentValue()
	before := cloneVars(a.variables(scope))
	desired := cloneVars(a.variables(scope))
	if s.create {
		desired = append(desired, Variable{Name: name, Value: value, Type: valueType("", value)})
	} else {
		_, idx := findVar(desired, s.originalName)
		if idx < 0 {
			a.toast("变量已不存在")
			s.nameError.Set("变量已不存在，请重新打开")
			return
		}
		desired[idx].Value = value
		desired[idx].Type = valueType(desired[idx].Type, value)
		desired[idx].Name = name
	}
	success := "已保存 “" + name + "”"
	if s.create {
		success = "已创建 “" + name + "”"
	}
	note := success
	applied := a.commit(scope, desired, note, success, name, before)
	if applied {
		s.open.Set(false)
	}
}
