package buildinfo

import (
	"fmt"
	"runtime"
	"strings"
)

// These variables are intended to be overridden at build time with -ldflags "-X ...".
var (
	Version   = "0.1.0"
	Commit    = "dev"
	BuildDate = ""
	Repo      = "hey-yx/workbuddy2api-pure"
)

type Info struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	BuildDate string `json:"buildDate,omitempty"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
	GoVersion string `json:"goVersion"`
	Repo      string `json:"repo"`
}

func NormalizedVersion() string {
	v := strings.TrimSpace(Version)
	v = strings.TrimPrefix(v, "v")
	v = strings.TrimPrefix(v, "V")
	if v == "" {
		return "0.1.0"
	}
	return v
}

func Current() Info {
	commit := strings.TrimSpace(Commit)
	if commit == "" {
		commit = "dev"
	}
	repo := strings.TrimSpace(Repo)
	if repo == "" {
		repo = "hey-yx/workbuddy2api-pure"
	}
	return Info{
		Version:   NormalizedVersion(),
		Commit:    commit,
		BuildDate: strings.TrimSpace(BuildDate),
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
		GoVersion: runtime.Version(),
		Repo:      repo,
	}
}

func (i Info) String() string {
	parts := []string{i.Commit, i.OS + "/" + i.Arch}
	if i.BuildDate != "" {
		parts = append(parts, "built "+i.BuildDate)
	}
	return fmt.Sprintf("workbuddy2api-pure v%s (%s)", i.Version, strings.Join(parts, ", "))
}
