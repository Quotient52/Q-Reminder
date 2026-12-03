package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Download fetches info.DownloadURL into dir and verifies the SHA-256 digest
// published by GitHub when one is available. The returned path points at the
// downloaded executable.
func (c *Checker) Download(ctx context.Context, info *UpdateInfo, dir string, progress func(downloaded, total int64)) (string, error) {
	if info == nil || info.DownloadURL == "" {
		return "", errors.New("this release does not include a downloadable Windows build")
	}
	if dir == "" {
		dir = os.TempDir()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create download directory: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, info.DownloadURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Q-Reminder-updater")
	req.Header.Set("Accept", "application/octet-stream")

	resp, err := c.client().Do(req)
	if err != nil {
		return "", fmt.Errorf("download update: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download update: server returned %s", resp.Status)
	}

	total := resp.ContentLength
	if total <= 0 {
		total = info.AssetSize
	}
	if total > maxDownload {
		return "", errors.New("update asset is unexpectedly large")
	}

	tmp, err := os.CreateTemp(dir, ".q-reminder-update-*.part")
	if err != nil {
		return "", fmt.Errorf("create update file: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := func() {
		tmp.Close()
		os.Remove(tmpPath)
	}

	hasher := sha256.New()
	writer := io.MultiWriter(tmp, hasher)
	buf := make([]byte, 64<<10)
	var downloaded int64
	lastReport := time.Now()

	reader := io.LimitReader(resp.Body, maxDownload+1)
	for {
		n, readErr := reader.Read(buf)
		if n > 0 {
			downloaded += int64(n)
			if downloaded > maxDownload {
				cleanup()
				return "", errors.New("update download exceeded the safety limit")
			}
			if _, err := writer.Write(buf[:n]); err != nil {
				cleanup()
				return "", fmt.Errorf("write update: %w", err)
			}
			if progress != nil && time.Since(lastReport) > 120*time.Millisecond {
				progress(downloaded, total)
				lastReport = time.Now()
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			cleanup()
			return "", fmt.Errorf("read update: %w", readErr)
		}
	}
	if progress != nil {
		progress(downloaded, total)
	}
	if total > 0 && downloaded != total {
		cleanup()
		return "", fmt.Errorf("update download incomplete (%d of %d bytes)", downloaded, total)
	}
	if info.SHA256 != "" {
		got := hex.EncodeToString(hasher.Sum(nil))
		if !strings.EqualFold(got, info.SHA256) {
			cleanup()
			return "", errors.New("update checksum verification failed")
		}
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return "", err
	}
	_ = os.Chmod(tmpPath, 0o755)

	name := "Q-Reminder-" + safeVersion(info.LatestVersion) + ".exe"
	target := filepath.Join(dir, name)
	_ = os.Remove(target)
	if err := os.Rename(tmpPath, target); err != nil {
		os.Remove(tmpPath)
		return "", fmt.Errorf("save update: %w", err)
	}
	return target, nil
}

func safeVersion(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return "update"
	}
	var b strings.Builder
	for _, r := range v {
		switch {
		case r >= '0' && r <= '9', r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r == '.', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

// checksumBytes is a small helper used by tests.
func checksumBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
