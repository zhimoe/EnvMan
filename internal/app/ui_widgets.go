package app

import (
	"fmt"
	"runtime"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// boolReader turns what a property takes as a boolean binding into a reader:
// a plain bool, a function or a signal.
func boolReader(v any) func() bool {
	switch x := v.(type) {
	case bool:
		return func() bool { return x }
	case func() bool:
		return x
	case *ui.Signal[bool]:
		return x.Get
	case nil:
		return func() bool { return false }
	}
	return func() bool { return false }
}

func (a *App) iconButtonBase(icon *ui.SVG, tip string, size float32) ui.Element {
	p := a.pal
	b := ui.ButtonBase().Style(
		style.Width(size), style.Height(size),
		style.Radius(radiusControl), style.Align(style.Center), style.Justify(style.Center),
		style.Cursor(style.CursorPointer),
		style.Hover(style.Background(p.surface3)),
	)
	if tip != "" {
		b.Label(tip).Tooltip(tip)
	}
	b.Children(func() {
		ui.Icon(icon).Style(
			style.Width(size*0.54), style.Height(size*0.54),
			style.TextColor(p.text3),
		)
	})
	return b
}

func (a *App) iconButton(icon *ui.SVG, tip string, size float32, onClick func()) {
	b := a.iconButtonBase(icon, tip, size)
	if onClick != nil {
		b.OnClick(onClick)
	}
}

func (a *App) iconButtonColor(icon *ui.SVG, tip string, size float32, color style.Color, onClick func()) {
	p := a.pal
	b := ui.ButtonBase().Style(
		style.Width(size), style.Height(size),
		style.Radius(radiusControl), style.Align(style.Center), style.Justify(style.Center),
		style.Cursor(style.CursorPointer),
		style.Hover(style.Background(p.surface3)),
	)
	b.Label(tip).Tooltip(tip)
	b.Children(func() {
		ui.Icon(icon).Style(
			style.Width(size*0.54), style.Height(size*0.54),
			style.TextColor(color),
		)
	})
	if onClick != nil {
		b.OnClick(onClick)
	}
}

type buttonKind int

const (
	buttonPrimary buttonKind = iota
	buttonSecondary
	buttonGhost
	buttonDanger
	buttonText
)

// button makes a button whose look and input follow its enabled binding.
func (a *App) button(label string, icon *ui.SVG, kind buttonKind, enabled any, onClick func()) {
	p := a.pal
	on := boolReader(enabled)
	h := a.metrics.controlMd
	px := space12
	fg := p.text2
	bg := p.surface
	border := p.line
	hover := p.surface2
	if kind == buttonPrimary {
		fg = p.accentText
		bg = p.accent
		border = p.accent
		hover = p.accentHover
	} else if kind == buttonGhost {
		fg = p.text2
		bg = p.surface3
		border = p.surface3
		hover = p.line
	} else if kind == buttonDanger {
		fg = p.dangerText
		bg = p.danger
		border = p.danger
		hover = p.danger
	} else if kind == buttonText {
		h = a.metrics.controlXs
		px = space6
		fg = p.accent
		bg = style.Transparent
		border = style.Transparent
		hover = p.accentSoft
	}
	disabledBg, disabledFg, disabledBorder := p.surface3, p.text3, p.line
	if kind == buttonText {
		disabledBg, disabledBorder = style.Transparent, style.Transparent
	}
	colorOf := func(onColor, offColor style.Color) func() style.Color {
		return func() style.Color {
			if on() {
				return onColor
			}
			return offColor
		}
	}
	b := ui.ButtonBase().Style(
		style.Height(h), style.Padding(0, px), style.Radius(radiusControl), style.Gap(space6),
		style.Cursor(style.CursorPointer),
		style.Background(colorOf(bg, disabledBg)),
		style.BorderWidth(1),
		style.BorderColor(colorOf(border, disabledBorder)),
		style.TextColor(colorOf(fg, disabledFg)),
		style.FontSize(a.metrics.fontBody),
		style.FontWeight(style.Weight(weightSemibold)),
		// A disabled button takes no input, so its hover never shows: the
		// state's attributes stay constants.
		style.Hover(style.Background(hover)),
	)
	b.Label(label)
	b.Disabled(func() bool { return !on() })
	b.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(
				style.Width(14), style.Height(14),
				style.TextColor(colorOf(fg, disabledFg)),
			)
		}
		ui.Text(label).Style(
			style.FontSize(a.metrics.fontBody),
			style.FontWeight(style.Weight(weightSemibold)),
			style.TextColor(colorOf(fg, disabledFg)),
			style.SingleLine(true),
		)
	})
	if onClick != nil {
		b.OnClick(func() {
			if on() {
				onClick()
			}
		})
	}
}

func (a *App) textButton(label string, enabled any, onClick func()) {
	a.button(label, nil, buttonText, enabled, onClick)
}

func (a *App) dangerTextButton(label string, onClick func()) {
	p := a.pal
	b := ui.ButtonBase().Style(
		style.Height(a.metrics.controlXs), style.Padding(0, space4), style.Radius(radiusControl),
		style.Cursor(style.CursorPointer), style.Gap(space4),
		style.Hover(style.Background(p.dangerSoft)),
	)
	b.Label(label)
	b.Children(func() {
		ui.Icon(iconTrash).Style(style.Width(12), style.Height(12), style.TextColor(p.danger))
		ui.Text(label).Style(
			style.FontSize(a.metrics.fontSmall),
			style.FontWeight(style.Weight(weightSemibold)),
			style.TextColor(p.danger),
		)
	})
	if onClick != nil {
		b.OnClick(onClick)
	}
}

func (a *App) quietButton(label string, icon *ui.SVG, enabled any, onClick func()) {
	p := a.pal
	on := boolReader(enabled)
	b := ui.ButtonBase().Style(
		style.Height(a.metrics.controlSm), style.Padding(0, space8), style.Radius(radiusControl),
		style.Gap(space6), style.Cursor(style.CursorPointer),
		style.Hover(style.Background(p.surface3)),
	)
	b.Label(label)
	b.Disabled(func() bool { return !on() })
	b.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(style.Width(13), style.Height(13), style.TextColor(p.text3))
		}
		ui.Text(label).Style(style.FontSize(a.metrics.fontSmall), style.TextColor(p.text2))
	})
	if onClick != nil {
		b.OnClick(func() {
			if on() {
				onClick()
			}
		})
	}
}

func (a *App) chip(text string, fg, bg style.Color) ui.Element {
	return ui.Row().Style(
		style.Padding(1.5, space4), style.Radius(radiusPill), style.Background(bg),
		style.Align(style.Center),
	).Children(func() {
		ui.Text(text).Style(
			style.FontSize(a.metrics.fontCaption),
			style.FontWeight(style.Weight(weightSemibold)),
			style.TextColor(fg),
			style.SingleLine(true),
		)
	})
}

func (a *App) sectionLabel(text string) {
	ui.Text(text).Style(
		style.FontSize(a.metrics.fontCaption),
		style.FontWeight(style.Weight(weightSemibold)),
		style.LetterSpacing(0.6),
		style.TextColor(a.pal.text3),
		style.Padding(0, space8),
	)
}

func (a *App) scopePill(scope Scope) {
	fg, bg := a.pal.accent, a.pal.accentSoft
	if scope == ScopeSystem {
		fg, bg = a.pal.warn, a.pal.warnSoft
	}
	icon := iconUser
	if scope == ScopeSystem {
		icon = iconShield
	}
	ui.Row().Style(
		style.Background(bg), style.Radius(radiusPill), style.Padding(space2, space6),
		style.Gap(space4), style.Align(style.Center),
	).Children(func() {
		ui.Icon(icon).Style(style.Width(10), style.Height(10), style.TextColor(fg))
		ui.Text(scope.String()).Style(
			style.FontSize(a.metrics.fontCaption),
			style.FontWeight(style.Weight(weightSemibold)),
			style.TextColor(fg),
		)
	})
}

// spansForText returns spans that highlight %VAR% references and the search
// query. base is the ordinary text color. Keep backgrounds square: MyGo
// expands rounded span backgrounds outside their text bounds.
func (a *App) spansForText(text, query string, base style.Color, withRefs bool) []ui.Span {
	p := a.pal
	refColor := p.accent
	refBg := p.accentSoft
	q := strings.ToLower(strings.TrimSpace(query))
	var spans []ui.Span

	addRun := func(s string, color style.Color, bg style.Color) {
		if s == "" {
			return
		}
		if q == "" {
			spans = append(spans, ui.Span{Text: s, Style: style.Of(style.TextColor(color), style.Background(bg))})
			return
		}
		lower := strings.ToLower(s)
		pos := 0
		for {
			i := strings.Index(lower[pos:], q)
			if i < 0 {
				break
			}
			i += pos
			if i > pos {
				spans = append(spans, ui.Span{Text: s[pos:i], Style: style.Of(style.TextColor(color), style.Background(bg))})
			}
			spans = append(spans, ui.Span{Text: s[i : i+len(q)], Style: style.Of(style.TextColor(color), style.Background(p.hit))})
			pos = i + len(q)
		}
		if pos < len(s) {
			spans = append(spans, ui.Span{Text: s[pos:], Style: style.Of(style.TextColor(color), style.Background(bg))})
		}
	}

	if !withRefs {
		addRun(text, base, style.Transparent)
		return spans
	}

	pos := 0
	for pos < len(text) {
		start := strings.IndexByte(text[pos:], '%')
		if start < 0 {
			addRun(text[pos:], base, style.Transparent)
			break
		}
		start += pos
		end := strings.IndexByte(text[start+1:], '%')
		if end < 0 {
			addRun(text[pos:], base, style.Transparent)
			break
		}
		end += start + 1
		if start > pos {
			addRun(text[pos:start], base, style.Transparent)
		}
		ref := text[start : end+1]
		// A reference gets its accent background; query matching inside it
		// still wins for the matched runes.
		if q == "" || !strings.Contains(strings.ToLower(ref), q) {
			spans = append(spans, ui.Span{Text: ref, Style: style.Of(style.TextColor(refColor), style.Background(refBg))})
		} else {
			addRun(ref, refColor, refBg)
		}
		pos = end + 1
	}
	return spans
}

func (a *App) richValue(value string, size float32, color style.Color, lines int) ui.Element {
	return a.richValueWithRefs(value, size, color, lines, true)
}

// richValueWithRefs is richValue with the %VAR% accent highlighting optional.
// Missing paths take one color for the whole value.
func (a *App) richValueWithRefs(value string, size float32, color style.Color, lines int, withRefs bool) ui.Element {
	attrs := style.Of(style.Font(monoFont), style.FontSize(size), style.TextColor(color))
	if lines == 1 {
		attrs = style.Of(attrs, style.SingleLine(true))
	} else if lines > 1 {
		attrs = style.Of(attrs, style.MaxLines(lines))
	}
	return ui.Spans(func() []ui.Span {
		return a.spansForText(value, a.query.Get(), color, withRefs)
	}).Style(attrs)
}

// richEntries renders semicolon-separated value entries, painting the entries
// missing reports as gone in the danger color. Remaining entries keep the
// query and %VAR% highlighting.
func (a *App) richEntries(entries []string, missing func(string) bool, size float32, color style.Color, lines int) ui.Element {
	attrs := style.Of(style.Font(monoFont), style.FontSize(size), style.TextColor(color))
	if lines == 1 {
		attrs = style.Of(attrs, style.SingleLine(true))
	} else if lines > 1 {
		attrs = style.Of(attrs, style.MaxLines(lines))
	}
	return ui.Spans(func() []ui.Span {
		query := a.query.Get()
		var spans []ui.Span
		for i, entry := range entries {
			if i > 0 {
				spans = append(spans, ui.Span{Text: ";", Style: style.TextColor(color)})
			}
			if missing(entry) {
				spans = append(spans, a.spansForText(entry, query, a.pal.danger, false)...)
				continue
			}
			spans = append(spans, a.spansForText(entry, query, color, true)...)
		}
		return spans
	}).Style(attrs)
}

func (a *App) richName(name string) ui.Element {
	return ui.Spans(func() []ui.Span {
		return a.spansForText(name, a.query.Get(), a.pal.text, false)
	}).Style(
		style.Font(monoFont),
		style.FontSize(a.metrics.fontBody),
		style.FontWeight(style.Weight(weightSemibold)),
		style.TextColor(a.pal.text),
		style.SingleLine(true),
	)
}

func (a *App) divider(horizontal bool, color style.Color) ui.Element {
	if horizontal {
		return ui.Box().Style(style.Height(1), style.Width(style.Fill), style.Background(color))
	}
	return ui.Box().Style(style.Width(1), style.Height(style.Fill), style.Background(color))
}

func runtimeGOOS() string { return runtime.GOOS }

func cmdKeyLabel() string {
	if runtimeGOOS() == "darwin" {
		return "⌘K"
	}
	return "Ctrl K"
}

// checkBox makes a check box following checked and mixed bindings.
func (a *App) checkBox(checked func() bool, mixed func() bool, label string, onToggle func()) {
	p := a.pal
	mixedOn := func() bool {
		if mixed == nil {
			return false
		}
		return mixed()
	}
	hovered := ui.NewSignal(false)
	filled := func() bool { return checked() || mixedOn() }
	box := ui.ButtonBase().Style(
		style.Width(15), style.Height(15), style.Radius(radiusControl),
		style.Cursor(style.CursorPointer), style.BorderWidth(1.4),
		style.BorderColor(func() style.Color {
			if filled() {
				return p.accent
			}
			if hovered.Get() {
				return p.text3
			}
			return p.line
		}),
		style.Background(func() style.Color {
			if filled() {
				return p.accent
			}
			return p.surface
		}),
	).Role(ui.RoleCheckBox).Label(label).OnHover(func(in bool) { hovered.Set(in) })
	box.Checked(checked)
	box.AccessMixed(mixedOn)
	box.Children(func() {
		ui.Show(func() bool { return mixedOn() && !checked() }, func() {
			ui.Icon(iconMinus).Style(style.Width(9), style.Height(9), style.TextColor(p.accentText))
		})
		ui.Show(checked, func() {
			ui.Icon(iconCheck).Style(style.Width(10), style.Height(10), style.TextColor(p.accentText))
		})
	})
	if onToggle != nil {
		box.OnClick(onToggle)
	}
}

// numberColumnWidth keeps a whole list aligned, including three-digit indices
// and enlarged system text. Measure with the same font used by the numbers.
func numberColumnWidth(count int, size float32) float32 {
	digits := max(3, len(fmt.Sprint(count)))
	layout := ui.ShapeText(
		strings.Repeat("0", digits),
		style.Of(style.Font(monoFont), style.FontSize(size)),
		1e6,
	)
	return max(space24, layout.Width)
}

func (a *App) listNumber(index, count int) {
	ui.Textf("%02d", index).Style(
		style.Font(monoFont),
		style.FontSize(a.metrics.fontCaption),
		style.TextColor(a.pal.text3),
		style.Width(numberColumnWidth(count, a.metrics.fontCaption)),
		style.TextAlign(style.End),
		style.SingleLine(true),
	)
}
