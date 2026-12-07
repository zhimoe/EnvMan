package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// buildThemeForDark returns the app's compact theme, its color palette and the
// metrics for the given dark appearance and current preferences.
func (a *App) buildThemeForDark(dark bool) (*ui.Theme, palette, metrics) {
	prefs := a.ctx.Preferences()
	p, m := a.buildAppearance(dark, prefs)
	base := ui.LightTheme()
	if dark {
		base = ui.DarkTheme()
	}
	t := *base
	t.Dark = dark
	t.Spacing = space4
	t.FontSize = m.fontBody
	t.Radius = radiusControl
	t.Font = ""
	t.Background = p.window
	t.Surface = p.surface
	t.SurfaceHover = p.surface2
	t.SurfacePressed = p.surface3
	t.Border = p.line
	t.Text = p.text
	t.TextMuted = p.text3
	t.Accent = p.accent
	t.AccentHover = p.accentHover
	t.AccentPressed = p.accentPress
	t.AccentText = p.accentText
	t.Danger = p.danger
	t.Warning = p.warn
	t.Success = p.success
	t.Selection = p.accentSoft2
	t.Focus = p.accent.Alpha(0.55)
	t.Scrollbar = p.text3.Alpha(0.35)
	t.ScrollbarWidth = 6
	if dark {
		t.Inverse = s.Hex("#e9ebf1")
		t.InverseText = s.Hex("#17181e")
	} else {
		t.Inverse = s.Hex("#1d1f26")
		t.InverseText = s.Hex("#f3f4f7")
	}
	if prefs.HighContrast {
		t.Focus = p.text
		t.Scrollbar = p.text
	}
	return &t, p, m
}

func (a *App) buildAppearance(dark bool, prefs ui.Preferences) (palette, metrics) {
	p := lightPalette()
	if dark {
		p = darkPalette()
	}
	if prefs.HighContrast {
		p = contrastPalette(dark)
	}
	scale := max(prefs.TextScale, 1)
	return p, newMetrics(scale)
}
