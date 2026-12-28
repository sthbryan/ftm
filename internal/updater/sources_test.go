package updater

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// The release is on GitHub, and neither the tap nor the Store has it yet.
func newSources(t *testing.T) *Updater {
	t.Helper()
	files := map[string]string{
		"/github":                 `{"tag_name":"v1.3.0","html_url":"https://example.test/v1.3.0","assets":[{"name":"` + platformAssetName() + `","browser_download_url":"https://example.test/ftm"}]}`,
		"/tap/Casks/ftm.rb":       "cask \"ftm\" do\n  version \"1.2.0\"\n  sha256 \"abc\"\n",
		"/tap/Formula/ftm-cli.rb": `      url "https://github.com/sthbryan/ftm/releases/download/v1.1.0/ftm-macos-arm64"`,
		"/store":                  `{"Product":{"DisplaySkuAvailabilities":[{"Sku":{"Properties":{"Packages":[{"PackageFullName":"sthbryan.FoundryTunnelManager_1.0.9.0_x64__b6b3k2bkqg4mj"},{"PackageFullName":"sthbryan.FoundryTunnelManager_1.0.12.0_x64__b6b3k2bkqg4mj"}]}}}]}}`,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	u := New("")
	u.urls = sources{github: server.URL + "/github", tap: server.URL + "/tap", store: server.URL + "/store"}
	return u
}

func TestEachInstallationAsksWhereItCameFrom(t *testing.T) {
	u := newSources(t)
	tests := []struct {
		name    string
		method  Method
		desktop bool
		want    string
		command string
	}{
		{"GitHub download", MethodDownload, true, "1.3.0", ""},
		{"terminal binary", MethodSelf, false, "1.3.0", ""},
		{"Homebrew app", MethodHomebrew, true, "1.2.0", "brew update && brew upgrade --cask ftm"},
		{"Homebrew terminal", MethodHomebrew, false, "1.1.0", "brew update && brew upgrade ftm-cli"},
		{"Microsoft Store", MethodStore, true, "1.0.12", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := u.check("1.0.0", tt.method, tt.desktop)
			if err != nil {
				t.Fatal(err)
			}
			if info.LatestVersion != tt.want || !info.HasUpdate || info.Command != tt.command || info.Tag != "v"+tt.want {
				t.Errorf("got %+v, want version %s", info, tt.want)
			}

			// Up to date for its source, whatever GitHub has.
			info, err = u.check(tt.want, tt.method, tt.desktop)
			if err != nil || info.HasUpdate {
				t.Errorf("on %s it still offers %+v (%v)", tt.want, info, err)
			}
		})
	}
}

func TestASourceWithoutAVersionIsAnError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("{}"))
	}))
	t.Cleanup(server.Close)
	u := New("")
	u.urls = sources{github: server.URL, tap: server.URL, store: server.URL}
	for _, method := range []Method{MethodStore, MethodHomebrew, MethodDownload} {
		if info, err := u.check("1.0.0", method, true); err == nil {
			t.Errorf("%s: %+v", method, info)
		}
	}
}

func TestTheAppHomebrewMovedToApplications(t *testing.T) {
	room := t.TempDir()
	app := "/Applications/Foundry Tunnel Manager.app/Contents/MacOS/ftm-desktop"
	if caskInstalled(app, []string{room}) {
		t.Error("no cask, but it says Homebrew")
	}
	if err := os.Mkdir(filepath.Join(room, brewCask), 0o755); err != nil {
		t.Fatal(err)
	}
	if !caskInstalled(app, []string{room}) {
		t.Error("the cask isn't found")
	}
	if caskInstalled("/Users/me/Downloads/Foundry Tunnel Manager.app/Contents/MacOS/ftm-desktop", []string{room}) {
		t.Error("a copy in Downloads isn't Homebrew's")
	}
}
