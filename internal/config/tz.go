package config

import (
	"log"
	"os"
	"strings"
	"time"
)

// DefaultTZ anchors daily/hourly buckets and resets to China Standard Time (UTC+8)
// even in minimal containers that do not ship system tzdata.
var DefaultTZ = time.FixedZone("CST", 8*3600)

var appTZ = ResolveTimezone(firstNonEmpty(os.Getenv("WBP_TZ"), os.Getenv("CCP_TZ"), os.Getenv("TZ")))

// Timezone returns the configured application timezone (WBP_TZ, legacy CCP_TZ, then TZ, else UTC+8).
func Timezone() *time.Location {
	return appTZ
}

// ResolveTimezone loads an IANA timezone name or falls back to DefaultTZ.
func ResolveTimezone(name string) *time.Location {
	name = strings.TrimSpace(name)
	if name == "" {
		return DefaultTZ
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		log.Printf("invalid timezone %q (%v), falling back to CST (+08:00)", name, err)
		return DefaultTZ
	}
	return loc
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
