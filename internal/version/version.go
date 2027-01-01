// Package version exposes the application version supplied at build time.
package version

import "runtime/debug"

// Version is set by GoReleaser for release builds.
var Version = "dev"

// String returns the injected release version, the module version for
// versioned go install builds, or "dev" for local development builds.
func String() string {
	if Version != "dev" {
		return Version
	}
	if info, ok := debug.ReadBuildInfo(); ok &&
		info.Main.Version != "" &&
		info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return Version
}
