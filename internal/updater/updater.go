package updater

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/sthbryan/ftm/internal/buildinfo"
)

const (
	defaultRepo     = "sthbryan/ftm"
	apiTimeout      = 15 * time.Second
	downloadTimeout = 5 * time.Minute
	userAgent       = "ftm-updater"
)

type Release struct {
	TagName    string  `json:"tag_name"`
	Prerelease bool    `json:"prerelease"`
	Draft      bool    `json:"draft"`
	HTMLURL    string  `json:"html_url"`
	Assets     []Asset `json:"assets"`
}

type Asset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

type Info struct {
	CurrentVersion string
	LatestVersion  string
	Tag            string
	AssetURL       string
	AssetName      string
	HasUpdate      bool
	ReleaseURL     string
	Method         Method
	// Command updates a Homebrew installation.
	Command string
}

type Updater struct {
	repo string
	cli  *http.Client
	urls sources
}

// sources is where each kind of installation gets its new versions. A release
// is on GitHub days before the Store approves it, and before the tap has it.
type sources struct {
	github, tap, store string
}

func New(repo string) *Updater {
	if repo == "" {
		repo = defaultRepo
	}
	return &Updater{
		repo: repo,
		cli:  &http.Client{Timeout: apiTimeout},
		urls: sources{
			github: "https://api.github.com/repos/" + repo + "/releases/latest",
			tap:    "https://raw.githubusercontent.com/sthbryan/homebrew-tap/main",
			store:  "https://displaycatalog.mp.microsoft.com/v7.0/products/9MXGZ53R7XM9?market=US&languages=en-US",
		},
	}
}

// Check looks for a newer ftm in the place this installation came from.
func (u *Updater) Check(currentVersion string) (*Info, error) {
	return u.check(currentVersion, DetectMethod(), buildinfo.IsDesktop())
}

func (u *Updater) check(currentVersion string, method Method, desktop bool) (*Info, error) {
	var latest string
	var err error
	switch method {
	case MethodStore:
		latest, err = u.storeVersion()
	case MethodHomebrew:
		latest, err = u.tapVersion(desktop)
	default:
		return u.checkGitHub(currentVersion, method)
	}
	if err != nil {
		return nil, err
	}

	info := &Info{
		CurrentVersion: strings.TrimPrefix(currentVersion, "v"),
		LatestVersion:  latest,
		Tag:            "v" + latest,
		HasUpdate:      compareSemver(latest, currentVersion) > 0,
		ReleaseURL:     fmt.Sprintf("https://github.com/%s/releases/tag/v%s", u.repo, latest),
		Method:         method,
	}
	if method == MethodHomebrew {
		info.Command = brewCommand(desktop)
	}
	return info, nil
}

func (u *Updater) checkGitHub(currentVersion string, method Method) (*Info, error) {
	rel, err := u.fetchLatest()
	if err != nil {
		return nil, err
	}

	latestVersion := strings.TrimPrefix(rel.TagName, "v")
	cur := strings.TrimPrefix(currentVersion, "v")

	assetName := platformAssetName()
	assetURL := ""
	for _, a := range rel.Assets {
		if a.Name == assetName {
			assetURL = a.BrowserDownloadURL
			break
		}
	}
	if assetURL == "" && method == MethodSelf {
		return nil, fmt.Errorf("no asset %q in release %s (available: %s)",
			assetName, rel.TagName, listAssetNames(rel.Assets))
	}

	return &Info{
		CurrentVersion: cur,
		LatestVersion:  latestVersion,
		Tag:            rel.TagName,
		AssetURL:       assetURL,
		AssetName:      assetName,
		HasUpdate:      compareSemver(latestVersion, cur) > 0,
		ReleaseURL:     rel.HTMLURL,
		Method:         method,
	}, nil
}

func (u *Updater) fetchLatest() (*Release, error) {
	body, err := u.get(u.urls.github)
	if err != nil {
		return nil, err
	}

	var rel Release
	if err := json.Unmarshal(body, &rel); err != nil {
		return nil, fmt.Errorf("decode failed: %w", err)
	}
	if rel.Prerelease || rel.Draft {
		return nil, fmt.Errorf("latest release is prerelease/draft")
	}
	if rel.TagName == "" {
		return nil, fmt.Errorf("release has no tag_name")
	}
	return &rel, nil
}

var (
	caskVersion    = regexp.MustCompile(`(?m)^\s*version "(\d+\.\d+\.\d+)"`)
	formulaVersion = regexp.MustCompile(`/releases/download/v(\d+\.\d+\.\d+)/`)
	// Family name, then the version with the fourth number the Store wants.
	storePackage = regexp.MustCompile(`_(\d+\.\d+\.\d+)\.\d+_`)
)

// tapVersion is the version Homebrew would install.
func (u *Updater) tapVersion(desktop bool) (string, error) {
	file, version := "/Formula/"+brewFormula+".rb", formulaVersion
	if desktop {
		file, version = "/Casks/"+brewCask+".rb", caskVersion
	}
	body, err := u.get(u.urls.tap + file)
	if err != nil {
		return "", err
	}
	found := version.FindSubmatch(body)
	if found == nil {
		return "", fmt.Errorf("no version in the tap's %s", file)
	}
	return string(found[1]), nil
}

// storeVersion is the version people can get from the Microsoft Store today.
func (u *Updater) storeVersion() (string, error) {
	body, err := u.get(u.urls.store)
	if err != nil {
		return "", err
	}
	var catalog struct {
		Product struct {
			DisplaySkuAvailabilities []struct {
				Sku struct {
					Properties struct {
						Packages []struct{ PackageFullName string }
					}
				}
			}
		}
	}
	if err := json.Unmarshal(body, &catalog); err != nil {
		return "", fmt.Errorf("decode failed: %w", err)
	}

	latest := ""
	for _, sku := range catalog.Product.DisplaySkuAvailabilities {
		for _, pkg := range sku.Sku.Properties.Packages {
			found := storePackage.FindStringSubmatch(pkg.PackageFullName)
			if found != nil && (latest == "" || compareSemver(found[1], latest) > 0) {
				latest = found[1]
			}
		}
	}
	if latest == "" {
		return "", errors.New("the Microsoft Store lists no version")
	}
	return latest, nil
}

func (u *Updater) get(url string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := u.cli.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("%s status %d: %s", req.URL.Host, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return io.ReadAll(io.LimitReader(resp.Body, 4<<20))
}

func (u *Updater) Apply(info *Info) error {
	if info.Method != MethodSelf {
		return ErrNotSelfUpdatable
	}

	execPath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate binary: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(execPath); err == nil {
		execPath = resolved
	}

	tmp, err := os.CreateTemp(filepath.Dir(execPath), "ftm-update-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp: %w", err)
	}
	tmpPath := tmp.Name()

	if err := downloadFile(info.AssetURL, tmp); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("download: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("close temp: %w", err)
	}

	return applyUpdate(execPath, tmpPath)
}

func downloadFile(url string, dst *os.File) error {
	cli := &http.Client{Timeout: downloadTimeout}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/octet-stream")

	resp, err := cli.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	_, err = io.Copy(dst, resp.Body)
	return err
}

func platformAssetName() string {
	name := fmt.Sprintf("ftm-%s-%s", osAlias(), archAlias())
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return name
}

func osAlias() string {
	switch runtime.GOOS {
	case "darwin":
		return "macos"
	case "linux":
		return "linux"
	case "windows":
		return "windows"
	}
	return runtime.GOOS
}

func archAlias() string {
	switch runtime.GOARCH {
	case "amd64":
		return "x64"
	case "arm64":
		return "arm64"
	}
	return runtime.GOARCH
}

func compareSemver(a, b string) int {
	pa := parseSemver(a)
	pb := parseSemver(b)
	for i := 0; i < 3; i++ {
		if pa[i] < pb[i] {
			return -1
		}
		if pa[i] > pb[i] {
			return 1
		}
	}
	return 0
}

func parseSemver(v string) [3]int {
	v = strings.TrimPrefix(v, "v")
	parts := strings.SplitN(v, ".", 3)
	var out [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		seg := strings.SplitN(parts[i], "-", 2)[0]
		seg = strings.SplitN(seg, "+", 2)[0]
		n, _ := strconv.Atoi(seg)
		out[i] = n
	}
	return out
}

func listAssetNames(assets []Asset) string {
	names := make([]string, 0, len(assets))
	for _, a := range assets {
		names = append(names, a.Name)
	}
	return strings.Join(names, ", ")
}
