package views

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/sthbryan/ftm/internal/ui/tui/ui"
)

// page is the frame being drawn: rows are put on it at a place, and the ones
// that answer to the mouse are remembered.
type page struct {
	w, h   int
	theme  ui.Theme
	layers []*lipgloss.Layer
	hits   []Hit
	mx, my int

	cursor bool
	cx, cy int
	frame  int

	// floor is the first row content may not use: the footer's.
	floor int
}

func newPage(w, h, mx, my, frame int) *page {
	return &page{w: w, h: h, mx: mx, my: my, frame: frame, floor: h, theme: ui.Current}
}

func (p *page) ink(c color.Color) lipgloss.Style { return lipgloss.NewStyle().Foreground(c) }
func (p *page) text() lipgloss.Style             { return p.ink(p.theme.Text) }
func (p *page) bold() lipgloss.Style             { return p.text().Bold(true) }
func (p *page) dim() lipgloss.Style              { return p.ink(p.theme.Dim) }
func (p *page) danger() lipgloss.Style           { return p.ink(p.theme.Danger).Bold(true) }

// put draws s at x, y, cut at the right edge.
func (p *page) put(x, y int, s string) {
	if y < 0 || y >= p.floor || x < 0 || x >= p.w || s == "" {
		return
	}
	p.layers = append(p.layers, lipgloss.NewLayer(ansi.Truncate(s, p.w-x, "…")).X(x).Y(y))
}

// rows puts one row under the other and returns the row after them.
func (p *page) rows(x, y int, rows []string) int {
	for i, r := range rows {
		p.put(x, y+i, r)
	}
	return y + len(rows)
}

func (p *page) hit(h Hit) {
	if h.H == 0 {
		h.H = 1
	}
	if h.Y < p.floor && h.X < p.w {
		p.hits = append(p.hits, h)
	}
}

// under says whether the mouse is over the cells.
func (p *page) under(x, y, w int) bool {
	return p.my == y && p.mx >= x && p.mx < x+w
}

func (p *page) screen() Screen {
	out := ""
	if p.w > 0 && p.h > 0 {
		out = lipgloss.NewCanvas(p.w, p.h).Compose(lipgloss.NewCompositor(p.layers...)).Render()
	}
	return Screen{Text: ui.Fill(out, p.w, p.h), Hits: p.hits, HasCursor: p.cursor, CursorX: p.cx, CursorY: p.cy}
}

func wrap(style lipgloss.Style, s string, width int) []string {
	if s == "" {
		return nil
	}
	var rows []string
	for _, l := range strings.Split(ansi.Wrap(s, max(width, 1), ""), "\n") {
		rows = append(rows, style.Render(strings.TrimSpace(l)))
	}
	return rows
}

func widest(labels ...string) int {
	w := 0
	for _, l := range labels {
		w = max(w, lipgloss.Width(l))
	}
	return w
}

// row draws a full-width line of a list: a fill for the chosen one and a
// lighter one under the mouse. left and right are drawn with the row's fill.
func (p *page) row(x, y, w int, chosen, hot bool, left func(lipgloss.Style) string, right func(lipgloss.Style) string) {
	base := lipgloss.NewStyle()
	switch {
	case p.theme.Plain && chosen:
		base = base.Reverse(true)
	case p.theme.Plain && hot:
		base = base.Underline(true)
	case chosen:
		base = base.Background(p.theme.Select)
	case hot:
		base = base.Background(p.theme.Hover)
	}
	bar := base.Render(" ")
	if chosen && !p.theme.Plain {
		bar = base.Foreground(p.theme.Text).Render("▌")
	}
	r := right(base)
	l := ansi.Truncate(left(base), max(w-3-lipgloss.Width(r)-1, 0), "…")
	gap := max(w-2-lipgloss.Width(l)-lipgloss.Width(r)-1, 0)
	p.put(x, y, bar+base.Render(" ")+l+base.Render(strings.Repeat(" ", gap))+r+base.Render(" "))
}

// cap draws a key the way it looks on a keyboard: a raised block, or brackets
// where there are no fills.
func (p *page) cap(key string) string {
	if p.theme.Plain {
		return lipgloss.NewStyle().Bold(true).Render("[" + key + "]")
	}
	return p.bold().Background(p.theme.Key).Render(" " + key + " ")
}

func shortcutWidth(k Shortcut) int { return lipgloss.Width(k.Key) + 3 + lipgloss.Width(k.Label) }

// shortcut draws a key and what it does, and lets the mouse press it.
func (p *page) shortcut(x, y int, k Shortcut, danger bool) int {
	w := shortcutWidth(k)
	label := p.text()
	if danger {
		label = p.ink(p.theme.Danger)
	}
	if p.under(x, y, w) {
		label = label.Underline(true)
	}
	p.put(x, y, p.cap(k.Key)+" "+label.Render(k.Label))
	p.hit(Hit{X: x, Y: y, W: w, Kind: HitKey, Key: k.Key})
	return w
}

// solid is the one thing to do on a page: a block of ink with its key inside.
func (p *page) solid(x, y int, k Shortcut) int {
	s := p.solidText(k, p.theme.Text, p.under(x, y, lipgloss.Width(k.Key)+lipgloss.Width(k.Label)+4))
	p.put(x, y, s)
	w := lipgloss.Width(s)
	p.hit(Hit{X: x, Y: y, W: w, Kind: HitKey, Key: k.Key})
	return w
}

func (p *page) solidText(k Shortcut, c color.Color, hot bool) string {
	style := p.ink(c).Bold(true).Reverse(true)
	label := style
	if hot {
		label = label.Underline(true)
	}
	return style.Render(" "+k.Key+"  ") + label.Render(k.Label) + style.Render(" ")
}

const keyGap = 3

// flow puts shortcuts one after the other from x and goes down a row when
// they run out of width. The first one is the main one when solid is true.
func (p *page) flow(x, y, width int, keys []action) int {
	cx, gap := x, keyGap
	if rowWidth(keys, gap) > width && rowWidth(keys, gap-1) <= width {
		gap--
	}
	for _, k := range keys {
		w := shortcutWidth(k.Shortcut)
		if k.main {
			w++
		}
		if cx > x && cx+w > x+width {
			cx, y = x, y+1
		}
		if k.main {
			p.solid(cx, y, k.Shortcut)
		} else {
			p.shortcut(cx, y, k.Shortcut, k.danger)
		}
		cx += w + gap
	}
	return y + 1
}

func rowWidth(keys []action, gap int) int {
	w := -gap
	for _, k := range keys {
		w += shortcutWidth(k.Shortcut) + gap
		if k.main {
			w++
		}
	}
	return w
}

type action struct {
	Shortcut
	main, danger bool
}

var spinner = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// spin is the sign of something in progress. It stands still where nothing
// should move.
func (p *page) spin() string {
	if p.theme.Plain {
		return "…"
	}
	return spinner[p.frame%len(spinner)]
}

// hline and vline divide the parts of the screen.
func (p *page) hline(x, y, w int, start string) {
	if w > 0 {
		p.put(x, y, p.ink(p.theme.Line).Render(start+strings.Repeat("─", max(w-lipgloss.Width(start), 0))))
	}
}

func (p *page) vline(x, y, h int) {
	for i := range h {
		p.put(x, y+i, p.ink(p.theme.Line).Render("│"))
	}
}
