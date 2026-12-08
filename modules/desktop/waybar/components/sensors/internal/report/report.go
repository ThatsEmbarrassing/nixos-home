// Package report defines the JSON contract emitted by the Waybar "custom"
// modules and the shared state vocabulary used across them.
//
// It is intentionally generic: it knows nothing about percentages or metrics,
// so both the sensor binaries (cpu/gpu/ram/disk) and the applet binaries
// (zapret, player) build on it. Percentage-to-severity classification lives in
// the separate internal/sensor package, used only by the metric sensors.
package report

// Load states, ordered from least to most severe. They double as the Waybar
// CSS class names.
const (
	StateIdle     = "idle"
	StateNormal   = "normal"
	StateWarning  = "warning"
	StateCritical = "critical"
)

// Severity maps a state to a rank so the heavier of two states can be chosen.
func Severity(state string) int {
	switch state {
	case StateIdle:
		return 0
	case StateNormal:
		return 1
	case StateWarning:
		return 2
	case StateCritical:
		return 3
	default:
		return 0
	}
}

// Worst returns the more severe of the two states.
func Worst(a, b string) string {
	if Severity(a) >= Severity(b) {
		return a
	}
	return b
}

// Contract is the subset of the report that Waybar's "custom" module expects
// when return-type is "json".
type Contract struct {
	Text       string  `json:"text"`
	Alt        string  `json:"alt"`
	Tooltip    string  `json:"tooltip"`
	Class      string  `json:"class"`
	Percentage float64 `json:"percentage"`
	State      string  `json:"state"`
}

// SetState assigns a state and mirrors it into the presentation fields Waybar
// consumes: class drives the CSS, alt drives "format-icons", and state keeps a
// human-readable copy.
func (c *Contract) SetState(state string) {
	c.Class = state
	c.Alt = state
	c.State = state
}
