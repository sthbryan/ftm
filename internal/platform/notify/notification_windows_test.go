//go:build windows

package notify

import (
	"encoding/xml"
	"testing"
)

func TestToastXMLKeepsNamesAsText(t *testing.T) {
	for _, name := range []string{
		"Baldur's Gate",
		"Dungeons & Dragons <5e>",
		"La maldición de Strahd 🎲",
		"</text><text>quoted \"name\"",
	} {
		var toast struct {
			Text []string `xml:"visual>binding>text"`
		}
		if err := xml.Unmarshal([]byte(toastXML(name, "body")), &toast); err != nil {
			t.Errorf("%q: %v", name, err)
			continue
		}
		if len(toast.Text) != 2 || toast.Text[0] != name {
			t.Errorf("toast text = %q, want %q first", toast.Text, name)
		}
	}
}
