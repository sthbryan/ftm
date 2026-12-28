package views

import (
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/sthbryan/ftm/internal/ui/tui/ui"
)

const modalWidth = 56

// drawModal puts the modal over the dimmed page.
func drawModal(behind string, s State) Screen {
	m := *s.Modal
	outer := min(modalWidth, s.Width)
	if len(m.Groups) > 0 {
		outer = min(76, s.Width)
	}
	// Two cells of border and two of margin at each side.
	inner := max(outer-6, 1)

	tight := false
	draw := func(h, mx, my int) (*page, int) {
		p := newPage(inner, h, mx, my, s.Frame)
		p.floor = h
		return p, p.modal(m, tight)
	}
	most := max(s.Height-2, 1)
	_, rows := draw(1<<10, -1, -1)
	if rows > most {
		tight = true
		_, rows = draw(1<<10, -1, -1)
	}
	h, pad := min(rows, most), 0
	if rows+2 <= most {
		pad = 1
	}

	x, y := (s.Width-outer)/2, max((s.Height-h-2*pad-2)/2, 0)
	p, _ := draw(h, s.MouseX-x-3, s.MouseY-y-1-pad)
	content := p.screen()

	body := strings.Repeat("\n", pad) + content.Text + strings.Repeat("\n", pad)
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(p.theme.Dim).
		Padding(0, 2).
		Render(body)

	out := Screen{Text: ui.Overlay(behind, box, s.Width, s.Height)}
	for _, hit := range content.Hits {
		hit.X += x + 3
		hit.Y += y + 1 + pad
		out.Hits = append(out.Hits, hit)
	}
	return out
}

// modal draws the inside of m and returns how many rows it takes. The buttons
// always show: with no room for everything, the text gives way.
func (p *page) modal(m Modal, tight bool) int {
	buttons := p.buttonRows(m.Buttons)
	floor := p.floor
	p.floor = max(floor-buttons, 0)

	p.put(0, 0, p.bold().Render(m.Title))
	y := 2
	if tight {
		y = 1
		m.Foot = nil
	}
	for i, text := range m.Body {
		style := p.text()
		if i > 0 {
			style = p.dim()
		}
		y = p.rows(0, y, wrap(style, text, p.w))
	}
	if len(m.Groups) > 0 {
		y = p.groups(m.Groups, y)
	}
	if len(m.Foot) > 0 {
		y++
		for _, text := range m.Foot {
			y = p.rows(0, y, wrap(p.dim(), text, p.w))
		}
	}

	p.floor = floor
	y = min(y+1, max(floor-buttons, 0))
	x := 0
	for i, b := range m.Buttons {
		w := buttonWidth(b)
		if x > 0 && x+w > p.w {
			x, y = 0, y+1
		}
		p.button(x, y, b, i == m.Focus, Hit{Kind: HitButton, Index: i})
		x += w + 2
	}
	return y + 1
}

func buttonWidth(b Button) int { return lipgloss.Width(b.Key) + lipgloss.Width(b.Label) + 4 }

func (p *page) buttonRows(buttons []Button) int {
	rows, x := 1, 0
	for _, b := range buttons {
		w := buttonWidth(b)
		if x > 0 && x+w > p.w {
			rows, x = rows+1, 0
		}
		x += w + 2
	}
	return rows
}

// button is an answer: solid ink when enter would press it, a quiet block
// when not.
func (p *page) button(x, y int, b Button, focused bool, h Hit) {
	w := buttonWidth(b)
	hot := p.under(x, y, w)
	c := p.theme.Text
	if b.Danger {
		c = p.theme.Danger
	}
	h.X, h.Y, h.W = x, y, w
	p.hit(h)
	if focused {
		p.put(x, y, p.solidText(b.Shortcut, c, hot))
		return
	}
	// Red reads better on the lighter fill.
	fill := p.theme.Key
	if b.Danger {
		fill = p.theme.Select
	}
	style := p.ink(c).Background(fill)
	open, end := " ", " "
	if p.theme.Plain {
		style, open, end = p.ink(c), "[", "]"
	}
	label := style
	if hot {
		label = label.Underline(true)
	}
	p.put(x, y, style.Bold(true).Render(open+b.Key+"  ")+label.Render(b.Label)+style.Render(end))
}

// groups draws lists of keys side by side, or one under the other when they
// do not fit.
func (p *page) groups(groups []Group, y int) int {
	keys, labels := 0, 0
	for _, g := range groups {
		for _, k := range g.Keys {
			keys = max(keys, lipgloss.Width(k.Key)+2)
			labels = max(labels, lipgloss.Width(k.Label))
		}
	}
	col := keys + 1 + labels
	beside := len(groups)*col+(len(groups)-1)*keyGap <= p.w

	x, next, bottom := 0, y, y
	for _, g := range groups {
		row := next
		if row+1 < p.floor { // a title needs a key under it
			p.put(x, row, p.dim().Render(g.Title))
		}
		row++
		for _, k := range g.Keys {
			p.put(x, row, p.cap(k.Key))
			p.put(x+keys+1, row, p.text().Render(k.Label))
			row++
		}
		bottom = max(bottom, row)
		if beside {
			x += col + max(keyGap, (p.w-len(groups)*col)/len(groups))
		} else {
			next = row
		}
	}
	return bottom
}
