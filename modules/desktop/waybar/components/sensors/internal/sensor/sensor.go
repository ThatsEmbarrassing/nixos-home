// Package sensor provides the percentage-to-severity classification shared by
// the metric sensor binaries (cpu/gpu/ram/disk).
//
// Components that do not measure a load or usage percentage (for example
// zapret or player) do not use this package.
package sensor

import "sensors/internal/report"

// Thresholds holds the usage percentages at which each state starts. A usage
// strictly below Idle is idle, below Warning is normal, below Critical is
// warning, and anything above is critical.
type Thresholds struct {
	Idle     float64
	Warning  float64
	Critical float64
}

// DefaultThresholds keeps a machine idle below 10%, comfortable below 60%,
// elevated below 85%, and critical above that.
var DefaultThresholds = Thresholds{Idle: 10, Warning: 60, Critical: 85}

// Classify maps a usage percentage to one of the four states.
func Classify(usage float64, t Thresholds) string {
	switch {
	case usage < t.Idle:
		return report.StateIdle
	case usage < t.Warning:
		return report.StateNormal
	case usage < t.Critical:
		return report.StateWarning
	default:
		return report.StateCritical
	}
}
