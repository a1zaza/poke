package version

import (
	_ "embed"
	"regexp"
	"strings"
)

const (
	Source  = "source"
	Release = "release"
)

//go:embed VERSION
var sourceVersion string

// Set by the linker for CI image builds.
var releaseVersion string

type Info struct {
	Number       string `json:"version"`
	Distribution string `json:"distribution"`
}

var numberPattern = regexp.MustCompile(`^[0-9][0-9A-Za-z.+-]{0,100}$`)

func (i Info) Valid() bool {
	return numberPattern.MatchString(i.Number) && (i.Distribution == Source || i.Distribution == Release)
}

func Current() Info {
	if releaseVersion != "" {
		return Info{Number: releaseVersion, Distribution: Release}
	}
	return Info{Number: strings.TrimSpace(sourceVersion), Distribution: Source}
}
