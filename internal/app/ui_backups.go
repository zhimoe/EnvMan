package app

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) backupsView() {
	if !a.backupsOpen.Peek() {
		return
	}
	p := a.pal
	ui.Overlay(func() {
		back := ui.Row().Style(
			s.Position(s.Absolute), s.Left(0), s.Top(a.metrics.titleBarH),
			s.Right(0), s.Bottom(0), s.Align(s.Center), s.Justify(s.Center),
			s.Background(s.RGBA(0, 0, 0, 0.38)),
		).Modal()
		back.Children(func() {
			panel := ui.Column().Style(
				s.Width(500), s.Padding(space16), s.Radius(radiusOverlay),
				s.Background(p.surface), s.BorderWidth(1), s.BorderColor(p.line),
				s.Shadow(s.BoxShadow{X: 0, Y: 18, Blur: 50, Spread: 0, Color: s.RGBA(0, 0, 0, 0.35)}),
			).Role(ui.RoleDialog).Label("备份历史")
			panel.Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(space8)).Children(func() {
					ui.Row().Style(
						s.Width(32), s.Height(32), s.Radius(tileRadius(32)),
						s.Background(p.accentSoft), s.Align(s.Center), s.Justify(s.Center),
					).Children(func() {
						ui.Icon(iconClock).Style(s.Width(16), s.Height(16), s.TextColor(p.accent))
					})
					ui.Column().Style(s.Grow(1), s.Gap(space2)).Children(func() {
						ui.Text("备份历史").Style(
							s.FontSize(a.metrics.fontSubtitle),
							s.FontWeight(s.Weight(weightSemibold)),
							s.TextColor(p.text),
						)
						ui.Text("每次应用更改前自动创建快照，最多保留 20 份。").Style(
							s.FontSize(a.metrics.fontCaption), s.TextColor(p.text3),
						)
					})
					a.iconButton(iconX, "关闭", a.metrics.controlXs, func() { a.backupsOpen.Set(false) })
				})
				ui.Box().Style(s.Height(space12))
				ui.Dynamic(func() {
					err := a.snapshotsErr.Get()
					snapshots := a.snapshots.Get()
					if err != "" {
						ui.Text(err).Style(s.TextColor(p.danger))
					} else if len(snapshots) == 0 {
						ui.Column().Style(
							s.Width(s.Fill), s.Padding(space32), s.Align(s.Center),
							s.Justify(s.Center), s.Gap(space8),
						).Children(func() {
							ui.Icon(iconClock).Style(s.Width(22), s.Height(22), s.TextColor(p.text3))
							ui.Text("还没有备份").Style(
								s.FontSize(a.metrics.fontBody),
								s.FontWeight(s.Weight(weightSemibold)),
								s.TextColor(p.text2),
							)
							ui.Text("应用更改后，这里会出现快照。").Style(
								s.FontSize(a.metrics.fontSmall), s.TextColor(p.text3),
							)
						})
					} else {
						ui.ScrollView().Style(s.MaxHeight(430)).Children(func() {
							ui.Column().Style(s.Gap(space4)).Children(func() {
								for _, snap := range snapshots {
									a.backupRow(snap)
								}
							})
						})
					}
				})
				ui.Box().Style(s.Height(space12))
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
					a.button("关闭", nil, buttonSecondary, true, func() { a.backupsOpen.Set(false) })
				})
			})
			panel.OnPressOutside(func() {
				if !a.modalOpen.Get() {
					a.backupsOpen.Set(false)
				}
			})
			back.OverlayShortcut(0, ui.KeyEscape, func() {
				if !a.modalOpen.Get() {
					a.backupsOpen.Set(false)
				}
			})
		})
	})
}

func (a *App) backupRow(snap Snapshot) {
	p := a.pal
	ui.Row().Style(
		s.Width(s.Fill), s.Padding(space8, space8), s.Radius(radiusOverlay),
		s.Background(p.surface2), s.BorderWidth(1), s.BorderColor(p.line),
		s.Align(s.Center), s.Gap(space8),
	).Children(func() {
		ui.Row().Style(
			s.Width(27), s.Height(27), s.Radius(tileRadius(27)),
			s.Background(p.surface), s.BorderWidth(1), s.BorderColor(p.line),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			ui.Icon(iconClock).Style(s.Width(13), s.Height(13), s.TextColor(p.text3))
		})
		ui.Column().Style(s.Grow(1), s.Gap(space2)).Children(func() {
			ui.Row().Style(s.Gap(space6), s.Align(s.Center)).Children(func() {
				note := snap.Note
				if note == "" {
					note = "环境变量快照"
				}
				ui.Text(note).Style(
					s.FontSize(a.metrics.fontSmall),
					s.FontWeight(s.Weight(weightSemibold)),
					s.TextColor(p.text), s.SingleLine(true),
				)
				a.scopePill(snap.Scope)
			})
			ui.Textf("%s · %d 个变量", snap.Time.Local().Format("2006-01-02 15:04"), len(snap.Variables)).
				Style(s.FontSize(a.metrics.fontCaption), s.TextColor(p.text3))
		})
		a.textButton("恢复", true, func() {
			a.confirmRestore(snap)
		})
	})
}

func (a *App) confirmRestore(snap Snapshot) {
	t := snap.Time.Local().Format("2006-01-02 15:04")
	names := make([]string, 0, len(snap.Variables))
	for _, v := range snap.Variables {
		names = append(names, v.Name)
	}
	focus := ""
	if len(names) > 0 {
		focus = names[0]
		for _, n := range names {
			if strings.EqualFold(n, "Path") {
				focus = n
				break
			}
		}
	}
	a.setModal(&modalState{
		icon:    iconClock,
		title:   "恢复此快照？",
		message: fmt.Sprintf("将把%s恢复到 %s 的状态，共 %d 个变量。\n\n当前状态会先自动备份。", snap.Scope.String(), t, len(snap.Variables)),
		confirm: "恢复快照",
		cancel:  "取消",
		danger:  true,
		onConfirm: func() {
			before := cloneVars(a.variables(snap.Scope))
			a.backupsOpen.Set(false)
			a.commit(snap.Scope, cloneVars(snap.Variables), "恢复快照", "已恢复备份快照", focus, before)
		},
	})
}
