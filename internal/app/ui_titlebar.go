package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) titlebar() {
	c := ui.Current()
	bar := c.TitleBar()
	ui.Dynamic(func() {
		p := a.pal
		b := bar.Get()
		h := a.metrics.titleBarH
		if b.Height > h {
			h = b.Height
		}
		padL := b.Left + 12
		padR := b.Right + 10
		if b.Left == 0 {
			padL = 12
		}
		if b.Right == 0 {
			padR = 10
		}
		row := ui.Row().Style(
			s.Height(h), s.Width(s.Fill), s.Padding(0, padR, 0, padL),
			s.Background(p.sidebar), s.BorderColor(p.line),
			s.Align(s.Center), s.BorderWidth(0, 0, 1, 0),
		).DragWindow()
		row.Children(func() {
			ui.Row().Style(s.Gap(space8), s.Align(s.Center)).Children(func() {
				ui.Row().Style(
					s.Width(21), s.Height(21), s.Radius(tileRadius(21)),
					s.Background(p.accent), s.Align(s.Center), s.Justify(s.Center),
				).Children(func() {
					ui.Icon(iconSliders).Style(s.Width(15), s.Height(15), s.TextColor(p.accentText))
				})
				ui.Text("EnvMan").Style(
					s.FontSize(a.metrics.fontBody),
					s.FontWeight(s.Weight(weightSemibold)),
					s.TextColor(p.text),
				)
			})
			ui.Spacer().Style(s.Grow(1))
			themeIcon := iconMoon
			tip := "切换到深色外观"
			if a.lastDark {
				themeIcon = iconSun
				tip = "切换到浅色外观"
			}
			a.iconButtonColor(themeIcon, tip, a.metrics.controlSm, p.text3, func() {
				a.toggleTheme()
			})
		})
	})
}
