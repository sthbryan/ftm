package views

import (
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/sthbryan/ftm/internal/i18n"
	"github.com/sthbryan/ftm/internal/ui/tui/ui"
)

// welcome is the pane before there is anything to choose: what ftm is for the
// first time, and the way back in after that.
func (p *page) welcome(s State, f frame, y int) {
	x, w := f.paneX, min(f.paneW, 64)
	title, lead, start := i18n.T("ready_empty_title"), i18n.T("ready_empty_body"), i18n.T("new_connection")
	if s.FirstRun {
		title, lead, start = i18n.T("welcome_title"), i18n.T("welcome_lead"), i18n.T("create_first")
	}
	p.put(x, y, p.bold().Render(title))
	y = p.rows(x, y+2, wrap(p.text(), lead, w)) + 1

	if s.FirstRun {
		var steps []string
		for i, key := range []struct{ title, body string }{
			{"welcome_step_provider_title", "welcome_step_provider_body"},
			{"welcome_step_port_title", "welcome_step_port_body"},
			{"welcome_step_share_title", "welcome_step_share_body"},
		} {
			steps = append(steps, p.dim().Render(strconv.Itoa(i+1)+"  ")+p.bold().Render(i18n.T(key.title)))
			for _, l := range wrap(p.dim(), i18n.T(key.body), w-3) {
				steps = append(steps, "   "+l)
			}
			steps = append(steps, "")
		}
		if y+len(steps)+1 <= p.floor {
			y = p.rows(x, y, steps)
		}
	}
	p.solid(x, min(y, p.floor-1), Shortcut{"a", start})
}

// logs is the log on a page of its own.
func (p *page) logs(s State, f frame) {
	t, _ := s.table()
	title := i18n.T("logs")
	p.put(f.paneX, f.top, p.bold().Render(ui.Truncate(t.Name, max(f.paneW-lipgloss.Width(title)-2, 1)))+"  "+p.dim().Render(title))
	if s.LogBelow > 0 {
		more := i18n.TF("more_below", s.LogBelow)
		p.put(p.w-panePad-lipgloss.Width(more), f.top, p.dim().Render(more))
	}
	if strings.TrimSpace(s.LogView) == "" {
		p.put(f.paneX, f.top+2, p.dim().Render(i18n.T("no_logs")))
		return
	}
	p.rows(f.paneX, f.top+2, strings.Split(s.LogView, "\n"))
}

// LogSize is the room the log has on its page.
func LogSize(width, height int) (int, int) {
	f := layout(State{Width: width, Height: height})
	return max(width-2*panePad, 1), max(f.floor-f.top-2, 1)
}

// input is a field to type in.
func (p *page) input(x, y, w int, value string, focused bool) {
	style := p.text().Background(p.theme.Hover)
	if focused {
		style = p.text().Background(p.theme.Key)
	}
	if p.theme.Plain {
		style = lipgloss.NewStyle().Underline(true)
	}
	// A long value shows its end, where the cursor is.
	room := max(w-3, 1)
	for lipgloss.Width(value) > room {
		_, value = cutFirst(value)
	}
	p.put(x, y, style.Render(" "+value+strings.Repeat(" ", max(w-1-lipgloss.Width(value), 0))))
	if cx := x + 1 + lipgloss.Width(value); focused && y < p.floor && cx < p.w {
		p.cursor, p.cx, p.cy = true, cx, y
	}
}

func cutFirst(s string) (string, string) {
	r := []rune(s)
	return string(r[:1]), string(r[1:])
}

func (p *page) label(text string, focused, hot bool) string {
	style := p.dim()
	if focused {
		style = p.bold()
	}
	if hot {
		style = style.Underline(true)
	}
	return style.Render(text)
}

// form is a connection being written.
func (p *page) form(v Form, x, y, w int) {
	title, submit := i18n.T("new_connection"), i18n.T("create")
	if v.Edit {
		title, submit = i18n.T("edit_connection"), i18n.T("save")
	}
	names := []string{i18n.T("name_label"), i18n.T("provider_label"), i18n.T("local_port")}
	col := widest(names...) + 3
	field := min(max(w-col, 8), 40)

	choices := p.choices(v, max(w-col, 8))
	gap := 2
	if y+2+2+len(choices)+2+2+1 > p.floor {
		gap = 1
		choices = p.choice(v)
	}

	p.put(x, y, p.bold().Render(title))
	y += gap

	label := func(i int) {
		lw := lipgloss.Width(names[i])
		p.put(x, y, p.label(names[i], v.Focus == i, p.under(x, y, lw)))
		p.hit(Hit{X: x, Y: y, W: col, Kind: HitField, Index: i})
	}

	label(FormName)
	p.input(x+col, y, field, v.Name, v.Focus == FormName)
	p.hit(Hit{X: x + col, Y: y, W: field, Kind: HitField, Index: FormName})
	if v.Name == "" {
		p.put(x+col+1, y, p.placeholder(v.Focus == FormName).Render(ui.Truncate(i18n.T("tunnel_name_hint"), field-2)))
	}
	y += gap

	label(FormProvider)
	for i, row := range choices {
		cx := x + col
		for _, c := range row {
			style := p.dim()
			switch {
			case c.index == v.Provider && v.Focus == FormProvider:
				style = p.bold().Reverse(true)
			case c.index == v.Provider && p.theme.Plain:
				style = lipgloss.NewStyle().Bold(true).Underline(true)
			case c.index == v.Provider:
				style = p.bold().Background(p.theme.Key)
			case p.under(cx, y+i, lipgloss.Width(c.text)):
				style = p.text().Underline(true)
			}
			p.put(cx, y+i, style.Render(c.text))
			p.hit(Hit{X: cx, Y: y + i, W: lipgloss.Width(c.text), Kind: HitProvider, Index: c.index})
			cx += lipgloss.Width(c.text)
		}
	}
	y += len(choices)
	p.put(x+col+1, y, p.dim().Render(v.Note))
	y += gap

	label(FormPort)
	p.input(x+col, y, min(field, 9), v.Port, v.Focus == FormPort)
	p.hit(Hit{X: x + col, Y: y, W: min(field, 9), Kind: HitField, Index: FormPort})
	y += gap

	b := Button{Shortcut: Shortcut{"enter", submit}}
	p.button(x+col, y, b, v.Focus == FormSubmit, Hit{Kind: HitField, Index: FormSubmit})
}

func (p *page) placeholder(focused bool) lipgloss.Style {
	switch {
	case p.theme.Plain:
		return lipgloss.NewStyle().Faint(true).Underline(true)
	case focused:
		return p.dim().Background(p.theme.Key)
	}
	return p.dim().Background(p.theme.Hover)
}

type choice struct {
	text  string
	index int
}

// choices are the providers in as many rows as they need.
func (p *page) choices(v Form, w int) [][]choice {
	rows, used := [][]choice{{}}, 0
	for i, name := range v.Providers {
		c := choice{" " + name + " ", i}
		if used > 0 && used+lipgloss.Width(c.text) > w {
			rows, used = append(rows, nil), 0
		}
		rows[len(rows)-1] = append(rows[len(rows)-1], c)
		used += lipgloss.Width(c.text)
	}
	return rows
}

// choice is the chosen provider alone, for a short terminal.
func (p *page) choice(v Form) [][]choice {
	if v.Provider < 0 || v.Provider >= len(v.Providers) {
		return [][]choice{{}}
	}
	return [][]choice{{{" ‹ " + v.Providers[v.Provider] + " › ", v.Provider}}}
}

// settings are the few things the terminal view can change.
func (p *page) settings(v Settings, x, y, w int) {
	gap := 2
	if y+10 > p.floor {
		gap = 1
	}
	p.put(x, y, p.bold().Render(i18n.T("settings")))
	y += gap

	labels := []string{i18n.T("enable_notifications"), i18n.T("notification_sound"), i18n.T("language"), i18n.T("providers_settings_label")}
	col := widest(labels...) + 3
	w = min(w, 64)

	row := func(i int, label string, danger bool, value func(lipgloss.Style) string) {
		chosen := v.Focused == i
		p.row(x-2, y, w+3, chosen, p.under(x-2, y, w+3), func(base lipgloss.Style) string {
			style := base.Foreground(p.theme.Text)
			if danger {
				style = base.Foreground(p.theme.Danger)
			}
			if chosen {
				style = style.Bold(true)
			}
			text := style.Render(label)
			if value != nil {
				text += base.Render(strings.Repeat(" ", col-lipgloss.Width(label))) + value(base)
			}
			return text
		}, func(lipgloss.Style) string { return "" })
		p.hit(Hit{X: x - 2, Y: y, W: w + 3, Kind: HitSetting, Index: i})
		y++
	}
	onOff := func(on bool) func(lipgloss.Style) string {
		return func(base lipgloss.Style) string {
			if on {
				return base.Foreground(p.theme.Text).Bold(true).Render("● " + i18n.T("switch_on"))
			}
			return base.Foreground(p.theme.Dim).Render("○ " + i18n.T("switch_off"))
		}
	}

	row(SettingsNotifications, labels[0], false, onOff(v.NotificationsEnabled))
	row(SettingsSound, labels[1], false, onOff(v.NotificationSound))

	langY := y
	row(SettingsLanguage, labels[2], false, func(base lipgloss.Style) string {
		var out strings.Builder
		for i, lang := range i18n.SupportedLanguages() {
			style := base.Foreground(p.theme.Dim)
			if lang == v.Language {
				style = base.Foreground(p.theme.Text).Bold(true).Underline(true)
			}
			if i > 0 {
				out.WriteString(base.Render("  "))
			}
			out.WriteString(style.Render(i18n.LanguageName(lang)))
		}
		return out.String()
	})
	cx := x + col
	for _, lang := range i18n.SupportedLanguages() {
		lw := lipgloss.Width(i18n.LanguageName(lang))
		p.hit(Hit{X: cx, Y: langY, W: lw, Kind: HitLanguage, Key: lang})
		cx += lw + 2
	}

	if v.TunnelCount > 0 {
		y += gap - 1
		reset := i18n.TF("reset_connections", v.TunnelCount)
		if v.TunnelCount == 1 {
			reset = i18n.T("reset_connections_one")
		}
		row(SettingsClear, reset, true, nil)
	}

	y += gap - 1
	value := v.Providers
	if value == "" {
		value = "…"
	}
	p.put(x, y, p.dim().Render(labels[3]))
	p.rows(x+col, y, wrap(p.dim(), value, max(w-col, 8)))
}
