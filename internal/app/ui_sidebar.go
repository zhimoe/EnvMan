package app

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) sideItem(icon *ui.SVG, label string, count int, active bool, accent style.Color, locked bool, onClick func()) {
	p := a.pal
	bg := style.Transparent
	border := style.Transparent
	fg := p.text2
	iconColor := p.text3
	if active {
		bg = p.surface
		border = p.line
		fg = p.text
		iconColor = accent
	}
	b := ui.ButtonBase().Style(
		style.Height(a.metrics.controlMd), style.Width(style.Fill),
		style.Padding(0, space8), style.Radius(radiusControl), style.Gap(space8),
		style.Background(bg), style.BorderWidth(1), style.BorderColor(border),
		style.Cursor(style.CursorPointer),
	)
	if !active {
		b.Style(style.Hover(style.Background(p.surface2), style.BorderColor(p.lineSoft)))
	}
	b.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(style.Width(15), style.Height(15), style.TextColor(iconColor))
		}
		ui.Text(label).Style(
			style.FontSize(a.metrics.fontBody),
			style.FontWeight(style.Weight(weightMedium)),
			style.TextColor(fg), style.Grow(1), style.SingleLine(true),
		)
		if locked {
			ui.Icon(iconLock).Style(style.Width(11), style.Height(11), style.TextColor(p.text3))
		}
		if count >= 0 {
			fg2, bg2 := p.text3, p.surface3
			if active {
				fg2, bg2 = accent, p.accentSoft
			}
			ui.Row().Style(style.Padding(1.5, space4), style.Radius(radiusPill), style.Background(bg2)).Children(func() {
				ui.Text(fmt.Sprint(count)).Style(
					style.FontSize(a.metrics.fontCaption),
					style.FontWeight(style.Weight(weightSemibold)),
					style.TextColor(fg2),
				)
			})
		}
	})
	if onClick != nil {
		b.OnClick(onClick)
	}
}

func (a *App) sidebar() {
	p := a.pal
	ui.Dynamic(func() {
		scope := a.scope.Get()
		filter := a.filter.Get()
		admin := a.admin.Get()
		snapshotCount := len(a.snapshots.Get())
		ui.Column().Style(
			style.Width(a.sidebarWidth()), style.Height(style.Fill),
			style.Background(p.sidebar), style.BorderColor(p.line),
			style.Padding(space12, space8, space8, space8), style.BorderWidth(0, 1, 0, 0),
		).Children(func() {
			a.sectionLabel("变量范围")
			ui.Box().Style(style.Height(space2))
			a.sideItem(iconUser, "用户变量", a.scopeCount(ScopeUser), scope == ScopeUser, p.accent, false, func() {
				a.switchScope(ScopeUser)
			})
			a.sideItem(iconShield, "系统变量", a.scopeCount(ScopeSystem), scope == ScopeSystem, p.warn, !admin, func() {
				a.switchScope(ScopeSystem)
			})

			ui.Box().Style(style.Height(space16))
			a.sectionLabel("快速查看")
			ui.Box().Style(style.Height(space2))
			a.sideItem(iconLayers, "全部变量", a.scopeCount(scope), filter == ViewAll, p.accent, false, func() {
				a.switchView(ViewAll)
			})
			a.sideItem(iconRoute, "PATH 路径", -1, filter == ViewPath, p.accent, false, func() {
				a.switchView(ViewPath)
			})
			a.sideItem(iconList, "多值变量", a.multiCount(scope), filter == ViewMulti, p.accent, false, func() {
				a.switchView(ViewMulti)
			})
			a.sideItem(iconBraces, "含变量引用", a.refCount(scope), filter == ViewRefs, p.accent, false, func() {
				a.switchView(ViewRefs)
			})

			ui.Spacer().Style(style.Grow(1))
			a.adminCard(admin)
			ui.Box().Style(style.Height(space6))
			a.sideItem(iconClock, "备份历史", snapshotCount, false, p.accent, false, func() {
				a.backupsOpen.Set(true)
			})
		})
	})
}

func (a *App) adminCard(admin bool) {
	p := a.pal
	bg := p.surface
	border := p.line
	iconBg := p.warnSoft
	iconFg := p.warn
	title := "标准权限"
	sub := "保存系统变量时提权"
	if admin {
		bg = p.successSoft
		border = p.successSoft
		iconBg = p.successSoft
		iconFg = p.success
		title = "管理员权限"
		sub = "可修改系统变量"
	}
	card := ui.Column().Style(
		style.Width(style.Fill), style.Radius(radiusOverlay),
		style.Background(bg), style.BorderWidth(1), style.BorderColor(border),
		style.Padding(space8, space8), style.Gap(space4),
	)
	card.Children(func() {
		ui.Row().Style(style.Gap(space8), style.Align(style.Center)).Children(func() {
			ui.Row().Style(
				style.Width(24), style.Height(24), style.Radius(tileRadius(24)),
				style.Background(iconBg), style.Align(style.Center), style.Justify(style.Center),
			).Children(func() {
				icon := iconShield
				if admin {
					icon = iconShieldDone
				}
				ui.Icon(icon).Style(style.Width(14), style.Height(14), style.TextColor(iconFg))
			})
			ui.Column().Style(style.Grow(1), style.Gap(0)).Children(func() {
				ui.Text(title).Style(
					style.FontSize(a.metrics.fontSmall),
					style.FontWeight(style.Weight(weightSemibold)),
					style.TextColor(p.text),
				)
				ui.Text(sub).Style(style.FontSize(a.metrics.fontCaption), style.TextColor(p.text3))
			})
		})
		if !admin {
			link := ui.ButtonBase().Style(
				style.Height(a.metrics.controlXs), style.Padding(0), style.Gap(space2),
				style.Cursor(style.CursorPointer),
				style.Hover(style.Background(p.warnSoft)),
			)
			link.Label("以管理员身份重启")
			link.Children(func() {
				ui.Text("以管理员身份重启").Style(
					style.FontSize(a.metrics.fontCaption),
					style.FontWeight(style.Weight(weightSemibold)),
					style.TextColor(p.warn),
				)
				ui.Icon(iconArrowRight).Style(style.Width(10), style.Height(10), style.TextColor(p.warn))
			})
			link.OnClick(func() {
				a.requestAdmin()
			})
		}
	})
}

func (a *App) sidebarWidth() float32 {
	w := a.size.Get().Width
	switch {
	case w < 1000:
		return 158
	case w < 1120:
		return 172
	default:
		return 184
	}
}
