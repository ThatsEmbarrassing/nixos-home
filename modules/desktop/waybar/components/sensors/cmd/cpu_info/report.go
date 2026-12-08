package main

import (
	"fmt"

	"sensors/internal/report"
)

// Report is the top-level object printed to stdout.
//
// The embedded report.Contract carries the fields Waybar's "custom" module
// expects when return-type is "json"; the remaining fields are for humans and
// tooltips.
type Report struct {
	report.Contract

	Name         string      `json:"name"`
	Vendor       string      `json:"vendor"`
	Architecture string      `json:"architecture"`
	Sockets      int         `json:"sockets"`
	Cores        int         `json:"cores"`
	Threads      int         `json:"threads"`
	CacheKB      int         `json:"cache_kb"`
	Frequency    Frequency   `json:"frequency"`
	Load         Load        `json:"load"`
	Temperature  Temperature `json:"temperature"`
	UptimeSec    float64     `json:"uptime_sec"`
	PerThread    []Thread    `json:"per_thread,omitempty"`
}

// Frequency is the current core clock, in MHz where not noted otherwise.
type Frequency struct {
	CurrentMHz float64   `json:"current_mhz"`
	MinMHz     float64   `json:"min_mhz"`
	MaxMHz     float64   `json:"max_mhz"`
	Governor   string    `json:"governor,omitempty"`
	Driver     string    `json:"driver,omitempty"`
	PerCoreMHz []float64 `json:"per_core_mhz,omitempty"`
}

// Load is derived from two /proc/stat samples.
type Load struct {
	UsagePercent  float64 `json:"usage_percent"`
	UserPercent   float64 `json:"user_percent"`
	SystemPercent float64 `json:"system_percent"`
	IdlePercent   float64 `json:"idle_percent"`
	IOWaitPercent float64 `json:"iowait_percent"`
	LoadAvg1      float64 `json:"load_avg_1"`
	LoadAvg5      float64 `json:"load_avg_5"`
	LoadAvg15     float64 `json:"load_avg_15"`
}

// Temperature aggregates the CPU-attached hwmon sensors.
type Temperature struct {
	MaxC    float64      `json:"max_c"`
	CritC   float64      `json:"crit_c,omitempty"`
	Sensors []SensorTemp `json:"sensors,omitempty"`
}

// SensorTemp describes one hwmon thermal input.
type SensorTemp struct {
	Chip  string  `json:"chip"`
	Label string  `json:"label,omitempty"`
	TempC float64 `json:"temp_c"`
	CritC float64 `json:"crit_c,omitempty"`
}

// Thread holds per-CPU usage and clock.
type Thread struct {
	ID       int     `json:"id"`
	UsagePct float64 `json:"usage_percent"`
	MHz      float64 `json:"mhz,omitempty"`
}

// formatText renders the Waybar label, e.g. "12% 3.40GHz 51°C".
func formatText(r *Report) string {
	s := fmt.Sprintf("%.0f%%", r.Load.UsagePercent)
	if r.Frequency.CurrentMHz > 0 {
		s += fmt.Sprintf(" %.2fGHz", r.Frequency.CurrentMHz/1000)
	}
	if r.Temperature.MaxC > 0 {
		s += fmt.Sprintf(" %.0f°C", r.Temperature.MaxC)
	}
	return s
}
