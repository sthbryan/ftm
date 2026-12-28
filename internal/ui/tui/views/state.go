// Package views draws the terminal view of ftm. Draw turns a State into the
// text of the screen and the places on it that answer to the mouse; nothing
// here keeps anything between two frames.
package views

import "time"

// Phase is what a connection is doing, as far as the screen cares.
type Phase int

const (
	Closed Phase = iota
	Installing
	Opening
	Open
	Closing
	Failed
)

// Busy is true while something is in progress.
func (p Phase) Busy() bool { return p == Installing || p == Opening || p == Closing }

// Table is one saved connection.
type Table struct {
	Name     string
	Provider string
	Port     int
	Phase    Phase
	URL      string
	Error    string
	Players  int
	Visits   int
	Since    time.Time
	Until    time.Time

	// Done and Total are the bytes of the provider being downloaded, when
	// they are known.
	Done, Total int64
}

// Page is what fills the screen under a modal.
type Page int

const (
	HomePage Page = iota
	FormPage
	SettingsPage
	LogsPage
)

// Form is the connection being written.
type Form struct {
	Edit      bool
	Focus     int
	Name      string
	Port      string
	Provider  int
	Providers []string
	Note      string
}

// The stops of the form.
const (
	FormName = iota
	FormProvider
	FormPort
	FormSubmit
	FormStops
)

// Settings is the settings being changed.
type Settings struct {
	Focused              int
	NotificationsEnabled bool
	NotificationSound    bool
	Language             string
	TunnelCount          int
	// Providers is a read-only summary of the downloaded provider binaries,
	// filled in once it has loaded.
	Providers string
}

// The rows of the settings.
const (
	SettingsNotifications = iota
	SettingsSound
	SettingsLanguage
	SettingsClear
	SettingsRows
)

// Shortcut is a key and what it does.
type Shortcut struct{ Key, Label string }

// Button is an answer of a modal.
type Button struct {
	Shortcut
	Danger bool
}

// Modal is a question or a notice over the dimmed page.
type Modal struct {
	Title   string
	Body    []string
	Groups  []Group
	Foot    []string
	Buttons []Button
	Focus   int
}

// Group is a titled list of shortcuts inside a modal.
type Group struct {
	Title string
	Keys  []Shortcut
}

// State is everything a frame needs.
type State struct {
	Width, Height int
	Now           time.Time
	// Frame advances while something is in progress and turns the spinners.
	Frame int
	// MouseX and MouseY are where the mouse is, or -1.
	MouseX, MouseY int

	Page   Page
	Tables []Table
	Cursor int
	// FirstRun is a ftm that never held a connection.
	FirstRun bool

	// Message is the last notice. Problem draws it as one, and Working as
	// something still going on.
	Message string
	Problem bool
	Working bool

	// Update is the version that is out, when it is newer than this one.
	Update string

	Logs     []string
	LogView  string
	LogBelow int

	Form     Form
	Settings Settings
	Modal    *Modal
}

func (s State) table() (Table, bool) {
	if s.Cursor < 0 || s.Cursor >= len(s.Tables) {
		return Table{}, false
	}
	return s.Tables[s.Cursor], true
}

// HitKind is what a click on a part of the screen means.
type HitKind int

const (
	HitTable HitKind = iota
	HitKey
	HitField
	HitProvider
	HitSetting
	HitLanguage
	HitButton
)

// Hit is a part of the screen that answers to the mouse. Index is the table,
// field, provider, setting or button; Key is the key or language.
type Hit struct {
	X, Y, W, H int
	Kind       HitKind
	Index      int
	Key        string
}

// Contains says whether the cell at x, y is part of the hit.
func (h Hit) Contains(x, y int) bool {
	return x >= h.X && x < h.X+h.W && y >= h.Y && y < h.Y+h.H
}

// Screen is a drawn State.
type Screen struct {
	Text             string
	Hits             []Hit
	HasCursor        bool
	CursorX, CursorY int
}
