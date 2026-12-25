// Package socialiteproviders provides the FasoHub Laravel Go port of socialiteproviders/manager.
package socialiteproviders

// Version is the current semantic version of the package.
const Version = "0.1.0-dev"

// PackageInfo describes the package metadata and Laravel PHP reference.
type PackageInfo struct {
	Name         string
	Version      string
	PHPReference string
	Target       string
}

// Info returns the static metadata for this FasoHub package.
func Info() PackageInfo {
	return PackageInfo{
		Name:         "socialite-providers-go",
		Version:      Version,
		PHPReference: "socialiteproviders/manager",
		Target:       "laravel-go",
	}
}
