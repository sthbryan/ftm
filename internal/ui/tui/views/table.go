package views

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/sthbryan/ftm/internal/i18n"
	"github.com/sthbryan/ftm/internal/ui/tui/ui"
)

// table is the pane of the chosen connection: its name and what it is doing,
// the one thing to know, what can be done with it, its facts, and the end of
// its log in the room that is left.
func (p *page) table(t Table, s State, f frame, top int) {
	x, w, y := f.paneX, f.paneW, top

	state := p.state(t)
	p.put(x, y, p.bold().Render(ui.Truncate(t.Name, max(w-lipgloss.Width(state)-2, 1))))
	p.put(x+w-lipgloss.Width(state), y, state)
	y += 2

	if rows := p.news(t, x, y, w); rows > 0 {
		y += rows + 1
	}
	if keys := fitting(actions(t), w); len(keys) > 0 {
		y = p.flow(x, y, w, keys) + 1
	}

	facts := t.facts(s.Now)
	col := 0
	for _, f := range facts {
		col = max(col, lipgloss.Width(f.label)+3)
	}
	for _, f := range facts {
		value := p.text().Render(f.value)
		if f.urgent {
			value = p.danger().Render(f.value)
		}
		if f.note != "" && col+lipgloss.Width(f.value)+2+lipgloss.Width(f.note) <= w {
			value += "  " + p.dim().Render(f.note)
		}
		p.put(x, y, p.dim().Render(f.label))
		p.put(x+col, y, value)
		y++
	}
	p.tail(s.Logs, f, y+1)
}

// state says what the connection is doing in words.
func (p *page) state(t Table) string {
	spin := p.spin() + " "
	if p.theme.Plain {
		spin = "" // the words end in an ellipsis already
	}
	switch t.Phase {
	case Installing:
		return p.text().Render(spin + i18n.T("downloading"))
	case Opening:
		return p.text().Render(spin + i18n.T("table_opening"))
	case Closing:
		return p.text().Render(spin + i18n.T("table_closing"))
	case Open:
		return p.bold().Render("● " + i18n.T("state_open"))
	case Failed:
		return p.danger().Render("! " + i18n.T("error"))
	}
	return p.dim().Render(i18n.T("state_closed"))
}

// news draws the one thing to know about the connection and returns how many
// rows it took.
func (p *page) news(t Table, x, y, w int) int {
	switch t.Phase {
	case Closed:
		rows := wrap(p.dim(), i18n.T("closed_lead"), w)
		p.rows(x, y, rows)
		return len(rows)
	case Open:
		return p.link(t.URL, x, y, w)
	case Opening:
		rows := wrap(p.text(), i18n.TF("opening_wait", i18n.ProviderText(t.Provider)), w)
		p.rows(x, y, rows)
		return len(rows)
	case Installing:
		return p.download(t, x, y, w)
	case Failed:
		plain, raw := t.reason()
		rows := wrap(p.text(), plain, w)
		if raw != "" {
			more := wrap(p.dim(), raw, w)
			rows = append(rows, more[:min(len(more), 2)]...)
		}
		rows = rows[:min(len(rows), 6)]
		p.rows(x, y, rows)
		return len(rows)
	}
	return 0
}

// download shows a provider on its way: a bar once its size is known, and
// words alone until then.
func (p *page) download(t Table, x, y, w int) int {
	rows := wrap(p.text(), i18n.TF("hero_installing", i18n.ProviderText(t.Provider)), w)
	next := p.rows(x, y, rows)
	percent, ok := t.percent()
	if !ok {
		return next - y
	}
	mb := func(n int64) string { return fmt.Sprintf("%.1f", float64(n)/(1<<20)) }
	label := fmt.Sprintf("%3d%%  ", percent) + i18n.TF("download_size", mb(t.Done), mb(t.Total))
	bar := min(w-lipgloss.Width(label)-2, 40)
	if bar < 8 {
		p.put(x, next+1, p.text().Render(strings.TrimSpace(label)))
		return next + 2 - y
	}
	done := percent * bar / 100
	p.put(x, next+1, p.text().Render(strings.Repeat("━", done))+
		p.ink(p.theme.Line).Render(strings.Repeat("─", bar-done))+
		"  "+p.text().Render(label))
	return next + 2 - y
}

// actions are the keys that act on the connection now, the main one first.
func actions(t Table) []action {
	key := func(k, label string) action { return action{Shortcut: Shortcut{k, label}} }
	main := func(k, label string) action {
		a := key(k, label)
		a.main = true
		return a
	}
	switch t.Phase {
	case Open:
		return []action{main("c", i18n.T("copy_link")), key("t", i18n.T("close_table")), key("l", i18n.T("logs"))}
	case Opening:
		return []action{key("t", i18n.T("cancel")), key("l", i18n.T("logs"))}
	case Failed:
		return []action{main("enter", i18n.T("retry")), key("e", i18n.T("edit")), key("l", i18n.T("logs")), key("d", i18n.T("delete"))}
	case Closed:
		return []action{main("enter", i18n.T("open")), key("e", i18n.T("edit")), key("d", i18n.T("delete"))}
	}
	return nil
}

// fitting leaves the logs to their key when the actions need a second row:
// their end is on screen anyway.
func fitting(keys []action, w int) []action {
	if rowWidth(keys, keyGap-1) <= w {
		return keys
	}
	return slices.DeleteFunc(keys, func(k action) bool { return k.Key == "l" })
}

type fact struct {
	label, value, note string
	urgent             bool
}

// closingSoon is when the end of a link stops being a detail.
const closingSoon = 5 * time.Minute

func (t Table) facts(now time.Time) []fact {
	var out []fact
	if t.Phase == Open {
		out = append(out, fact{label: i18n.T("beacon_players"), value: strconv.Itoa(t.Players)})
		if !t.Until.IsZero() {
			left := t.Until.Sub(now)
			f := fact{label: i18n.T("fact_until"), value: t.Until.Format("15:04"), urgent: left <= closingSoon}
			if left > 0 {
				f.value += ", " + i18n.TF("time_in", span(left+time.Minute-1))
			}
			out = append(out, f)
		}
		if !t.Since.IsZero() {
			f := fact{label: i18n.T("fact_since"), value: t.Since.Format("15:04")}
			if open := now.Sub(t.Since); open >= time.Minute {
				f.value += ", " + i18n.TF("time_ago", span(open))
			}
			out = append(out, f)
		}
		out = append(out, fact{label: i18n.T("detail_visitors"), value: strconv.Itoa(t.Visits)})
	}
	return append(out,
		fact{label: i18n.T("provider_label"), value: i18n.ProviderText(t.Provider), note: t.limit()},
		fact{label: i18n.T("local_port"), value: strconv.Itoa(t.Port)},
	)
}

// limit is what to know about the provider before opening the table.
func (t Table) limit() string {
	if t.Phase == Open {
		return ""
	}
	return ProviderNote(t.Provider)
}

// ProviderNote is the one thing that sets a provider apart.
func ProviderNote(provider string) string {
	switch provider {
	case "cloudflared":
		return i18n.T("provider_note_cloudflared")
	case "tunnelmole":
		return i18n.T("provider_note_tunnelmole")
	case "localhostrun":
		return i18n.T("provider_note_localhostrun")
	case "serveo":
		return i18n.T("provider_note_serveo")
	case "pinggy":
		return i18n.T("provider_note_pinggy")
	}
	return ""
}

func span(d time.Duration) string {
	m := int(d / time.Minute)
	if m < 60 {
		return fmt.Sprintf("%d min", m)
	}
	return fmt.Sprintf("%d h %d min", m/60, m%60)
}

// link draws the public link so the terminal can open it, and a click copies
// it. It is never cut: with no room it loses its https://, and then it goes
// on in the next row.
func (p *page) link(url string, x, y, w int) int {
	style := p.bold().Hyperlink(url)
	if lipgloss.Width(url) > w {
		if _, short, ok := strings.Cut(url, "://"); ok {
			url = short
		}
	}
	rows := 0
	for r := []rune(url); len(r) > 0; rows++ {
		n := breakAt(r, max(w, 1))
		row := style
		if p.under(x, y+rows, n) {
			row = row.Underline(true)
		}
		p.put(x, y+rows, row.Render(string(r[:n])))
		p.hit(Hit{X: x, Y: y + rows, W: n, Kind: HitKey, Key: "c"})
		r = r[n:]
	}
	return rows
}

// breakAt is how much of a link goes in a row: up to a dot or a dash, and
// never inside the last two words of the domain.
func breakAt(r []rune, width int) int {
	if len(r) <= width {
		return len(r)
	}
	for at := width - 1; at > width/3; at-- {
		if strings.ContainsRune(".-/", r[at]) && strings.ContainsRune(string(r[at+1:]), '.') {
			return at + 1
		}
	}
	return width
}

var hints = []struct {
	match *regexp.Regexp
	text  func() string
}{
	{regexp.MustCompile(`(?i)executable file not found|no such file or directory|not installed|command not found`), func() string { return i18n.T("error_hint_binary") }},
	{regexp.MustCompile(`(?i)connection refused|econnrefused|failed to connect to localhost|dial tcp .*: connect`), func() string { return i18n.T("error_hint_port") }},
	{regexp.MustCompile(`(?i)429|rate.?limit|too many requests|quota`), func() string { return i18n.T("error_hint_rate_limit") }},
	{regexp.MustCompile(`(?i)no such host|dns|network is unreachable|i/o timeout|tls handshake`), func() string { return i18n.T("error_hint_network") }},
	{regexp.MustCompile(`(?i)unauthorized|forbidden|401|403|invalid token|authentication`), func() string { return i18n.T("error_hint_auth") }},
	{regexp.MustCompile(`(?i)address already in use|port .* in use`), func() string { return i18n.T("error_hint_port_taken") }},
}

// reason says why a connection stopped in plain words, with the provider's
// own words apart. The rules are the web view's (lib/utils/providerError.ts).
func (t Table) reason() (plain, raw string) {
	message := strings.Join(strings.Fields(t.Error), " ")
	if message == "" {
		return i18n.T("hero_failed"), ""
	}
	for _, h := range hints {
		if h.match.MatchString(message) {
			return h.text(), message
		}
	}
	return message, ""
}

const minTail = 3

// tail fills what is left of the pane with the end of the log, under a line
// of its own.
func (p *page) tail(logs []string, f frame, from int) {
	most := max(f.floor/3, minTail)
	top := max(from, f.floor-1-most)
	room := f.floor - top - 1
	if len(logs) == 0 || room < minTail {
		return
	}
	if f.lineX >= 0 {
		p.hline(f.lineX, top, p.w-f.lineX, "├")
	} else {
		p.hline(0, top, p.w, "")
	}
	p.put(f.paneX-1, top, p.dim().Render(" "+i18n.T("logs")+" "))
	logs = logs[max(len(logs)-room, 0):]
	for i, l := range logs {
		p.put(f.paneX, top+1+i, p.dim().Render(ui.Truncate(l, f.paneW)))
	}
}
