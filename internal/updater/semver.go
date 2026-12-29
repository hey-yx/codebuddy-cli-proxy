package updater

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	semverRe    = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)$`)
	devOrRCSemv = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)-([A-Za-z0-9.-]+)$`)
)

// SemVer represents a strict MAJOR.MINOR.PATCH stable version.
type SemVer struct {
	Major int
	Minor int
	Patch int
}

// ParseVersion parses only strict stable versions (vX.Y.Z or X.Y.Z).
// Prereleases, build metadata, dates, and arbitrary tags are rejected.
func ParseVersion(raw string) (SemVer, bool) {
	m := semverRe.FindStringSubmatch(strings.TrimSpace(raw))
	if m == nil {
		return SemVer{}, false
	}
	maj, err1 := strconv.Atoi(m[1])
	min, err2 := strconv.Atoi(m[2])
	pat, err3 := strconv.Atoi(m[3])
	if err1 != nil || err2 != nil || err3 != nil {
		return SemVer{}, false
	}
	return SemVer{Major: maj, Minor: min, Patch: pat}, true
}

func (v SemVer) Compare(other SemVer) int {
	if v.Major != other.Major {
		if v.Major > other.Major {
			return 1
		}
		return -1
	}
	if v.Minor != other.Minor {
		if v.Minor > other.Minor {
			return 1
		}
		return -1
	}
	if v.Patch != other.Patch {
		if v.Patch > other.Patch {
			return 1
		}
		return -1
	}
	return 0
}

func (v SemVer) String() string {
	return strconv.Itoa(v.Major) + "." + strconv.Itoa(v.Minor) + "." + strconv.Itoa(v.Patch)
}

// IsNewer returns true when candidate is a strict stable release newer than current.
// Remote prereleases are never accepted. If current is a dev/rc build (e.g. "dev" or
// "0.2.0-rc.1"), a stable candidate >= base is considered newer.
func IsNewer(candidate, current string) bool {
	cand, ok := ParseVersion(candidate)
	if !ok {
		return false
	}
	curStr := strings.TrimSpace(current)
	if cur, ok := ParseVersion(curStr); ok {
		return cand.Compare(cur) > 0
	}
	if curStr == "" || strings.EqualFold(curStr, "dev") {
		return true
	}
	if m := devOrRCSemv.FindStringSubmatch(curStr); m != nil {
		base, ok := ParseVersion(m[1] + "." + m[2] + "." + m[3])
		if ok {
			return cand.Compare(base) >= 0
		}
	}
	return false
}
