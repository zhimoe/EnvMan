package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// setModal shows m, replacing and remounting any modal already open.
func (a *App) setModal(m *modalState) {
	a.modal = *m
	a.modalRev.Set(a.modalRev.Peek() + 1)
	a.modalOpen.Set(true)
}

func (a *App) dismissModal(confirm bool) {
	m := a.modal
	a.modalOpen.Set(false)
	if confirm {
		if m.onConfirm != nil {
			m.onConfirm()
		}
	} else if m.onCancel != nil {
		m.onCancel()
	}
}

func (a *App) modalView() {
	m := &a.modal
	p := a.pal
	icon := m.icon
	if icon == nil {
		if m.danger {
			icon = iconTrash
		} else {
			icon = iconInfo
		}
	}
	iconBg, iconFg := p.accentSoft, p.accent
	if m.danger {
		iconBg, iconFg = p.dangerSoft, p.danger
	} else if icon == iconShield || icon == iconAlert {
		iconBg, iconFg = p.warnSoft, p.warn
	}
	ui.Overlay(func() {
		back := ui.Row().Style(
			s.Position(s.Absolute), s.Left(0), s.Top(a.metrics.titleBarH),
			s.Right(0), s.Bottom(0), s.Align(s.Center), s.Justify(s.Center),
			s.Background(s.RGBA(0, 0, 0, 0.44)),
		).Modal()
		back.Children(func() {
			panel := ui.Column().Style(
				s.Width(400), s.Padding(space16), s.Radius(radiusOverlay),
				s.Background(p.surface), s.BorderWidth(1), s.BorderColor(p.line),
				s.Shadow(s.BoxShadow{X: 0, Y: 18, Blur: 50, Spread: 0, Color: s.RGBA(0, 0, 0, 0.35)}),
			).Role(ui.RoleDialog).Label(m.title)
			panel.Children(func() {
				ui.Row().Style(
					s.Width(34), s.Height(34), s.Radius(tileRadius(34)),
					s.Background(iconBg), s.Align(s.Center), s.Justify(s.Center),
				).Children(func() {
					ui.Icon(icon).Style(s.Width(17), s.Height(17), s.TextColor(iconFg))
				})
				ui.Box().Style(s.Height(space8))
				ui.Text(m.title).Style(
					s.FontSize(a.metrics.fontSubtitle),
					s.FontWeight(s.Weight(weightSemibold)),
					s.TextColor(p.text),
				)
				ui.Box().Style(s.Height(space4))
				ui.Text(m.message).Style(
					s.FontSize(a.metrics.fontSmall), s.TextColor(p.text2), s.MaxLines(12),
				)
				ui.Box().Style(s.Height(space16))
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(space8)).Children(func() {
					cancelLabel := m.cancel
					if cancelLabel == "" {
						cancelLabel = "取消"
					}
					confirmLabel := m.confirm
					if confirmLabel == "" {
						confirmLabel = "确定"
					}
					a.button(cancelLabel, nil, buttonSecondary, true, func() {
						a.dismissModal(false)
					})
					kind := buttonPrimary
					if m.danger {
						kind = buttonDanger
					}
					a.button(confirmLabel, nil, kind, true, func() {
						a.dismissModal(true)
					})
				})
			})
			panel.OnPressOutside(func() {
				a.dismissModal(false)
			})
			back.OverlayShortcut(0, ui.KeyEscape, func() {
				a.dismissModal(false)
			})
		})
	})
}
