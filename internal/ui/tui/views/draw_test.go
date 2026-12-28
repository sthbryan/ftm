package views

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/sthbryan/ftm/internal/i18n"
	"github.com/sthbryan/ftm/internal/ui/tui/ui"
)

const longLink = "https://considerable-wellington-permalink-recreation.trycloudflare.com"

func at(clock string) time.Time {
	t, _ := time.ParseInLocation("2006-01-02 15:04", "2026-03-01 "+clock, time.Local)
	return t
}

func base(w, h int) State {
	return State{
		Width: w, Height: h, Now: at("20:17"), MouseX: -1, MouseY: -1,
		Tables: []Table{
			{Name: "Curse of Strahd", Provider: "cloudflared", Port: 30000, Phase: Open, URL: longLink, Players: 4, Visits: 6, Since: at("20:05")},
			{Name: "A very long name for a table that nobody would ever type but somebody pasted", Provider: "serveo", Port: 30001},
			{Name: "ドラゴンの卓", Provider: "pinggy", Port: 65535, Phase: Failed, Error: "ssh: connect to host a.pinggy.io port 443: i/o timeout"},
		},
	}
}

func states(w, h int) map[string]State {
	out := map[string]State{}
	add := func(name string, change func(*State)) {
		s := base(w, h)
		change(&s)
		out[name] = s
	}
	logs := []string{"one", "two " + strings.Repeat("long ", 60), "three", "four", "five", "six", "seven", "eight"}

	add("open", func(s *State) { s.Logs = logs })
	add("open with an end", func(s *State) { s.Tables[0].Until = at("20:20"); s.Update = "9.9.9" })
	add("closed", func(s *State) { s.Cursor = 1 })
	add("failed", func(s *State) { s.Cursor = 2; s.Logs = logs })
	add("opening", func(s *State) { s.Tables[0].Phase = Opening })
	add("installing", func(s *State) { s.Tables[0].Phase = Installing })
	add("downloading", func(s *State) {
		s.Tables[0].Phase, s.Tables[0].Done, s.Tables[0].Total = Installing, 14<<20, 38<<20
	})
	add("message", func(s *State) { s.Message = strings.Repeat("a long message ", 20); s.Problem = true })
	add("first run", func(s *State) { s.Tables, s.FirstRun = nil, true })
	add("empty", func(s *State) { s.Tables = nil })
	add("many", func(s *State) {
		s.Tables = nil
		for i := range 60 {
			s.Tables = append(s.Tables, Table{Name: fmt.Sprintf("Table %02d", i), Provider: "cloudflared", Port: 30000})
		}
		s.Cursor = 31
	})
	for focus := range FormStops {
		add(fmt.Sprintf("form %d", focus), func(s *State) {
			s.Page = FormPage
			s.Form = Form{Focus: focus, Name: strings.Repeat("name ", 20), Port: "30000",
				Providers: []string{"Cloudflare", "Tunnelmole", "localhost.run", "Serveo", "Pinggy"}, Provider: 3, Note: ProviderNote("serveo")}
		})
	}
	add("settings", func(s *State) {
		s.Page = SettingsPage
		s.Settings = Settings{Language: "en", TunnelCount: 3, Providers: "Cloudflare, Tunnelmole and more, 80 MB"}
	})
	add("logs", func(s *State) { s.Page, s.LogView, s.LogBelow = LogsPage, strings.Join(logs, "\n"), 12 })
	add("no logs", func(s *State) { s.Page = LogsPage })
	add("question", func(s *State) {
		s.Modal = &Modal{Title: "Close this table?", Body: []string{strings.Repeat("Players are in. ", 9)},
			Buttons: []Button{{Shortcut: Shortcut{"esc", "Keep it open"}}, {Shortcut: Shortcut{"y", "Close table"}, Danger: true}}}
	})
	add("keys", func(s *State) {
		keys := []Shortcut{{"enter", "Open or close"}, {"c", "Copy link"}, {"l", "Logs"}, {"e", "Edit"}, {"d", "Delete"}}
		s.Modal = &Modal{Title: "Keys", Groups: []Group{{"This table", keys}, {"Everywhere", keys}},
			Foot: []string{"ftm 1.2.3"}, Buttons: []Button{{Shortcut: Shortcut{"esc", "Close"}}}}
	})
	return out
}

var sizes = [][2]int{{200, 60}, {120, 32}, {100, 30}, {80, 24}, {79, 16}, {60, 15}, {50, 20}, {40, 12}, {30, 8}, {20, 5}, {10, 4}, {5, 2}, {1, 1}}

func inEveryLanguage(t *testing.T, test func(t *testing.T)) {
	before := i18n.GetCurrentLang()
	t.Cleanup(func() { i18n.SetLanguage(before) })
	for _, lang := range i18n.SupportedLanguages() {
		i18n.SetLanguage(lang)
		t.Run(lang, test)
	}
}

func TestDrawFitsAnyTerminal(t *testing.T) {
	inEveryLanguage(t, func(t *testing.T) {
		for _, profile := range []colorprofile.Profile{colorprofile.TrueColor, colorprofile.ASCII} {
			ui.SetProfile(profile)
			t.Cleanup(func() { ui.SetProfile(colorprofile.TrueColor) })
			for _, size := range sizes {
				for name, s := range states(size[0], size[1]) {
					out := Draw(s)
					rows := strings.Split(out.Text, "\n")
					if len(rows) != size[1] {
						t.Errorf("%s at %v has %d rows", name, size, len(rows))
					}
					for _, r := range rows {
						if w := lipgloss.Width(r); w > size[0] {
							t.Errorf("%s at %v has a row %d wide", name, size, w)
							break
						}
					}
					if out.HasCursor && (out.CursorX >= size[0] || out.CursorY >= size[1]) {
						t.Errorf("%s at %v puts the cursor at %d,%d", name, size, out.CursorX, out.CursorY)
					}
				}
			}
		}
	})
}

// linkOn joins what the hits of the link cover.
func linkOn(out Screen) string {
	rows := strings.Split(ansi.Strip(out.Text), "\n")
	link := ""
	for _, h := range out.Hits {
		if h.Kind == HitKey && h.Key == "c" && !strings.Contains(ansi.Cut(rows[h.Y], h.X, h.X+h.W), i18n.T("copy_link")) {
			link += ansi.Cut(rows[h.Y], h.X, h.X+h.W)
		}
	}
	return link
}

func TestTheWholeLinkIsOnScreen(t *testing.T) {
	want := strings.TrimPrefix(longLink, "https://")
	for _, size := range [][2]int{{200, 60}, {120, 32}, {100, 30}, {80, 24}, {60, 15}, {50, 20}, {40, 16}, {30, 16}} {
		got := strings.TrimPrefix(linkOn(Draw(base(size[0], size[1]))), "https://")
		if got != want {
			t.Errorf("at %v the link reads %q", size, got)
		}
	}
}

func TestTheChosenConnectionStaysVisible(t *testing.T) {
	for _, size := range [][2]int{{120, 32}, {80, 24}, {80, 12}, {50, 20}} {
		for cursor := range 60 {
			s := states(size[0], size[1])["many"]
			s.Cursor = cursor
			out := Draw(s)
			found := false
			for _, h := range out.Hits {
				found = found || (h.Kind == HitTable && h.Index == cursor)
			}
			if !found {
				t.Errorf("at %v connection %d is chosen and off screen", size, cursor)
			}
		}
	}
}

func TestScrollHintsShowOnlyWhenThereIsMore(t *testing.T) {
	if out := ansi.Strip(Draw(base(120, 32)).Text); strings.Contains(out, "↓") {
		t.Errorf("three connections in 32 rows say there are more:\n%s", out)
	}
	out := ansi.Strip(Draw(states(120, 32)["many"]).Text)
	if !strings.Contains(out, "↑") || !strings.Contains(out, "↓") {
		t.Errorf("60 connections do not say there are more:\n%s", out)
	}
}

func TestTheCursorSitsAfterTheText(t *testing.T) {
	s := base(100, 30)
	s.Page = FormPage
	s.Form = Form{Focus: FormName, Name: "Peña", Port: "30000", Providers: []string{"Cloudflare"}}
	out := Draw(s)
	if !out.HasCursor {
		t.Fatal("no cursor in the field being typed in")
	}
	row := strings.Split(ansi.Strip(out.Text), "\n")[out.CursorY]
	if before := ansi.Cut(row, 0, out.CursorX); !strings.HasSuffix(before, "Peña") {
		t.Errorf("the cursor is after %q", before)
	}

	for _, focus := range []int{FormProvider, FormSubmit} {
		s.Form.Focus = focus
		if Draw(s).HasCursor {
			t.Errorf("a cursor shows on stop %d, where nothing is typed", focus)
		}
	}
}

func TestAShortTerminalKeepsTheWayToStart(t *testing.T) {
	inEveryLanguage(t, func(t *testing.T) {
		for _, size := range [][2]int{{80, 24}, {80, 14}, {50, 12}} {
			out := ansi.Strip(Draw(states(size[0], size[1])["first run"]).Text)
			if !strings.Contains(out, i18n.T("create_first")) {
				t.Errorf("at %v the first run has no way to start:\n%s", size, out)
			}
		}
	})
}

func TestKeysLookLikeKeysWithoutColour(t *testing.T) {
	ui.SetProfile(colorprofile.ASCII)
	t.Cleanup(func() { ui.SetProfile(colorprofile.TrueColor) })
	out := ansi.Strip(Draw(base(120, 32)).Text)
	for _, want := range []string{"[t]", "[l]", "[?]"} {
		if !strings.Contains(out, want) {
			t.Errorf("%s is missing:\n%s", want, out)
		}
	}
}

func TestTheEndOfATableIsUrgentOnlyWhenNear(t *testing.T) {
	table := base(80, 24).Tables[0]
	for until, urgent := range map[string]bool{"20:20": true, "20:59": false} {
		table.Until = at(until)
		for _, f := range table.facts(at("20:17")) {
			if f.label == i18n.T("fact_until") && f.urgent != urgent {
				t.Errorf("closing at %s: urgent = %v at 20:17", until, f.urgent)
			}
		}
	}
}
