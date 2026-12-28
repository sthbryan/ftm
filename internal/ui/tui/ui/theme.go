package ui

import (
	"image/color"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
)

// Theme is the neutral ink of the web view and the desktop app: one ink, and
// a red for what went wrong. Everything else is that ink mixed into the
// terminal's own background, so it sits right in any colour scheme.
type Theme struct {
	Text   color.Color
	Dim    color.Color
	Line   color.Color
	Danger color.Color

	// Select, Hover and Key are fills: the chosen row, the one under the
	// mouse, and the cap a key is drawn on.
	Select color.Color
	Hover  color.Color
	Key    color.Color

	// Plain is a terminal without fills to rely on: NO_COLOR, a dumb terminal
	// or 16 colours. Keys get brackets, the chosen row is reversed and nothing
	// is animated.
	Plain bool
}

var (
	termBackground color.Color = lipgloss.Color("#100f0f")
	isDark                     = true
	profile                    = colorprofile.TrueColor

	// Current is the theme everything is drawn with.
	Current = build()
)

// SetBackground adapts the theme to the background the terminal reports.
func SetBackground(c color.Color, dark bool) {
	termBackground, isDark = c, dark
	Current = build()
}

// SetProfile adapts the theme to the colours the terminal can show.
func SetProfile(p colorprofile.Profile) {
	profile = p
	Current = build()
}

func build() Theme {
	pick := lipgloss.LightDark(isDark)
	if profile < colorprofile.ANSI256 {
		return Theme{
			Text:   lipgloss.NoColor{},
			Dim:    lipgloss.NoColor{},
			Line:   lipgloss.BrightBlack,
			Danger: pick(lipgloss.Red, lipgloss.BrightRed),
			Select: lipgloss.NoColor{},
			Hover:  lipgloss.NoColor{},
			Key:    lipgloss.NoColor{},
			Plain:  true,
		}
	}
	text := pick(lipgloss.Color("#100f0f"), lipgloss.Color("#cecdc3"))
	danger := pick(lipgloss.Color("#af3029"), lipgloss.Color("#e8705f"))
	if profile == colorprofile.ANSI256 {
		// The nearest of the 256 to these two reds is an orange.
		danger = pick(lipgloss.ANSIColor(124), lipgloss.ANSIColor(203))
	}
	return Theme{
		Text:   text,
		Dim:    mix(termBackground, text, 0.65),
		Line:   mix(termBackground, text, 0.26),
		Danger: danger,
		Select: mix(termBackground, text, 0.15),
		Hover:  mix(termBackground, text, 0.08),
		Key:    mix(termBackground, text, 0.22),
	}
}

// mix is a with amount of b in it, from 0 to 1.
func mix(a, b color.Color, amount float64) color.Color {
	ar, ag, ab, _ := a.RGBA()
	br, bg, bb, _ := b.RGBA()
	at := func(x, y uint32) uint8 {
		return uint8((float64(x)*(1-amount) + float64(y)*amount) / 257)
	}
	c := color.RGBA{R: at(ar, br), G: at(ag, bg), B: at(ab, bb), A: 255}
	if profile == colorprofile.ANSI256 {
		return grey(c)
	}
	return c
}

// grey is c on the grey ramp of the 256 colours. The nearest of all 256 can
// be a yellow or a green, which these soft fills must not turn into.
func grey(c color.RGBA) color.Color {
	level := (299*int(c.R) + 587*int(c.G) + 114*int(c.B)) / 1000
	return lipgloss.ANSIColor(232 + min(max((level-8+5)/10, 0), 23))
}
