package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"sensors/internal/report"
	"sensors/internal/sensor"
)

// Thermal limits: reaching either bound escalates the state regardless of the
// CPU usage, because a hot processor is a problem even when it is idle.
const (
	hotWarningC  = 85.0
	hotCriticalC = 95.0
)

func main() {
	window := flag.Duration("window", 200*time.Millisecond,
		"interval between the two /proc/stat samples used to measure CPU usage")
	pretty := flag.Bool("pretty", false, "indent the JSON output")
	thresholds := sensor.DefaultThresholds
	flag.Float64Var(&thresholds.Idle, "idle", thresholds.Idle,
		"usage percentage below which the state is idle")
	flag.Float64Var(&thresholds.Warning, "warning", thresholds.Warning,
		"usage percentage at which the state becomes warning")
	flag.Float64Var(&thresholds.Critical, "critical", thresholds.Critical,
		"usage percentage at which the state becomes critical")
	format := flag.String("format", "",
		`template for the text field, e.g. "{usage} {freq} {temp}"; empty selects the built-in layout`)
	flag.Parse()

	r := buildReport(*window, thresholds, *format)

	enc := json.NewEncoder(os.Stdout)
	// Keep "Intel(R) Core(TM)" readable instead of \u0028... .
	enc.SetEscapeHTML(false)
	if *pretty {
		enc.SetIndent("", "  ")
	}
	if err := enc.Encode(r); err != nil {
		fmt.Fprintln(os.Stderr, "cpu_info:", err)
		os.Exit(1)
	}
}

// buildReport gathers every metric and derives the Waybar presentation fields.
func buildReport(window time.Duration, thresholds sensor.Thresholds, format string) Report {
	identity := readIdentity()
	frequency := readFrequency()
	load, threads := sampleLoad(window)
	temperature := readTemperature()

	for i := range threads {
		if i < len(frequency.PerCoreMHz) {
			threads[i].MHz = frequency.PerCoreMHz[i]
		}
	}

	r := Report{
		Name:         identity.Name,
		Vendor:       identity.Vendor,
		Architecture: identity.Architecture,
		Sockets:      identity.Sockets,
		Cores:        identity.Cores,
		Threads:      identity.Threads,
		CacheKB:      identity.CacheKB,
		Frequency:    frequency,
		Load:         load,
		Temperature:  temperature,
		UptimeSec:    readUptime(),
		PerThread:    threads,
	}

	// Alt carries the state name so Waybar's "format-icons" object can pick a
	// matching icon; it is not the percentage anymore.
	r.SetState(report.Worst(sensor.Classify(load.UsagePercent, thresholds), thermalState(temperature.MaxC)))
	r.Percentage = load.UsagePercent
	r.Text = renderText(&r, format)
	r.Tooltip = formatTooltip(&r)

	return r
}

// thermalState escalates the state when the CPU is running hot.
func thermalState(maxC float64) string {
	switch {
	case maxC >= hotCriticalC:
		return report.StateCritical
	case maxC >= hotWarningC:
		return report.StateWarning
	default:
		return report.StateIdle
	}
}

// formatTooltip renders the multi-line tooltip shown on hover.
func formatTooltip(r *Report) string {
	var b strings.Builder

	add := func(format string, args ...any) {
		fmt.Fprintf(&b, format+"\n", args...)
	}

	if r.Name != "" {
		add("CPU: %s", r.Name)
	}
	if r.Vendor != "" {
		add("Vendor: %s", r.Vendor)
	}
	add("Cores: %d (%d threads)", r.Cores, r.Threads)
	if r.CacheKB > 0 {
		add("Cache: %s", formatKB(r.CacheKB))
	}
	add("State: %s (%.0f%%)", r.State, r.Load.UsagePercent)

	if r.Frequency.CurrentMHz > 0 {
		line := fmt.Sprintf("Clock: %.2f GHz", r.Frequency.CurrentMHz/1000)
		if r.Frequency.MaxMHz > 0 {
			line += fmt.Sprintf(" of %.2f GHz", r.Frequency.MaxMHz/1000)
		}
		add("%s", line)
	}
	if r.Frequency.Driver != "" {
		governor := r.Frequency.Governor
		if governor == "" {
			governor = "unknown"
		}
		add("Driver: %s (%s)", r.Frequency.Driver, governor)
	}

	add("user %.1f%%  system %.1f%%  idle %.1f%%  iowait %.1f%%",
		r.Load.UserPercent, r.Load.SystemPercent,
		r.Load.IdlePercent, r.Load.IOWaitPercent)
	add("load average: %.2f %.2f %.2f",
		r.Load.LoadAvg1, r.Load.LoadAvg5, r.Load.LoadAvg15)

	if r.Temperature.MaxC > 0 {
		line := fmt.Sprintf("Temperature: %.1f°C", r.Temperature.MaxC)
		if r.Temperature.CritC > 0 {
			line += fmt.Sprintf(" (crit %.0f°C)", r.Temperature.CritC)
		}
		add("%s", line)
	}

	add("Uptime: %s", formatUptime(r.UptimeSec))

	return strings.TrimRight(b.String(), "\n")
}

// formatKB turns a kilobyte count into the largest whole unit that fits.
func formatKB(kb int) string {
	switch {
	case kb >= 1024*1024:
		return fmt.Sprintf("%.1f GB", float64(kb)/(1024*1024))
	case kb >= 1024:
		return fmt.Sprintf("%.1f MB", float64(kb)/1024)
	default:
		return strconv.Itoa(kb) + " KB"
	}
}

// formatUptime renders seconds as "3d 4h 12m".
func formatUptime(sec float64) string {
	total := int(sec)
	days := total / 86400
	hours := total % 86400 / 3600
	minutes := total % 3600 / 60

	var parts []string
	if days > 0 {
		parts = append(parts, fmt.Sprintf("%dd", days))
	}
	if hours > 0 || days > 0 {
		parts = append(parts, fmt.Sprintf("%dh", hours))
	}
	parts = append(parts, fmt.Sprintf("%dm", minutes))
	return strings.Join(parts, " ")
}
