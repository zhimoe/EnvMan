package app

import "github.com/egoist/mygo"

type ThemeMode int

const (
	ThemeSystem ThemeMode = iota
	ThemeLight
	ThemeDark
)

func (m ThemeMode) String() string {
	switch m {
	case ThemeLight:
		return "light"
	case ThemeDark:
		return "dark"
	default:
		return "system"
	}
}

func parseThemeMode(s string) ThemeMode {
	switch s {
	case "light":
		return ThemeLight
	case "dark":
		return ThemeDark
	default:
		return ThemeSystem
	}
}

type appSettings struct {
	Theme string `json:"theme,omitempty"`
}

func (a *App) toggleTheme() {
	switch a.themeMode.Get() {
	case ThemeSystem:
		if a.lastDark {
			a.themeMode.Set(ThemeLight)
		} else {
			a.themeMode.Set(ThemeDark)
		}
	case ThemeDark:
		a.themeMode.Set(ThemeLight)
	default:
		a.themeMode.Set(ThemeDark)
	}
	a.saveSettings()
	if a.win != nil {
		src := mygo.ThemeLight
		if a.themeMode.Get() == ThemeDark {
			src = mygo.ThemeDark
		}
		a.win.SetWindowButtonsTheme(src)
	}
}

func (a *App) saveSettings() {
	_ = a.store.SaveSettings(appSettings{Theme: a.themeMode.Get().String()})
}

func (a *App) loadSettings() appSettings {
	var settings appSettings
	_ = a.store.LoadSettings(&settings)
	return settings
}
