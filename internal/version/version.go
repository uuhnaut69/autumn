// Package version reports the build version of autumn.
package version

import "runtime/debug"

// version is set at build time via:
//
//	-ldflags "-X github.com/uuhnaut69/autumn/internal/version.version=v1.2.3"
//
// It is empty for plain `go build` / `go install`, in which case the version
// is derived from the embedded build info.
var version string

const (
	fallback    = "dev"
	shortRevLen = 12
)

// String returns the version of the running binary.
//
// Resolution order: the version injected via -ldflags, the main module
// version (set by `go install module@version`), the VCS revision embedded by
// the go command, and finally "dev".
func String() string {
	info, ok := debug.ReadBuildInfo()
	return resolve(version, info, ok)
}

func resolve(injected string, info *debug.BuildInfo, ok bool) string {
	if injected != "" {
		return injected
	}
	if !ok || info == nil {
		return fallback
	}
	if v := info.Main.Version; v != "" && v != "(devel)" {
		return v
	}

	var revision string
	var modified bool
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			revision = s.Value
		case "vcs.modified":
			modified = s.Value == "true"
		}
	}
	if revision == "" {
		return fallback
	}
	if len(revision) > shortRevLen {
		revision = revision[:shortRevLen]
	}
	if modified {
		revision += "-dirty"
	}
	return revision
}
