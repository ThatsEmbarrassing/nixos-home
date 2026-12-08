// Package sysfs provides low-level helpers for reading numeric and string
// values from /proc and /sys files, plus small formatting utilities shared by
// the sensor binaries.
package sysfs

import (
	"math"
	"os"
	"strconv"
	"strings"
)

// ReadString returns the contents of path with surrounding whitespace trimmed.
func ReadString(path string) (string, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(string(data)), true
}

// ReadFloat parses a decimal number stored in path.
func ReadFloat(path string) (float64, bool) {
	s, ok := ReadString(path)
	if !ok {
		return 0, false
	}
	return ReadFloatString(s)
}

// ReadFloatString parses a decimal number held in s.
func ReadFloatString(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// Atoi converts s to an int, returning 0 when s is not a number.
func Atoi(s string) int {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0
	}
	return v
}

// RoundTo rounds v to the given number of decimal places.
func RoundTo(v float64, places int) float64 {
	p := math.Pow(10, float64(places))
	return math.Round(v*p) / p
}

// Clamp limits v to the inclusive range [lo, hi].
func Clamp(v, lo, hi float64) float64 {
	return math.Min(math.Max(v, lo), hi)
}

// FirstNonEmpty returns the first non-empty string of ss, or "".
func FirstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

// ParseSizeKB converts the human readable cache sizes found in /proc/cpuinfo
// ("12288 KB", "32 MB") into kilobytes. It returns 0 when the value is absent
// or malformed.
func ParseSizeKB(s string) int {
	fields := strings.Fields(strings.TrimSpace(s))
	if len(fields) == 0 {
		return 0
	}

	multiplier := 1
	if len(fields) > 1 {
		switch strings.ToUpper(fields[1]) {
		case "MB", "M":
			multiplier = 1024
		case "GB", "G":
			multiplier = 1024 * 1024
		}
	}

	v, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0
	}
	return int(v * float64(multiplier))
}
