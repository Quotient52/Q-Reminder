// Package updater checks the GitHub releases API, downloads release assets and
// applies a portable Windows update by replacing the running executable.
package updater

import (
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"
)

const (
	// Repo is the GitHub repository used for automatic updates.
	Repo = "Quotient52/X-Reminder"

	// ReleasesPage is a browser-friendly link to the latest release.
	ReleasesPage = "https://github.com/Quotient52/X-Reminder/releases/latest"

	// SupportURL is the project page linked from Settings / About.
	SupportURL = "https://github.com/Quotient52/Q-Reminder"

	defaultAPIBase = "https://api.github.com"
	maxDownload    = 300 << 20 // 300 MiB safety limit
)

// ErrNoReleases is returned when the repository has no published release yet.
var ErrNoReleases = errors.New("no published releases found")

// Asset is a downloadable file attached to a GitHub release.
type Asset struct {
	Name        string `json:"name"`
	DownloadURL string `json:"browser_download_url"`
	Size        int64  `json:"size"`
	Digest      string `json:"digest"`
}

// Release is the subset of the GitHub release payload used by Q-Reminder.
type Release struct {
	TagName     string    `json:"tag_name"`
	Name        string    `json:"name"`
	Body        string    `json:"body"`
	HTMLURL     string    `json:"html_url"`
	PublishedAt time.Time `json:"published_at"`
	Assets      []Asset   `json:"assets"`
}

// UpdateInfo is the result of comparing the latest release with this build.
type UpdateInfo struct {
	CurrentVersion string
	LatestVersion  string
	Available      bool
	Notes          string
	ReleaseURL     string
	PublishedAt    time.Time

	DownloadURL string
	AssetName   string
	AssetSize   int64
	SHA256      string
}

// Checker talks to the GitHub REST API. APIBase and Client are injectable for
// tests.
type Checker struct {
	Client  *http.Client
	APIBase string
}

// NewChecker returns a checker with sensible production defaults.
func NewChecker() *Checker {
	return &Checker{
		Client:  &http.Client{Timeout: 30 * time.Second},
		APIBase: defaultAPIBase,
	}
}

func digestSHA256(digest string) string {
	d := strings.TrimSpace(digest)
	if i := strings.IndexByte(d, ':'); i >= 0 {
		if strings.EqualFold(d[:i], "sha256") {
			return strings.ToLower(d[i+1:])
		}
		return ""
	}
	if len(d) == 64 {
		if _, err := hex.DecodeString(d); err == nil {
			return strings.ToLower(d)
		}
	}
	return ""
}
