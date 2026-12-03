package updater

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

func (c *Checker) client() *http.Client {
	if c != nil && c.Client != nil {
		return c.Client
	}
	return &http.Client{Timeout: 30 * time.Second}
}

func (c *Checker) apiBase() string {
	if c != nil && c.APIBase != "" {
		return strings.TrimRight(c.APIBase, "/")
	}
	return defaultAPIBase
}

// Latest fetches the newest published release for repo ("owner/name").
func (c *Checker) Latest(ctx context.Context, repo string) (Release, error) {
	url := c.apiBase() + "/repos/" + strings.Trim(repo, "/") + "/releases/latest"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Release{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "Q-Reminder-updater")

	resp, err := c.client().Do(req)
	if err != nil {
		return Release{}, fmt.Errorf("contact GitHub: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return Release{}, ErrNoReleases
	case http.StatusForbidden:
		return Release{}, errors.New("GitHub API rate limit reached; try again later")
	default:
		return Release{}, fmt.Errorf("GitHub API returned %s", resp.Status)
	}

	var release Release
	dec := json.NewDecoder(io.LimitReader(resp.Body, 4<<20))
	if err := dec.Decode(&release); err != nil {
		return Release{}, fmt.Errorf("decode release: %w", err)
	}
	return release, nil
}

// Check compares the latest release against currentVersion and selects a
// Windows executable asset when one is available.
func (c *Checker) Check(ctx context.Context, repo, currentVersion string) (*UpdateInfo, error) {
	release, err := c.Latest(ctx, repo)
	if err != nil {
		return nil, err
	}
	latest := strings.TrimSpace(release.TagName)
	if latest == "" {
		latest = strings.TrimSpace(release.Name)
	}

	info := &UpdateInfo{
		CurrentVersion: strings.TrimSpace(currentVersion),
		LatestVersion:  latest,
		Notes:          strings.TrimSpace(release.Body),
		ReleaseURL:     release.HTMLURL,
		PublishedAt:    release.PublishedAt,
	}
	if info.ReleaseURL == "" {
		info.ReleaseURL = "https://github.com/" + repo + "/releases"
	}
	if latest == "" {
		return info, nil
	}

	info.Available = CompareVersions(latest, currentVersion) > 0
	if asset := PickAsset(release.Assets); asset != nil {
		info.DownloadURL = asset.DownloadURL
		info.AssetName = asset.Name
		info.AssetSize = asset.Size
		info.SHA256 = digestSHA256(asset.Digest)
	}
	return info, nil
}

// PickAsset chooses the most suitable Windows binary from a release. Portable
// executables are preferred over installers, and arm64 builds are avoided.
func PickAsset(assets []Asset) *Asset {
	bestScore := -1 << 30
	var best *Asset
	for i := range assets {
		a := assets[i]
		name := strings.ToLower(a.Name)
		if !strings.HasSuffix(name, ".exe") || a.DownloadURL == "" {
			continue
		}
		score := 0
		switch {
		case strings.Contains(name, "q-reminder"), strings.Contains(name, "q_reminder"), strings.Contains(name, "qreminder"):
			score += 5
		case strings.Contains(name, "x-reminder"), strings.Contains(name, "x_reminder"), strings.Contains(name, "xreminder"):
			score += 4
		}
		if strings.Contains(name, "amd64") || strings.Contains(name, "x86_64") || strings.Contains(name, "64bit") {
			score += 2
		}
		if strings.Contains(name, "portable") {
			score++
		}
		if strings.Contains(name, "arm64") || strings.Contains(name, "aarch64") || strings.Contains(name, "arm") {
			score -= 6
		}
		if strings.Contains(name, "setup") || strings.Contains(name, "installer") || strings.Contains(name, "install") {
			score -= 3
		}
		if strings.Contains(name, "debug") || strings.Contains(name, "sha256") {
			score -= 5
		}
		if score > bestScore {
			bestScore = score
			best = &assets[i]
		}
	}
	return best
}
