package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// OverlayOrigin is where Overlay puts foreground.
func OverlayOrigin(foreground string, width, height int) (x, y int) {
	return max((width-lipgloss.Width(foreground))/2, 0),
		max((height-lipgloss.Height(foreground))/2, 0)
}

// Overlay centres foreground over a dimmed background.
func Overlay(background, foreground string, width, height int) string {
	if width <= 0 || height <= 0 {
		return foreground
	}

	x, y := OverlayOrigin(foreground, width, height)

	canvas := lipgloss.NewCanvas(width, height).
		Compose(lipgloss.NewCompositor(
			lipgloss.NewLayer(Dim(background)),
			lipgloss.NewLayer(foreground).X(x).Y(y).Z(1),
		)).
		Render()

	return Fill(canvas, width, height)
}

// Dim takes the colour out of what a modal covers.
func Dim(content string) string {
	if content == "" {
		return content
	}

	style := lipgloss.NewStyle().Foreground(Current.Line)
	if Current.Plain {
		style = lipgloss.NewStyle().Faint(true)
	}
	return style.Render(ansi.Strip(content))
}

// Fill pads content to width by height, so it covers the whole terminal.
func Fill(content string, width, height int) string {
	lines := strings.Split(content, "\n")
	for len(lines) < height {
		lines = append(lines, "")
	}

	for i, line := range lines[:height] {
		lines[i] = line + strings.Repeat(" ", max(width-lipgloss.Width(line), 0))
	}

	return strings.Join(lines[:height], "\n")
}
