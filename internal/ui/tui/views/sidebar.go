package views

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/sthbryan/ftm/internal/i18n"
)

// sidebar is the list of connections, divided from the pane by a line.
func (p *page) sidebar(s State, f frame) {
	p.vline(f.lineX, 0, f.floor)
	y := f.top
	if f.top > 0 {
		p.put(2, y, p.dim().Render(i18n.T("connections")))
		y += 2
	}
	bottom := f.floor
	if s.Update != "" && f.floor-y > 6 {
		bottom -= 3
		p.shortcut(2, f.floor-2, Shortcut{"u", i18n.TF("update_short", s.Update)}, false)
	}
	if len(s.Tables) == 0 {
		p.rows(2, y, wrap(p.dim(), i18n.T("no_tunnels"), f.side-3))
		return
	}
	p.list(s, 0, y, f.side, bottom-y)
}

// listOnTop is the sidebar as a short list above the pane, for a terminal
// with no room beside it. It returns the first row of the pane.
func (p *page) listOnTop(s State, f frame) int {
	if len(s.Tables) == 1 {
		return f.top
	}
	rows := min(len(s.Tables), max((f.floor-11)/2, 1), 6)
	if f.floor < 8 {
		return f.top
	}
	p.list(s, 0, 0, p.w, rows)
	p.hline(0, rows, p.w, "")
	if hidden := len(s.Tables) - rows; hidden > 0 && rows < 5 {
		first, _ := window(len(s.Tables), s.Cursor, rows)
		var more []string
		if first > 0 {
			more = append(more, i18n.TF("more_above", first))
		}
		if below := hidden - first; below > 0 {
			more = append(more, i18n.TF("more_below", below))
		}
		p.put(1, rows, p.dim().Render(" "+strings.Join(more, "  ")+" "))
	}
	return rows + 1
}

// window is the part of the list that fits in rows and holds the cursor.
func window(total, cursor, rows int) (first, count int) {
	if rows <= 0 {
		return 0, 0
	}
	if total <= rows {
		return 0, total
	}
	return min(max(cursor-rows/2, 0), total-rows), rows
}

// hintedWindow is window with a row less at each end that hides something, to
// say so there.
func hintedWindow(total, cursor, rows int) (first, count int) {
	inner := rows - 2
	first = cursor - inner/2
	switch {
	case first <= 1:
		return 0, rows - 1
	case first+inner >= total-1:
		return total - (rows - 1), rows - 1
	}
	return first, inner
}

func (p *page) list(s State, x, y, w, rows int) {
	first, count := window(len(s.Tables), s.Cursor, rows)
	hints := count < len(s.Tables) && rows >= 5
	if hints {
		first, count = hintedWindow(len(s.Tables), s.Cursor, rows)
	}
	if hints && first > 0 {
		p.put(x+2, y, p.dim().Render(i18n.TF("more_above", first)))
		y++
	}
	for i := first; i < first+count; i++ {
		t, row := s.Tables[i], y+i-first
		if row >= p.floor {
			return
		}
		chosen := i == s.Cursor && s.Page == HomePage
		p.row(x, row, w, chosen, p.under(x, row, w), func(base lipgloss.Style) string {
			style := base.Foreground(p.theme.Text)
			if chosen {
				style = style.Bold(true)
			}
			return style.Render(t.Name)
		}, func(base lipgloss.Style) string { return p.sign(t, base) })
		p.hit(Hit{X: x, Y: row, W: w, Kind: HitTable, Index: i})
	}
	if rest := len(s.Tables) - first - count; hints && rest > 0 {
		p.put(x+2, y+count, p.dim().Render(i18n.TF("more_below", rest)))
	}
}

// sign is what a connection shows in the list: who is in, how far its
// download is, that it is on its way, or that it failed.
func (p *page) sign(t Table, base lipgloss.Style) string {
	style := base.Foreground(p.theme.Text)
	switch t.Phase {
	case Open:
		return style.Render("● " + strconv.Itoa(t.Players))
	case Installing:
		if percent, ok := t.percent(); ok {
			return style.Render(fmt.Sprintf("%d%%", percent))
		}
		return style.Render(p.spin())
	case Opening, Closing:
		return style.Render(p.spin())
	case Failed:
		return base.Foreground(p.theme.Danger).Bold(true).Render("!")
	}
	return ""
}

// percent is how much of the provider is here, once the size is known and
// until all of it is.
func (t Table) percent() (int, bool) {
	if t.Total <= 0 || t.Done <= 0 || t.Done >= t.Total {
		return 0, false
	}
	return int(t.Done * 100 / t.Total), true
}
