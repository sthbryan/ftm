package notify

import (
	"encoding/xml"
	"regexp"
	"strings"
	"testing"
)

func TestToastScriptKeepsNamesAsText(t *testing.T) {
	for _, name := range []string{
		"Baldur's Gate",
		"Baldur’s Gate",
		"'); Start-Process calc; ('",
		"Dungeons & Dragons <5e>",
		"La maldición de Strahd 🎲",
		"$env:USERNAME `n \"quoted\"",
	} {
		script := toastScript(name, "body")
		found := regexp.MustCompile(`LoadXml\('([^']*)'\)`).FindStringSubmatch(script)
		if found == nil {
			t.Errorf("%q breaks out of the PowerShell string:\n%s", name, script)
			continue
		}
		if i := strings.IndexFunc(found[1], func(r rune) bool { return r > '~' }); i >= 0 {
			t.Errorf("%q leaves a character PowerShell could read as a quote: %s", name, found[1])
		}
		var toast struct {
			Text []string `xml:"visual>binding>text"`
		}
		if err := xml.Unmarshal([]byte(found[1]), &toast); err != nil {
			t.Errorf("%q: %v", name, err)
			continue
		}
		if len(toast.Text) != 2 || toast.Text[0] != name {
			t.Errorf("toast text = %q, want %q first", toast.Text, name)
		}
	}
}

func TestSoundScriptUsesSoundsWindowsHas(t *testing.T) {
	for _, sound := range []SoundType{SoundStartup, SoundSuccess, SoundError, SoundWarning, SoundAlert, SoundInfo} {
		if script := soundScript(sound); !regexp.MustCompile(`SystemSounds\]::(Asterisk|Hand|Exclamation)\.Play`).MatchString(script) {
			t.Errorf("sound %v runs %s", sound, script)
		}
	}
}
