// Package version holds build metadata for Q-Reminder.
//
// Version and Commit can be overridden at build time, for example:
//
//	go build -ldflags "-X github.com/quotient52/q-reminder/internal/version.Version=1.2.0"
package version

// Version is the semantic version of this build. Development builds use a
// value that compares lower than any released version so update checks still
// work while developing.
var Version = "1.0.1"

// Commit is the git revision baked into the executable, when available.
var Commit = "dev"

// BuildDate is the UTC date of the build, when injected by the build script.
var BuildDate = ""

// String returns a compact human readable version string.
func String() string {
	if Commit == "" || Commit == "dev" {
		return Version
	}
	return Version + " (" + Commit + ")"
}
