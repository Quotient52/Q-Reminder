package updater

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.0.0", "1.0.0", 0},
		{"v1.0.1", "1.0.0", 1},
		{"1.0", "1.0.0", 0},
		{"1.2.0", "1.10.0", -1},
		{"2.0.0", "1.99.99", 1},
		{"1.0.0-beta.1", "1.0.0", -1},
		{"1.0.0", "1.0.0-beta.1", 1},
		{"1.0.0-beta.2", "1.0.0-beta.10", -1},
		{"1.0.0+build5", "1.0.0", 0},
		{"dev", "1.0.0", -1},
		{"", "0.0.1", -1},
	}
	for _, tc := range cases {
		if got := CompareVersions(tc.a, tc.b); got != tc.want {
			t.Errorf("CompareVersions(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestPickAssetPrefersPortableWindowsBuild(t *testing.T) {
	assets := []Asset{
		{Name: "Q-Reminder-1.2.0-setup.exe", DownloadURL: "setup"},
		{Name: "Q-Reminder-1.2.0-windows-arm64.exe", DownloadURL: "arm"},
		{Name: "Q-Reminder-1.2.0-windows-amd64.exe", DownloadURL: "portable"},
		{Name: "source.zip", DownloadURL: "source"},
	}
	got := PickAsset(assets)
	if got == nil || got.DownloadURL != "portable" {
		t.Fatalf("got %+v, want the portable amd64 asset", got)
	}
}

func TestCheckLatest(t *testing.T) {
	payload := Release{
		TagName: "v1.2.0",
		Body:    "**Fixes**",
		HTMLURL: "https://github.com/Quotient52/Q-Reminder/releases/tag/v1.2.0",
		Assets: []Asset{
			{Name: "Q-Reminder-Setup-1.2.0.exe", DownloadURL: "https://example.test/setup.exe", Size: 90},
			{Name: "Q-Reminder-1.2.0-windows-amd64.exe", DownloadURL: "https://example.test/app.exe", Size: 100, Digest: "sha256:" + strings.Repeat("a", 64)},
		},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/"+Repo+"/releases/latest" {
			http.NotFound(w, r)
			return
		}
		if !strings.Contains(r.Header.Get("User-Agent"), "Q-Reminder") {
			t.Errorf("unexpected user agent %q", r.Header.Get("User-Agent"))
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload)
	}))
	defer srv.Close()

	c := &Checker{Client: srv.Client(), APIBase: srv.URL}
	info, err := c.Check(context.Background(), Repo, "1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if !info.Available || info.LatestVersion != "v1.2.0" {
		t.Fatalf("unexpected info: %+v", info)
	}
	if info.DownloadURL != "https://example.test/app.exe" || len(info.SHA256) != 64 {
		t.Fatalf("asset not selected: %+v", info)
	}

	info, err = c.Check(context.Background(), Repo, "1.2.0")
	if err != nil {
		t.Fatal(err)
	}
	if info.Available {
		t.Fatal("same version should not be offered as an update")
	}
}

func TestLatestNoReleases(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	c := &Checker{Client: srv.Client(), APIBase: srv.URL}
	if _, err := c.Latest(context.Background(), Repo); err != ErrNoReleases {
		t.Fatalf("err = %v, want ErrNoReleases", err)
	}
}

func TestDownloadVerifiesChecksum(t *testing.T) {
	body := []byte("portable executable bytes")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "25")
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	dir := t.TempDir()
	info := &UpdateInfo{
		LatestVersion: "v1.2.0",
		DownloadURL:   srv.URL,
		SHA256:        checksumBytes(body),
		AssetSize:     int64(len(body)),
	}
	c := &Checker{Client: srv.Client()}
	var progressed int64
	path, err := c.Download(context.Background(), info, dir, func(done, total int64) {
		progressed = done
	})
	if err != nil {
		t.Fatal(err)
	}
	if progressed != int64(len(body)) {
		t.Fatalf("progress = %d, want %d", progressed, len(body))
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(body) {
		t.Fatal("downloaded content mismatch")
	}
	if filepath.Ext(path) != ".exe" || !strings.Contains(filepath.Base(path), "1.2.0") {
		t.Fatalf("unexpected filename %q", path)
	}

	bad := *info
	bad.SHA256 = strings.Repeat("0", 64)
	if _, err := c.Download(context.Background(), &bad, dir, nil); err == nil {
		t.Fatal("expected a checksum error")
	}
}
