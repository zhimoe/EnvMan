package app

import (
	"fmt"
	"os"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The table's columns: the check box, the name, and the actions at its end.
const (
	colCheck   float32 = 34
	colName    float32 = 200
	colActions float32 = 72
)

func (a *App) mainView() {
	ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Stretch)).Children(func() {
		a.sidebar()
		a.mainPane()
	})
}

func (a *App) mainPane() {
	p := a.pal
	ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.Background(p.window)).Children(func() {
		a.mainHeader()
		a.toolbar()
		a.notices()
		a.table()
	})
}

func (a *App) mainHeader() {
	p := a.pal
	ui.Dynamic(func() {
		scope := a.scope.Get()
		admin := a.admin.Get()
		dot := p.accent
		if scope == ScopeSystem {
			dot = p.warn
		}
		ui.Row().Style(s.Padding(space16, space24, 0, space24), s.Width(s.Fill), s.Align(s.Start)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(space4)).Children(func() {
				ui.Row().Style(s.Gap(space8), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Width(7), s.Height(7), s.Radius(radiusPill), s.Background(dot))
					ui.Text(scope.String()).Style(
						s.FontSize(a.metrics.fontTitle),
						s.FontWeight(s.Weight(weightSemibold)),
						s.TextColor(p.text),
					)
					ui.Row().Style(s.Padding(1.5, space4), s.Radius(radiusPill), s.Background(p.surface3)).Children(func() {
						ui.Text(fmt.Sprint(a.scopeCount(scope))).Style(
							s.FontSize(a.metrics.fontCaption),
							s.FontWeight(s.Weight(weightSemibold)),
							s.TextColor(p.text3),
						)
					})
				})
				ui.Row().Style(s.Gap(space4), s.Align(s.Center)).Children(func() {
					if scope == ScopeSystem {
						icon := iconLock
						color := p.warn
						if admin {
							icon = iconShieldDone
							color = p.success
						}
						ui.Icon(icon).Style(s.Width(11), s.Height(11), s.TextColor(color))
					}
					textColor := p.text3
					if scope == ScopeSystem && !admin {
						textColor = p.warn
					}
					ui.Text(scopeSubtitle(scope, admin)).Style(
						s.FontSize(a.metrics.fontSmall),
						s.TextColor(textColor),
					)
				})
			})
			ui.Row().Style(s.Gap(space6), s.Align(s.Center)).Children(func() {
				a.button("新建变量", iconPlus, buttonPrimary, true, func() {
					a.openCreate("")
				})
			})
		})
	})
}

func (a *App) toolbar() {
	p := a.pal
	ui.Row().Style(
		s.Padding(space12, space24, space8, space24), s.Width(s.Fill),
		s.Align(s.Center), s.Gap(space8),
	).Children(func() {
		search := ui.SearchField(a.query).
			Placeholder("搜索变量名或值…").
			OnSubmit(func() {
				rows := a.rows()
				if len(rows) == 1 {
					a.openEdit(rows[0], false)
				} else if len(rows) == 0 && strings.TrimSpace(a.query.Get()) != "" {
					a.openCreate(strings.TrimSpace(a.query.Get()))
				} else if len(rows) > 0 {
					a.setFocus(0)
				}
			})
		search.OnChange(func() {
			a.clearChecked()
			a.setFocus(-1)
		})
		search.Label("搜索变量名或值").
			Style(s.Grow(1), s.MaxWidth(500), s.Height(a.metrics.controlMd)).
			Ref(&a.searchEl)
		ui.Spacer().Style(s.Grow(1))
		ui.Show(func() bool {
			return a.query.Get() != "" || a.filter.Get() != ViewAll
		}, func() {
			ui.Text(func() string {
				return fmt.Sprintf("%d 个结果", len(a.rows()))
			}).Style(s.FontSize(a.metrics.fontSmall), s.TextColor(p.text3))
		})
		ui.Dynamic(func() {
			scope := a.scope.Get()
			rows := a.rows()
			multi := 0
			allExpanded := true
			for _, v := range rows {
				if isMultiValue(v.Value) {
					multi++
					if !a.isExpanded(scope, v.Name) {
						allExpanded = false
					}
				}
			}
			label := "展开全部多值"
			icon := iconUnfold
			if multi > 0 && allExpanded {
				label = "收起全部多值"
				icon = iconFold
			}
			a.quietButton(label, icon, multi > 0, func() {
				for _, v := range a.rows() {
					if !isMultiValue(v.Value) {
						continue
					}
					if allExpanded {
						a.collapse(scope, v.Name)
					} else {
						a.expand(scope, v.Name)
					}
				}
			})
		})
	})
}

func (a *App) notices() {
	ui.Dynamic(func() {
		scope := a.scope.Get()
		if err := a.loadErrors.Get()[scope]; err != "" {
			a.errorBanner(err)
		}
		if scope == ScopeSystem && !a.admin.Get() {
			a.readonlyBanner()
		}
		if a.checkedCount() > 0 {
			a.selectionBar()
		}
	})
}

func (a *App) errorBanner(message string) {
	p := a.pal
	ui.Row().Style(
		s.Margin(0, space24, space8, space24), s.Height(a.metrics.barH),
		s.Padding(0, space8), s.Radius(radiusOverlay),
		s.Background(p.dangerSoft), s.BorderWidth(1), s.BorderColor(p.dangerSoft),
		s.Align(s.Center), s.Gap(space6),
	).Children(func() {
		ui.Icon(iconAlert).Style(s.Width(14), s.Height(14), s.TextColor(p.danger))
		ui.Text(message).Style(
			s.FontSize(a.metrics.fontSmall), s.TextColor(p.danger), s.Grow(1), s.SingleLine(true),
		)
		a.textButton("重试", true, func() { a.reload() })
	})
}

func (a *App) readonlyBanner() {
	p := a.pal
	ui.Row().Style(
		s.Margin(0, space24, space8, space24), s.Height(a.metrics.barH),
		s.Padding(0, space8), s.Radius(radiusOverlay),
		s.Background(p.warnSoft), s.BorderWidth(1), s.BorderColor(p.warnSoft),
		s.Align(s.Center), s.Gap(space6),
	).Children(func() {
		ui.Icon(iconShield).Style(s.Width(14), s.Height(14), s.TextColor(p.warn))
		ui.Text("可编辑系统变量，保存时会请求管理员权限。").Style(
			s.FontSize(a.metrics.fontSmall), s.TextColor(p.warn), s.Grow(1), s.SingleLine(true),
		)
		a.textButton("立即提权", true, func() {
			a.requestAdmin()
		})
	})
}

func (a *App) selectionBar() {
	p := a.pal
	n := a.checkedCount()
	ui.Row().Style(
		s.Margin(0, space24, space8, space24), s.Height(a.metrics.paneHeaderH),
		s.Padding(0, space6, 0, space12), s.Radius(radiusOverlay),
		s.Background(p.accentSoft), s.BorderWidth(1), s.BorderColor(p.accentSoft2),
		s.Align(s.Center), s.Gap(space8),
	).Children(func() {
		ui.Row().Style(
			s.Width(15), s.Height(15), s.Radius(radiusPill),
			s.Align(s.Center), s.Justify(s.Center), s.Background(p.accent),
		).Children(func() {
			ui.Icon(iconCheck).Style(s.Width(10), s.Height(10), s.TextColor(p.accentText))
		})
		ui.Textf("已选择 %d 项", n).Style(s.FontSize(a.metrics.fontSmall), s.TextColor(p.text2))
		ui.Spacer().Style(s.Grow(1))
		a.textButton("复制", true, func() { a.copyChecked() })
		a.textButton("导出 .env", true, func() { a.exportChecked() })
		a.divider(false, p.accentSoft2).Style(s.Height(space16))
		a.dangerTextButton("删除", func() { a.confirmDeleteChecked() })
		a.iconButton(iconX, "取消选择", a.metrics.controlXs, func() { a.clearChecked() })
	})
}

func (a *App) checkedVariables() []Variable {
	var out []Variable
	scope := a.scope.Get()
	for _, v := range a.variables(scope) {
		if a.checked.Has(v.Key(scope)) {
			out = append(out, v)
		}
	}
	return out
}

func (a *App) copyChecked() {
	c := ui.Current()
	items := a.checkedVariables()
	var lines []string
	for _, v := range items {
		lines = append(lines, v.Name+"="+v.Value)
	}
	c.Clipboard().SetText(strings.Join(lines, "\n"))
	c.Toast(fmt.Sprintf("已复制 %d 个变量", len(items)))
}

func (a *App) exportChecked() {
	items := a.checkedVariables()
	var lines []string
	for _, v := range items {
		lines = append(lines, v.Name+"="+v.Value)
	}
	content := strings.Join(lines, "\n")
	scopeName := "user"
	if a.scope.Get() == ScopeSystem {
		scopeName = "system"
	}
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      a.win,
			DefaultPath: fmt.Sprintf("envman-%s.env", scopeName),
		})
		if err != nil || path == "" {
			return
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			a.postToast("导出失败：" + err.Error())
			return
		}
		a.postToast(fmt.Sprintf("已导出 %d 个变量", len(items)))
	}()
}

func (a *App) postToast(msg string) {
	if a.win == nil {
		a.toast(msg)
		return
	}
	a.win.Update(func() { a.toast(msg) })
}

func (a *App) table() {
	p := a.pal
	ui.Column().Style(
		s.Grow(1), s.Margin(0, space24, space12, space24), s.Radius(radiusOverlay),
		s.Background(p.surface), s.BorderWidth(1), s.BorderColor(p.line), s.Overflow(s.Clip),
	).Children(func() {
		a.tableHeader()
		ui.DynamicOn(func() Scope { return a.scope.Get() }, func(scope Scope) {
			ui.Show(func() bool { return len(a.rows()) == 0 }, a.emptyState)
			ui.Show(func() bool { return len(a.rows()) > 0 }, func() {
				a.tableList(scope)
			})
		})
		a.tableFooter()
	})
}

func (a *App) tableHeader() {
	p := a.pal
	ui.Row().Style(
		s.Height(a.metrics.barH), s.Width(s.Fill), s.Background(p.surface2),
		s.BorderColor(p.line), s.Align(s.Center), s.BorderWidth(0, 0, 1, 0),
	).Children(func() {
		all := func() bool {
			rows := a.rows()
			if len(rows) == 0 {
				return false
			}
			for _, v := range rows {
				if !a.isChecked(v) {
					return false
				}
			}
			return true
		}
		any := func() bool {
			for _, v := range a.rows() {
				if a.isChecked(v) {
					return true
				}
			}
			return false
		}
		ui.Row().Style(s.Width(colCheck), s.Padding(0, 0, 0, space12), s.Align(s.Center)).Children(func() {
			a.checkBox(all, func() bool { return any() && !all() }, "全选当前结果", func() {
				next := !all()
				for _, v := range a.rows() {
					a.setChecked(v, next)
				}
			})
		})
		ui.Row().Style(s.Width(colName), s.Padding(0, space12, 0, 0)).Children(func() {
			sort := ui.ButtonBase().Style(
				s.Height(a.metrics.controlXs), s.Padding(0), s.Radius(radiusControl),
				s.Gap(space4), s.Cursor(s.CursorPointer),
				s.Hover(s.Background(p.surface3)),
			)
			sort.Label("按变量名排序")
			sort.Children(func() {
				ui.Text("变量名").Style(
					s.FontSize(a.metrics.fontCaption),
					s.FontWeight(s.Weight(weightSemibold)),
					s.LetterSpacing(0.5),
					s.TextColor(p.text3),
				)
				ui.Text(func() string {
					if a.sortDesc.Get() {
						return "↓"
					}
					return "↑"
				}).Style(s.FontSize(a.metrics.fontCaption), s.TextColor(p.text3))
			})
			sort.OnClick(func() {
				a.sortDesc.Set(!a.sortDesc.Get())
			})
		})
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Padding(0, space12, 0, 0)).Children(func() {
			ui.Text("值").Style(
				s.FontSize(a.metrics.fontCaption),
				s.FontWeight(s.Weight(weightSemibold)),
				s.LetterSpacing(0.5),
				s.TextColor(p.text3),
			)
		})
		ui.Box().Style(s.Width(colActions))
	})
}

func (a *App) tableList(scope Scope) {
	sel := a.selection(scope)
	p := a.pal
	// The List paints its chosen row in the accent color. Our rows paint their
	// own focus surface, so keep the List's own choice invisible: both the
	// choice fill and its check mark take the color of that surface.
	selBg := p.accentSoft.Over(p.surface)
	// The view is rebuilt when the theme changes (see themeKey), so reading
	// the window's theme once here is deliberate.
	lt := *ui.Untrack(func() *ui.Theme { return ui.Current().Theme() })
	lt.Accent = selBg
	lt.AccentHover = selBg
	lt.AccentPressed = selBg
	lt.AccentText = selBg
	ui.Themed(&lt).Style(s.Grow(1), s.Width(s.Fill), s.Background(s.Transparent)).Children(func() {
		list := ui.List(
			func() []Variable { return a.rows() },
			func(v Variable) string { return v.Key(scope) },
			func(v Variable, _ ui.ListRow) { a.variableRow(scope, v) },
		).
			Select(sel).
			RowLabel(func(v Variable) string { return v.Name }).
			OnActivate(func(v Variable) { a.openEdit(v, false) }).
			Style(s.Grow(1), s.Padding(0), s.Gap(0))
		list.OnShortcut(0, ui.KeySpace, func() {
			if v, ok := a.selectedRow(); ok && isMultiValue(v.Value) {
				a.toggleExpanded(scope, v.Name)
			}
		})
		list.OnShortcut(0, ui.KeyDelete, func() {
			if v, ok := a.selectedRow(); ok {
				a.confirmDelete([]Variable{v})
			}
		})
	})
}

func (a *App) tableFooter() {
	p := a.pal
	ui.Row().Style(
		s.Height(a.metrics.barH), s.Width(s.Fill), s.Background(p.surface2),
		s.BorderColor(p.line), s.Padding(0, space8), s.Align(s.Center), s.Gap(space6),
		s.BorderWidth(1, 0, 0, 0),
	).Children(func() {
		ui.Box().Style(s.Width(5), s.Height(5), s.Radius(radiusPill), s.Background(p.success))
		ui.Text(func() string {
			rows := len(a.rows())
			total := a.scopeCount(a.scope.Get())
			if rows != total {
				return fmt.Sprintf("显示 %d / %d 个变量 · 保存前自动备份", rows, total)
			}
			return fmt.Sprintf("%d 个变量 · 保存前自动备份", total)
		}).Style(s.FontSize(a.metrics.fontCaption), s.TextColor(p.text3), s.SingleLine(true))
		ui.Spacer().Style(s.Grow(1))
		ui.Show(func() bool {
			return a.size.Get().Width > 1040
		}, func() {
			ui.Textf("双击编辑  空格展开  %s 搜索", cmdKeyLabel()).
				Style(s.FontSize(a.metrics.fontCaption), s.TextColor(p.text3))
		}, func() {
			ui.Text("双击编辑 · 空格展开").
				Style(s.FontSize(a.metrics.fontCaption), s.TextColor(p.text3))
		})
	})
}

func (a *App) emptyState() {
	p := a.pal
	ui.Column().Style(
		s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center),
		s.Gap(space8), s.Padding(space32),
	).Children(func() {
		ui.Column().Style(
			s.Width(48), s.Height(48), s.Radius(tileRadius(48)),
			s.Background(p.surface2), s.BorderWidth(1), s.BorderColor(p.line),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			ui.Dynamic(func() {
				icon := iconLayers
				if strings.TrimSpace(a.query.Get()) != "" {
					icon = iconSearch
				}
				ui.Icon(icon).Style(s.Width(22), s.Height(22), s.TextColor(p.text3))
			})
		})
		ui.Text(func() string { return a.emptyTitle() }).Style(
			s.FontSize(a.metrics.fontSubtitle),
			s.FontWeight(s.Weight(weightSemibold)),
			s.TextColor(p.text),
		)
		ui.Text(func() string { return a.emptyDescription() }).Style(
			s.FontSize(a.metrics.fontSmall), s.TextColor(p.text3),
			s.MaxLines(2), s.TextAlign(s.Center),
		)
		ui.Row().Style(s.Gap(space8)).Children(func() {
			ui.Show(func() bool { return strings.TrimSpace(a.query.Get()) != "" }, func() {
				a.button("清除搜索", nil, buttonSecondary, true, func() {
					a.query.Set("")
					a.setFocus(-1)
				})
			})
			a.button("新建变量", iconPlus, buttonPrimary, true, func() {
				a.openCreate(strings.TrimSpace(a.query.Get()))
			})
		})
	})
}

func (a *App) emptyTitle() string {
	if strings.TrimSpace(a.query.Get()) != "" {
		return fmt.Sprintf("没有找到 “%s”", a.query.Get())
	}
	switch a.filter.Get() {
	case ViewPath:
		return "当前范围没有 PATH 变量"
	case ViewMulti:
		return "没有多值变量"
	case ViewRefs:
		return "没有含变量引用的值"
	}
	return "这里还没有变量"
}

func (a *App) emptyDescription() string {
	if strings.TrimSpace(a.query.Get()) != "" {
		return "搜索变量名或值；也可以直接新建。"
	}
	switch a.filter.Get() {
	case ViewPath:
		return "PATH 决定终端按什么顺序查找可执行文件。"
	case ViewMulti:
		return "包含 ; 分隔条目的变量会显示在这里。"
	case ViewRefs:
		return "像 %SystemRoot% 这样的引用会显示在这里。"
	}
	return "新建一个变量，或者切换范围查看。"
}

func (a *App) variableRow(scope Scope, v Variable) {
	p := a.pal
	sel := a.selection(scope)
	key := v.Key(scope)
	focused := func() bool { return sel.Get() == key }
	hovered := ui.NewSignal(false)
	outer := ui.Column()
	outer.Children(func() {
		var actionEls []ui.Element
		body := ui.Column().Style(
			s.Background(func() s.Color {
				if focused() {
					return p.accentSoft.Over(p.surface)
				}
				if hovered.Get() {
					return p.surface2
				}
				return p.surface
			}),
			s.TextColor(p.text),
		).OnHover(func(in bool) { hovered.Set(in) })
		body.Children(func() {
			ui.Row().Style(s.Height(a.metrics.rowH), s.Width(s.Fill)).Children(func() {
				// checkbox
				ui.Row().Style(s.Width(colCheck), s.Padding(0, 0, 0, space12), s.Align(s.Center)).Children(func() {
					a.checkBox(
						func() bool { return a.checked.Has(key) },
						nil,
						"选择 "+v.Name,
						func() {
							a.checked.Set(key, !a.checked.Has(key))
						},
					)
				})
				// name
				ui.Row().Style(
					s.Width(colName), s.Padding(0, space12, 0, 0),
					s.Align(s.Center), s.Gap(space4),
				).Children(func() {
					a.richName(v.Name).Style(s.Grow(1), s.MinWidth(0))
					ui.Dynamic(func() {
						switch a.overlap(scope, v.Name) {
						case 1:
							a.chip("被覆盖", p.text3, p.surface3)
						case 2:
							a.chip("覆盖系统", p.warn, p.warnSoft)
						}
					})
				})
				// value
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Padding(0, space12, 0, 0), s.Align(s.Center)).Children(func() {
					a.valueCell(scope, v)
				})
				// actions
				ui.Row().Style(
					s.Width(colActions), s.Padding(0, space6, 0, 0),
					s.Justify(s.End), s.Align(s.Center), s.Gap(space2),
				).Children(func() {
					edit := a.iconButtonBase(iconPencil, "编辑", a.metrics.controlXs)
					edit.OnClick(func() {
						a.openEdit(v, false)
					})
					actionEls = append(actionEls, edit)
					// The List reuses Accent/AccentText to hide its own selection
					// highlight; restore the real accent colors so popover menu
					// items stay readable when highlighted. MyGo draws a menu
					// panel at Radius+2, so keep the overlay radius there.
					menuTheme := *ui.Untrack(func() *ui.Theme { return ui.Current().Theme() })
					menuTheme.Accent = p.accent
					menuTheme.AccentHover = p.accentHover
					menuTheme.AccentPressed = p.accentPress
					menuTheme.AccentText = p.accentText
					menuTheme.Radius = radiusOverlay - 2
					ui.Themed(&menuTheme).Style(s.Background(s.Transparent)).Children(func() {
						more := a.iconButtonBase(iconMore, "更多操作", a.metrics.controlXs)
						more.PopoverMenuButton(func(m *ui.Menu) {
							m.Item("编辑").Shortcut(0, ui.KeyEnter).OnClick(func() {
								a.openEdit(v, false)
							})
							if isBatchEditable(v) {
								m.Item("批量编辑值").OnClick(func() {
									a.openBatch(v.Name)
								})
							}
							if isMultiValue(v.Value) {
								label := "展开条目"
								if a.isExpanded(scope, v.Name) {
									label = "收起条目"
								}
								m.Item(label).OnClick(func() {
									a.toggleExpanded(scope, v.Name)
								})
							}
							m.Separator()
							m.Item("复制值").OnClick(func() {
								ui.Current().Clipboard().SetText(v.Value)
								a.toast("已复制变量值")
							})
							m.Item("复制 KEY=VALUE").OnClick(func() {
								ui.Current().Clipboard().SetText(v.Name + "=" + v.Value)
								a.toast("已复制 KEY=VALUE")
							})
							m.Separator()
							m.Item("删除变量").OnClick(func() {
								a.confirmDelete([]Variable{v})
							})
						})
						actionEls = append(actionEls, more)
					})
				})
			})
			ui.Show(func() bool {
				return isMultiValue(v.Value) && a.isExpanded(scope, v.Name)
			}, func() {
				ui.Show(func() bool {
					return a.size.Get().Width < 1050
				}, func() {
					ui.Row().Style(s.Padding(0, space12, space6, colCheck)).Children(func() {
						a.entriesPanel(scope, v)
					})
				}, func() {
					ui.Row().Style(s.Padding(0, 84, space6, colCheck+colName)).Children(func() {
						a.entriesPanel(scope, v)
					})
				})
			})
		})
		opacity := func() float64 {
			if focused() || hovered.Get() {
				return 1
			}
			return 0.45
		}
		for _, el := range actionEls {
			el.Style(s.Opacity(opacity))
		}
	})
	ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(p.lineSoft))
}

func (a *App) valueCell(scope Scope, v Variable) {
	p := a.pal
	value := v.Value
	if value == "" {
		ui.Text("（空值）").Style(s.FontSize(a.metrics.fontSmall), s.TextColor(p.text3))
		return
	}
	entries := splitValue(value)
	if !isMultiValue(value) {
		ui.Show(func() bool { return a.missingEntry(scope, v.Name, entries[0]) }, func() {
			a.richValueWithRefs(value, a.metrics.fontBody, p.danger, 2, false).Style(s.Grow(1), s.MinWidth(0))
		}, func() {
			a.richValue(value, a.metrics.fontBody, p.text2, 2).Style(s.Grow(1), s.MinWidth(0))
		})
		return
	}
	expanded := func() bool { return a.isExpanded(scope, v.Name) }
	missingCount := func() int {
		n := 0
		for _, entry := range entries {
			if a.missingEntry(scope, v.Name, entry) {
				n++
			}
		}
		return n
	}
	toggle := ui.ButtonBase().Style(
		s.Grow(1), s.MinWidth(0), s.Padding(0), s.Gap(space8),
		s.Cursor(s.CursorPointer),
	)
	toggle.Label(v.Name + " 条目")
	toggle.Children(func() {
		ui.Show(expanded, func() {
			ui.Text("收起条目列表").Style(
				s.FontSize(a.metrics.fontBody), s.TextColor(p.text3), s.SingleLine(true), s.Grow(1),
			)
		}, func() {
			a.richEntries(entries, func(entry string) bool {
				return a.missingEntry(scope, v.Name, entry)
			}, a.metrics.fontBody, p.text2, 1).Style(s.Grow(1), s.MinWidth(0))
		})
		ui.Row().Style(
			s.Width(17), s.Height(17),
			s.Radius(tileRadius(17)), s.Align(s.Center), s.Justify(s.Center),
			s.Background(func() s.Color {
				if expanded() {
					return p.accentSoft
				}
				return p.surface3
			}),
		).Children(func() {
			ui.Icon(iconChevron).Style(
				s.Width(11), s.Height(11),
				s.TextColor(func() s.Color {
					if expanded() {
						return p.accent
					}
					return p.text3
				}),
				s.Rotate(func() float64 {
					if expanded() {
						return 90
					}
					return 0
				}),
			)
		})
		ui.Row().Style(
			s.Padding(1.5, space4), s.Radius(radiusPill),
			s.Background(func() s.Color {
				if missingCount() > 0 {
					return p.dangerSoft
				}
				return p.surface2
			}),
			s.BorderWidth(1),
			s.BorderColor(func() s.Color {
				if missingCount() > 0 {
					return p.dangerSoft
				}
				return p.line
			}),
		).Children(func() {
			ui.Text(func() string {
				if n := missingCount(); n > 0 {
					return fmt.Sprintf("%d 项 · %d 缺失", len(entries), n)
				}
				return fmt.Sprintf("%d 项", len(entries))
			}).Style(
				s.FontSize(a.metrics.fontCaption),
				s.FontWeight(s.Weight(weightSemibold)),
				s.TextColor(func() s.Color {
					if missingCount() > 0 {
						return p.danger
					}
					return p.text3
				}),
			)
		})
	})
	toggle.OnClick(func() {
		a.toggleExpanded(scope, v.Name)
	})
}

func (a *App) entriesPanel(scope Scope, v Variable) {
	p := a.pal
	entries := splitValue(v.Value)
	missingCount := func() int {
		n := 0
		for _, entry := range entries {
			if a.missingEntry(scope, v.Name, entry) {
				n++
			}
		}
		return n
	}
	ui.Column().Style(
		s.Width(s.Fill), s.Radius(radiusControl), s.Background(p.surface2),
		s.BorderWidth(1), s.BorderColor(p.line), s.Padding(space4),
	).Children(func() {
		ui.Row().Style(s.Padding(0, space6, space2, space6), s.Align(s.Center)).Children(func() {
			ui.Textf("%d 个条目 · 以 ; 分隔", len(entries)).Style(
				s.FontSize(a.metrics.fontCaption), s.TextColor(p.text3), s.Grow(1),
			)
			ui.Show(func() bool { return missingCount() > 0 }, func() {
				ui.Text(func() string {
					return fmt.Sprintf("%d 个路径不存在", missingCount())
				}).Style(
					s.FontSize(a.metrics.fontCaption),
					s.FontWeight(s.Weight(weightSemibold)),
					s.TextColor(p.danger),
				)
			})
			a.textButton("整段编辑", true, func() {
				a.openBatch(v.Name)
			})
		})
		for i, entry := range entries {
			missing := func() bool { return a.missingEntry(scope, v.Name, entry) }
			ui.Row().Style(s.Padding(space2, space4), s.Align(s.Start), s.Gap(space8)).Children(func() {
				a.listNumber(i+1, len(entries))
				ui.Show(missing, func() {
					a.richValueWithRefs(entry, a.metrics.fontSmall, p.danger, 0, false).Style(s.Grow(1), s.MinWidth(0))
				}, func() {
					a.richValueWithRefs(entry, a.metrics.fontSmall, p.text2, 0, true).Style(s.Grow(1), s.MinWidth(0))
				})
				ui.Show(missing, func() {
					ui.Row().Style(
						s.Padding(1.5, space4), s.Radius(radiusPill), s.Background(p.dangerSoft),
					).Children(func() {
						ui.Text("路径不存在").Style(
							s.FontSize(a.metrics.fontCaption),
							s.FontWeight(s.Weight(weightSemibold)),
							s.TextColor(p.danger),
						)
					})
				})
				a.iconButtonColor(iconCopy, "复制此条目", 18, p.text3, func() {
					ui.Current().Clipboard().SetText(entry)
					a.toast("已复制条目")
				})
			})
		}
	})
}
