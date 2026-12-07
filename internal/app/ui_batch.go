package app

import (
	"fmt"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The measurements of the batch editor's text pane, besides the metrics the
// theme gives: they are shared by the layout and by the width and height
// computation below, so that the pane fills the viewport exactly when its
// longest line fits.
const (
	batchGutterGap    float32 = space8
	batchBoxPadV      float32 = space6
	batchBoxPadH      float32 = space2
	batchBoxBorder    float32 = 1
	batchBodyPadV     float32 = space12
	batchBodyPadH     float32 = space12
	batchDividerWidth float32 = 1
	batchLeftFlex     float32 = 1.12
	batchRightFlex    float32 = 0.88
)

func (a *App) openBatch(preferred string) {
	if a.batch.open.Get() {
		return
	}
	targets := a.batchTargets(a.scope.Get())
	if len(targets) == 0 {
		a.toast("当前范围没有可批量编辑的多值变量")
		return
	}
	target := targets[0]
	for _, t := range targets {
		if preferred != "" && strings.EqualFold(t.Name, preferred) {
			target = t
			break
		}
	}
	if preferred == "" {
		for _, t := range targets {
			if strings.EqualFold(t.Name, "Path") {
				target = t
				break
			}
		}
	}
	b := &a.batch
	b.scope = a.scope.Get()
	b.targetName = target.Name
	b.target.Set(target.Name)
	b.originalValue = target.Value
	b.text.Set(batchTextFor(target.Value))
	b.open.Set(true)
	a.sheet.open.Set(false)
	a.backupsOpen.Set(false)
}

func (a *App) batchView() {
	b := &a.batch
	if !b.open.Peek() {
		return
	}
	p := a.pal
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.Background(p.window)).Children(func() {
		// Header
		ui.Row().Style(
			s.Height(a.metrics.pageHeaderH), s.Width(s.Fill), s.Padding(0, space12),
			s.Background(p.sidebar), s.BorderColor(p.line), s.Align(s.Center),
			s.Gap(space8), s.BorderWidth(0, 0, 1, 0),
		).Children(func() {
			a.iconButton(iconArrowLeft, "返回变量列表（Esc）", a.metrics.controlXs, func() { a.closeBatch() })
			ui.Text("批量编辑值").Style(
				s.FontSize(a.metrics.fontSubtitle),
				s.FontWeight(s.Weight(weightSemibold)),
				s.TextColor(p.text),
			)
			a.scopePill(b.scope)
			ui.Box().Style(s.Width(4))
			ui.Text("变量").Style(s.FontSize(a.metrics.fontCaption), s.TextColor(p.text3))
			targets := a.batchTargets(b.scope)
			names := make([]string, 0, len(targets))
			for _, t := range targets {
				names = append(names, t.Name)
			}
			sel := ui.Select(b.target, names)
			sel.Label("目标变量")
			sel.OnChange(func() { a.switchBatchTarget(b.target.Get()) })
			sel.Style(s.Width(170))
			ui.Show(func() bool { return a.size.Get().Width > 1020 }, func() {
				ui.Row().Style(s.MarginStart(5), s.Gap(space4), s.Align(s.Center)).Children(func() {
					ui.Icon(iconInfo).Style(s.Width(11), s.Height(11), s.TextColor(p.text3))
					ui.Text("每行一个条目 · 支持 ; 与换行分隔").Style(
						s.FontSize(a.metrics.fontCaption), s.TextColor(p.text3), s.SingleLine(true),
					)
				})
			})
			ui.Spacer().Style(s.Grow(1))
			a.button("取消", nil, buttonSecondary, true, func() { a.closeBatch() })
			ui.Dynamic(func() {
				_ = b.target.Get()
				text := b.text.Get()
				info := analyzeBatch(b.originalValue, text)
				entries, _ := batchParse(text)
				label := "应用更改"
				if info.hasChanges && len(entries) == 0 && len(info.original) > 0 {
					label = "清空变量"
				}
				a.button(label, nil, buttonPrimary, info.hasChanges, func() { a.applyBatch() })
			})
		})

		// Body
		ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Stretch)).Children(func() {
			ui.Column().Style(s.Grow(batchLeftFlex), s.Basis(0), s.Height(s.Fill), s.Background(p.surface)).Children(func() {
				ui.Row().Style(
					s.Height(a.metrics.paneHeaderH), s.Width(s.Fill), s.Padding(0, space12),
					s.BorderColor(p.lineSoft), s.Align(s.Center), s.Gap(space8),
					s.BorderWidth(0, 0, 1, 0),
				).Children(func() {
					ui.Text(func() string {
						_ = b.target.Get()
						return fmt.Sprintf("当前 %d 个条目", len(splitValue(b.originalValue)))
					}).Style(
						s.FontSize(a.metrics.fontCaption), s.TextColor(p.text3),
					)
					ui.Spacer().Style(s.Grow(1))
					a.quietButton("整理为多行", iconList, true, func() {
						entries, _ := batchParse(b.text.Get())
						b.text.Set(strings.Join(entries, "\n"))
					})
				})
				ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Padding(batchBodyPadV, batchBodyPadH)).Children(func() {
					textWidth := func() float64 { return float64(a.batchEditorTextWidth(b.text.Get())) }
					textHeight := func() float64 {
						_, h := a.batchEditorViewport(b.text.Get())
						return float64(h)
					}
					ui.Box().Style(
						s.Grow(1), s.Width(s.Fill), s.Background(p.surface),
						s.BorderWidth(1), s.BorderColor(p.line),
						s.Radius(radiusOverlay), s.Overflow(s.Clip),
					).Children(func() {
						ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
							ui.Row().Style(
								s.Width(s.Fill), s.Align(s.Start), s.Gap(batchGutterGap),
								s.Padding(batchBoxPadV, batchBoxPadH),
							).Children(func() {
								ui.Dynamic(func() {
									lineCount := strings.Count(b.text.Get(), "\n") + 1
									width := numberColumnWidth(lineCount, a.metrics.fontBody)
									ui.Column().Style(s.Width(width), s.Gap(0)).Children(func() {
										for i := 1; i <= lineCount; i++ {
											ui.Textf("%d", i).Style(
												s.Font(monoFont),
												s.FontSize(a.metrics.fontBody),
												s.FixedLineHeight(a.metrics.lineBody),
												s.Height(a.metrics.lineBody),
												s.Width(width),
												s.TextColor(p.text3),
												s.TextAlign(s.End),
											)
										}
									})
								})
								ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Grow(1)).Children(func() {
									ui.TextAreaBase(b.text).
										Placeholder("C:\\Program Files\\Tool\\bin\nC:\\Users\\Ada\\.local\\bin\nC:\\Windows\\System32").
										Label("编辑变量值").
										Style(
											s.Width(textWidth),
											s.MinHeight(textHeight),
											s.Font(monoFont),
											s.FontSize(a.metrics.fontBody),
											s.FixedLineHeight(a.metrics.lineBody),
											s.NoWrap(true),
										).
										AutoFocus()
								})
							})
						})
					})
				})
				ui.Row().Style(
					s.Height(a.metrics.barH), s.Width(s.Fill), s.Padding(0, space12),
					s.BorderColor(p.lineSoft), s.Align(s.Center), s.BorderWidth(1, 0, 0, 0),
				).Children(func() {
					ui.Icon(iconShieldDone).Style(s.Width(11), s.Height(11), s.TextColor(p.success))
					ui.Text("应用前自动创建备份").Style(
						s.FontSize(a.metrics.fontCaption), s.TextColor(p.text3), s.Grow(1),
					)
					ui.Text(func() string {
						entries, ignored := batchParse(b.text.Get())
						meta := fmt.Sprintf("%d 个条目", len(entries))
						if ignored > 0 {
							meta += fmt.Sprintf(" · 忽略 %d 个空条目", ignored)
						}
						return meta
					}).Style(s.FontSize(a.metrics.fontCaption), s.TextColor(p.text3))
				})
			})
			a.divider(false, p.line)
			ui.Column().Style(s.Grow(batchRightFlex), s.Basis(0), s.Height(s.Fill), s.Background(p.surface2)).Children(func() {
				ui.Dynamic(func() {
					target := b.target.Get()
					text := b.text.Get()
					info := analyzeBatch(b.originalValue, text)
					entries, _ := batchParse(text)
					ui.Row().Style(
						s.Height(a.metrics.paneHeaderH), s.Width(s.Fill), s.Padding(0, space12),
						s.BorderColor(p.lineSoft), s.Align(s.Center), s.Gap(space6),
						s.BorderWidth(0, 0, 1, 0),
					).Children(func() {
						ui.Text("解析结果").Style(
							s.FontSize(a.metrics.fontSmall),
							s.FontWeight(s.Weight(weightSemibold)),
							s.TextColor(p.text2),
						)
						a.chip(fmt.Sprint(len(entries)), p.text3, p.surface3)
						ui.Spacer().Style(s.Grow(1))
						ui.Textf("%s · %d → %d 项", target, len(info.original), len(entries)).Style(
							s.FontSize(a.metrics.fontCaption), s.TextColor(p.text3), s.SingleLine(true),
						)
					})
					ui.ScrollView().Style(s.Grow(1), s.Padding(space6, space4, space12, space6)).Children(func() {
						a.batchStats(info)
						if len(entries) == 0 && len(info.original) > 0 {
							a.batchCallout(iconAlert, p.dangerSoft, p.danger, "应用后此变量的值为空。")
						} else if len(entries) == 0 {
							a.batchCallout(iconInfo, p.surface2, p.text3, "粘贴内容后，这里会显示解析出的条目。")
						}
						if info.reordered {
							a.batchCallout(iconInfo, p.warnSoft, p.warn, "条目顺序已调整，PATH 会按新顺序查找程序。")
						}
						if len(info.duplicates) > 0 {
							uniq := uniqueStrings(info.duplicates)
							a.batchCallout(iconAlert, p.warnSoft, p.warn,
								fmt.Sprintf("%d 个重复条目 · %s。重复项通常不会再次生效。", len(uniq), strings.Join(firstN(uniq, 2), "、")))
						}
						if len(entries) > 0 {
							ui.Textf("新值条目  %d", len(entries)).Style(
								s.FontSize(a.metrics.fontCaption),
								s.FontWeight(s.Weight(weightSemibold)),
								s.LetterSpacing(0.5), s.TextColor(p.text3), s.Padding(space2, space4),
							)
							for i, e := range entries {
								isNew := !containsFold(info.original, e)
								a.batchEntry(i+1, max(len(entries), len(info.removed)), e, isNew, false)
							}
						}
						if len(info.removed) > 0 {
							ui.Textf("将移除  %d", len(info.removed)).Style(
								s.FontSize(a.metrics.fontCaption),
								s.FontWeight(s.Weight(weightSemibold)),
								s.LetterSpacing(0.5), s.TextColor(p.text3), s.Padding(space8, space4, space2, space4),
							)
							for i, e := range info.removed {
								a.batchEntry(i+1, max(len(entries), len(info.removed)), e, false, true)
							}
						}
					})
				})
			})
		})
	})
	ui.Shortcut(0, ui.KeyEscape, func() {
		if !a.modalOpen.Get() {
			a.closeBatch()
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyEnter, func() {
		if !a.modalOpen.Get() {
			a.applyBatch()
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyS, func() {
		if !a.modalOpen.Get() {
			a.applyBatch()
		}
	})
}

func (a *App) batchStats(info batchInfo) {
	p := a.pal
	ui.Row().Style(s.Width(s.Fill), s.Gap(space4), s.Padding(space2, space4, space6, space4)).Children(func() {
		if len(info.added) > 0 {
			a.statChip(fmt.Sprintf("+%d 新增", len(info.added)), iconPlus, p.success, p.successSoft)
		}
		if len(info.removed) > 0 {
			a.statChip(fmt.Sprintf("−%d 移除", len(info.removed)), iconMinus, p.danger, p.dangerSoft)
		}
		if info.reordered {
			a.statChip("顺序调整", iconUnfold, p.warn, p.warnSoft)
		}
		if !info.hasChanges {
			a.statChip("与当前值一致", iconCheck, p.success, p.successSoft)
		}
	})
}

func (a *App) statChip(label string, icon *ui.SVG, fg, bg s.Color) {
	ui.Row().Style(
		s.Padding(space2, space4), s.Radius(radiusControl), s.Background(bg),
		s.Gap(space2), s.Align(s.Center),
	).Children(func() {
		ui.Icon(icon).Style(s.Width(9), s.Height(9), s.TextColor(fg))
		ui.Text(label).Style(
			s.FontSize(a.metrics.fontCaption),
			s.FontWeight(s.Weight(weightSemibold)),
			s.TextColor(fg),
		)
	})
}

func (a *App) batchCallout(icon *ui.SVG, bg, fg s.Color, text string) {
	ui.Row().Style(
		s.Width(s.Fill), s.Margin(0, space4, space6, space4), s.Padding(space6, space8),
		s.Radius(radiusControl), s.Background(bg), s.Gap(space6), s.Align(s.Start),
	).Children(func() {
		ui.Icon(icon).Style(s.Width(10), s.Height(10), s.TextColor(fg))
		ui.Text(text).Style(s.FontSize(a.metrics.fontCaption), s.TextColor(fg), s.MaxLines(4))
	})
}

func (a *App) batchEntry(index, count int, text string, added, removed bool) {
	p := a.pal
	bg := p.surface
	border := p.line
	fg := p.text2
	mark := ""
	if added {
		bg = p.successSoft
		border = p.successSoft
		fg = p.success
		mark = "+"
	}
	if removed {
		bg = p.dangerSoft
		border = p.dangerSoft
		fg = p.danger
		mark = "−"
	}
	ui.Row().Style(
		s.Width(s.Fill), s.Margin(0, 0, space2, 0), s.Padding(space4, space8),
		s.Radius(radiusControl), s.Background(bg), s.BorderWidth(1), s.BorderColor(border),
		s.Align(s.Start), s.Gap(space8),
	).Children(func() {
		a.listNumber(index, count)
		// Reserve the status column even for unchanged entries.
		ui.Text(mark).Style(
			s.Font(monoFont), s.FontSize(a.metrics.fontSmall), s.TextColor(fg),
			s.Width(a.metrics.fontSmall), s.TextAlign(s.Center),
		)
		ui.Text(text).Style(
			s.Font(monoFont), s.FontSize(a.metrics.fontSmall), s.TextColor(fg),
			s.Grow(1), s.MinWidth(0),
		)
	})
}

// batchEditorTextWidth returns how wide the batch editor's text pane is: as
// wide as its widest line, but filling the viewport when that fits.
func (a *App) batchEditorTextWidth(text string) float32 {
	viewport, _ := a.batchEditorViewport(text)
	widest, widestRunes := "", 0
	for line := range strings.SplitSeq(text, "\n") {
		if n := utf8.RuneCountInString(line); n > widestRunes {
			widest, widestRunes = line, n
		}
	}
	if widest == "" {
		return viewport
	}
	layout := ui.ShapeText(widest, s.Of(s.Font(monoFont), s.FontSize(a.metrics.fontBody)), 1e6)
	if w := layout.Width + 12; w < viewport {
		return viewport
	} else {
		return w
	}
}

// batchEditorViewport estimates the space the batch editor's text pane gets,
// from the window's size and the measurements of the pane around it, so that
// the pane fills it: the text pane scrolls sideways only as long as a line
// is wider than this, and is as tall as this at least.
func (a *App) batchEditorViewport(text string) (width, height float32) {
	size := a.size.Get()
	w, h := size.Width, size.Height
	titleBar := a.bar.Get().Height
	if titleBar < a.metrics.titleBarH {
		titleBar = a.metrics.titleBarH
	}
	left := (w - batchDividerWidth) * batchLeftFlex / (batchLeftFlex + batchRightFlex)
	width = left - 2*batchBodyPadH - 2*batchBoxBorder - 2*batchBoxPadH - numberColumnWidth(strings.Count(text, "\n")+1, a.metrics.fontBody) - batchGutterGap
	height = h - titleBar - a.metrics.pageHeaderH - a.metrics.paneHeaderH - a.metrics.barH -
		2*batchBodyPadV - 2*batchBoxBorder - 2*batchBoxPadV
	if width < 120 {
		width = 120
	}
	if floor := 3 * a.metrics.lineBody; height < floor {
		height = floor
	}
	return width, height
}

func (a *App) applyBatch() {
	b := &a.batch
	if !b.open.Get() {
		return
	}
	entries, _ := batchParse(b.text.Get())
	info := analyzeBatch(b.originalValue, b.text.Get())
	if !info.hasChanges {
		return
	}
	if len(entries) == 0 && len(info.original) > 0 {
		a.setModal(&modalState{
			icon:    iconAlert,
			title:   "清空变量值？",
			message: fmt.Sprintf("将把 “%s” 的值清空。应用前会自动备份，可在 5 秒内撤销。", b.target.Get()),
			confirm: "清空并应用",
			cancel:  "取消",
			danger:  true,
			onConfirm: func() {
				a.applyBatchValue(b.scope, b.targetName, "")
			},
		})
		return
	}
	value := strings.Join(entries, ";")
	a.applyBatchValue(b.scope, b.targetName, value)
}
