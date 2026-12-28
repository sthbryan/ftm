package ui

import (
	"image/color"
	"math"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
)

func luminance(c color.Color) float64 {
	r, g, b, _ := c.RGBA()
	linear := func(v uint32) float64 {
		s := float64(v) / 65535
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
}

func contrast(a, b color.Color) float64 {
	x, y := luminance(a), luminance(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

func restoreTheme(t *testing.T) {
	t.Helper()
	bg, dark, p := termBackground, isDark, profile
	t.Cleanup(func() {
		termBackground, isDark, profile = bg, dark, p
		Current = build()
	})
}

func TestTextIsReadableOnCommonBackgrounds(t *testing.T) {
	restoreTheme(t)
	for _, tc := range []struct {
		name, background string
		dark             bool
	}{
		{"flexoki dark", "#100f0f", true},
		{"black", "#000000", true},
		{"catppuccin", "#1e1e2e", true},
		{"one dark", "#282c34", true},
		{"solarized dark", "#002b36", true},
		{"flexoki light", "#fffcf0", false},
		{"white", "#ffffff", false},
		{"solarized light", "#fdf6e3", false},
	} {
		bg := lipgloss.Color(tc.background)
		SetBackground(bg, tc.dark)
		for _, pair := range []struct {
			what    string
			fg, on  color.Color
			atLeast float64
		}{
			{"text", Current.Text, bg, 7},
			{"dim text", Current.Dim, bg, 4},
			{"danger", Current.Danger, bg, 4},
			{"text on the chosen row", Current.Text, Current.Select, 5},
			{"text on a key", Current.Text, Current.Key, 4.5},
			{"danger on a button", Current.Danger, Current.Select, 3},
		} {
			if got := contrast(pair.fg, pair.on); got < pair.atLeast {
				t.Errorf("%s: %s has contrast %.1f, want %.1f", tc.name, pair.what, got, pair.atLeast)
			}
		}
	}
}

func TestPlainThemeUsesNoFills(t *testing.T) {
	restoreTheme(t)
	SetProfile(colorprofile.ASCII)
	for name, c := range map[string]color.Color{"select": Current.Select, "hover": Current.Hover, "key": Current.Key} {
		if _, none := c.(lipgloss.NoColor); !none {
			t.Errorf("the %s fill is %v in a terminal without colour", name, c)
		}
	}
}

func TestFillsAreGreyIn256Colours(t *testing.T) {
	restoreTheme(t)
	SetProfile(colorprofile.ANSI256)
	for _, tc := range []struct {
		background string
		dark       bool
	}{{"#100f0f", true}, {"#fffcf0", false}} {
		SetBackground(lipgloss.Color(tc.background), tc.dark)
		for name, c := range map[string]color.Color{"select": Current.Select, "hover": Current.Hover, "key": Current.Key, "line": Current.Line} {
			index, ok := c.(lipgloss.ANSIColor)
			if !ok || index < 232 {
				t.Errorf("on %s the %s colour is %v, want one of the greys", tc.background, name, c)
			}
		}
		if contrast(Current.Text, Current.Key) < 4.5 {
			t.Errorf("on %s the text on a key is hard to read", tc.background)
		}
		if r, g, b, _ := Current.Danger.RGBA(); r < 2*g || r < 2*b {
			t.Errorf("on %s danger is %v, not a red", tc.background, Current.Danger)
		}
	}
}
