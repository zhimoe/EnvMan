package app

import s "github.com/egoist/mygo/style"

type palette struct {
	window      s.Color
	sidebar     s.Color
	surface     s.Color
	surface2    s.Color
	surface3    s.Color
	text        s.Color
	text2       s.Color
	text3       s.Color
	line        s.Color
	lineSoft    s.Color
	accent      s.Color
	accentHover s.Color
	accentPress s.Color
	accentText  s.Color
	accentSoft  s.Color
	accentSoft2 s.Color
	warn        s.Color
	warnSoft    s.Color
	danger      s.Color
	dangerText  s.Color
	dangerSoft  s.Color
	success     s.Color
	successSoft s.Color
	hit         s.Color
	dark        bool
}

func lightPalette() palette {
	return palette{
		window:      s.Hex("#f5f6f8"),
		sidebar:     s.Hex("#eff1f4"),
		surface:     s.Hex("#ffffff"),
		surface2:    s.Hex("#f8f9fb"),
		surface3:    s.Hex("#f1f2f6"),
		text:        s.Hex("#1b1c21"),
		text2:       s.Hex("#5b5e68"),
		text3:       s.Hex("#626570"),
		line:        s.Hex("#e5e7ec"),
		lineSoft:    s.Hex("#edeef2"),
		accent:      s.Hex("#4a5cf0"),
		accentHover: s.Hex("#3d4ddb"),
		accentPress: s.Hex("#3342c4"),
		accentText:  s.Hex("#ffffff"),
		accentSoft:  s.RGBA(74, 92, 240, 0.09),
		accentSoft2: s.RGBA(74, 92, 240, 0.16),
		warn:        s.Hex("#a95c08"),
		warnSoft:    s.RGBA(196, 108, 16, 0.11),
		danger:      s.Hex("#bd2934"),
		dangerText:  s.Hex("#ffffff"),
		dangerSoft:  s.RGBA(220, 61, 67, 0.09),
		success:     s.Hex("#13753e"),
		successSoft: s.RGBA(24, 138, 74, 0.10),
		hit:         s.RGBA(255, 198, 0, 0.28),
	}
}

func darkPalette() palette {
	return palette{
		window:      s.Hex("#0f1014"),
		sidebar:     s.Hex("#0c0d11"),
		surface:     s.Hex("#17181e"),
		surface2:    s.Hex("#1c1e25"),
		surface3:    s.Hex("#20222b"),
		text:        s.Hex("#eceef3"),
		text2:       s.Hex("#a7abb7"),
		text3:       s.Hex("#7f8492"),
		line:        s.Hex("#242731"),
		lineSoft:    s.Hex("#1f222a"),
		accent:      s.Hex("#8090ff"),
		accentHover: s.Hex("#93a1ff"),
		accentPress: s.Hex("#6d7df0"),
		accentText:  s.Hex("#10121a"),
		accentSoft:  s.RGBA(128, 144, 255, 0.12),
		accentSoft2: s.RGBA(128, 144, 255, 0.20),
		warn:        s.Hex("#e5a44a"),
		warnSoft:    s.RGBA(229, 164, 74, 0.12),
		danger:      s.Hex("#ff6a70"),
		dangerText:  s.Hex("#10121a"),
		dangerSoft:  s.RGBA(255, 106, 112, 0.12),
		success:     s.Hex("#4ecb85"),
		successSoft: s.RGBA(78, 203, 133, 0.12),
		hit:         s.RGBA(255, 210, 80, 0.22),
		dark:        true,
	}
}

// contrastPalette is a deterministic fallback: the framework exposes the
// contrast preference, but not the Windows user's custom contrast colors.
func contrastPalette(dark bool) palette {
	p := lightPalette()
	bg, fg := s.Hex("#ffffff"), s.Hex("#000000")
	accent := s.Hex("#000080")
	if dark {
		p = darkPalette()
		bg, fg = fg, bg
		accent = s.Hex("#ffff00")
	}
	p.window, p.sidebar, p.surface, p.surface2, p.surface3 = bg, bg, bg, bg, bg
	p.text, p.text2, p.text3, p.line, p.lineSoft = fg, fg, fg, fg, fg
	p.accent, p.accentHover, p.accentPress, p.accentText = accent, accent, accent, bg
	p.accentSoft, p.accentSoft2 = bg, bg
	p.warn, p.danger, p.success, p.dangerText = fg, fg, fg, bg
	p.warnSoft, p.dangerSoft, p.successSoft = bg, bg, bg
	p.hit = accent.Alpha(0.15)
	return p
}
