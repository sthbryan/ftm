package views

import (
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/sthbryan/ftm/internal/i18n"
	"github.com/sthbryan/ftm/internal/ui/tui/ui"
)

const (
	// minPane is the narrowest pane that shows a usual link in one row.
	minPane = 46
	minSide = 24
	maxSide = 40
	panePad = 2
)

// frame is where the parts of the screen go: the list of connections at the
// left (or on top, in a narrow terminal), the pane, and the keys below.
type frame struct {
	top    int
	side   int
	paneX  int
	paneW  int
	lineX  int
	floor  int
	narrow bool
}

// Draw renders s.
func Draw(s State) Screen {
	if s.Width <= 0 || s.Height <= 0 {
		return Screen{}
	}
	mx, my := s.MouseX, s.MouseY
	if s.Modal != nil {
		mx, my = -1, -1
	}
	p := newPage(s.Width, s.Height, mx, my, s.Frame)
	drawPage(p, s)
	out := p.screen()
	if s.Modal == nil {
		return out
	}
	return drawModal(out.Text, s)
}

func layout(s State) frame {
	f := frame{floor: s.Height - 2}
	if s.Height >= 16 {
		f.top = 1
	}
	if s.Height < 5 {
		f.floor = s.Height
	}

	side := minSide
	for _, t := range s.Tables {
		side = max(side, lipgloss.Width(t.Name)+10)
	}
	side = min(side, maxSide, s.Width-1-2*panePad-minPane)
	if side < minSide {
		f.narrow = true
		f.lineX = -1
		f.paneX, f.paneW = panePad, max(s.Width-2*panePad, 1)
		return f
	}
	f.side, f.lineX = side, side
	f.paneX = side + 1 + panePad
	f.paneW = s.Width - f.paneX - panePad
	return f
}

func drawPage(p *page, s State) {
	f := layout(s)
	if s.Page == LogsPage {
		f.lineX, f.side = -1, 0
		f.paneX, f.paneW = panePad, max(s.Width-2*panePad, 1)
	}
	p.footer(s, f)

	if s.Page == LogsPage {
		p.logs(s, f)
		return
	}

	top := f.top
	if !f.narrow {
		p.sidebar(s, f)
	} else if s.Page == HomePage && len(s.Tables) > 0 {
		top = p.listOnTop(s, f)
	}

	switch s.Page {
	case FormPage:
		p.form(s.Form, f.paneX, top, f.paneW)
	case SettingsPage:
		p.settings(s.Settings, f.paneX, top, f.paneW)
	default:
		if t, ok := s.table(); ok {
			p.table(t, s, f, top)
		} else {
			p.welcome(s, f, top)
		}
	}
}

// footer draws the line above the keys, the last message on it, and the keys
// that work everywhere on this page.
func (p *page) footer(s State, f frame) {
	if f.floor >= s.Height {
		return
	}
	p.hline(0, f.floor, p.w, "")
	if f.lineX >= 0 {
		p.put(f.lineX, f.floor, p.ink(p.theme.Line).Render("┴"))
	}
	if s.Message != "" {
		sign, style := "✓", p.bold()
		switch {
		case s.Problem:
			sign, style = "!", p.danger()
		case s.Working:
			sign = p.spin()
		}
		x := f.paneX - 1
		text := ui.Truncate(" "+sign+" "+strings.Join(strings.Fields(s.Message), " ")+" ", max(p.w-x-1, 0))
		p.put(x, f.floor, style.Render(text))
	}

	left, right := pageKeys(s)
	p.bar(f.floor+1, left, right)
	p.floor = f.floor
}

// bar draws keys at both ends of a row. When they do not fit, the ones named
// first in left go last: right is kept whole for as long as possible.
func (p *page) bar(y int, left, right []Shortcut) {
	width := func(keys []Shortcut) int {
		w := 0
		for _, k := range keys {
			w += shortcutWidth(k) + keyGap
		}
		return max(w-keyGap, 0)
	}
	room := p.w - 2
	for len(right) > 1 && width(right) > room {
		right = right[1:]
	}
	for len(left) > 0 && width(left)+keyGap+width(right) > room {
		left = left[:len(left)-1]
	}
	x := 1
	for _, k := range left {
		x += p.shortcut(x, y, k, false) + keyGap
	}
	x = max(p.w-1-width(right), 1)
	for _, k := range right {
		x += p.shortcut(x, y, k, false) + keyGap
	}
}

func pageKeys(s State) (left, right []Shortcut) {
	move := Shortcut{"↑↓", i18n.T("navigate")}
	switch s.Page {
	case FormPage:
		left = []Shortcut{move}
		if s.Form.Focus == FormProvider {
			left = append(left, Shortcut{"←→", i18n.T("keys_change")})
		}
		return left, []Shortcut{{"esc", i18n.T("cancel")}}
	case SettingsPage:
		return []Shortcut{move, {"enter", i18n.T("keys_change")}}, []Shortcut{{"esc", i18n.T("go_back")}}
	case LogsPage:
		return []Shortcut{move}, []Shortcut{{"esc", i18n.T("go_back")}}
	}
	if len(s.Tables) > 0 {
		left = append(left, Shortcut{"a", i18n.T("new_connection")})
	}
	left = append(left, Shortcut{"s", i18n.T("settings")}, Shortcut{"w", i18n.T("keys_web")})
	return left, []Shortcut{{"q", i18n.T("quit")}, {"?", i18n.T("keys_all")}}
}
