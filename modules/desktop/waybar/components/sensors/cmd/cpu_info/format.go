package main

import (
	"fmt"
	"strconv"

	"sensors/internal/report"
)

// renderText builds the Waybar "text" label.
//
// An empty template selects the built-in layout (formatText), which keeps the
// label readable when a metric is unavailable. Any other template is rendered
// literally by the shared placeholder engine.
func renderText(r *Report, format string) string {
	return report.RenderText(format, placeholderValues(r), formatText(r))
}

// placeholderValues maps every supported placeholder to its rendered value.
// Unavailable metrics stay as empty strings, so a template degrades gracefully
// (for example "{freq}" disappears when the clock cannot be read).
func placeholderValues(r *Report) map[string]string {
	v := map[string]string{
		"usage":    "",
		"freq":     "",
		"freq_mhz": "",
		"temp":     "",
		"crit":     "",
		"user":     "",
		"system":   "",
		"idle":     "",
		"iowait":   "",
		"load1":    "",
		"load5":    "",
		"load15":   "",
		"cores":    "",
		"threads":  "",
		"cache":    "",
		"name":     "",
		"vendor":   "",
		"arch":     "",
		"governor": "",
		"driver":   "",
		"uptime":   "",
		"state":    "",
	}

	v["usage"] = fmt.Sprintf("%.0f%%", r.Load.UsagePercent)
	v["user"] = fmt.Sprintf("%.1f%%", r.Load.UserPercent)
	v["system"] = fmt.Sprintf("%.1f%%", r.Load.SystemPercent)
	v["idle"] = fmt.Sprintf("%.1f%%", r.Load.IdlePercent)
	v["iowait"] = fmt.Sprintf("%.1f%%", r.Load.IOWaitPercent)
	v["load1"] = fmt.Sprintf("%.2f", r.Load.LoadAvg1)
	v["load5"] = fmt.Sprintf("%.2f", r.Load.LoadAvg5)
	v["load15"] = fmt.Sprintf("%.2f", r.Load.LoadAvg15)
	v["cores"] = strconv.Itoa(r.Cores)
	v["threads"] = strconv.Itoa(r.Threads)
	v["name"] = r.Name
	v["vendor"] = r.Vendor
	v["arch"] = r.Architecture
	v["governor"] = r.Frequency.Governor
	v["driver"] = r.Frequency.Driver
	v["uptime"] = formatUptime(r.UptimeSec)
	v["state"] = r.State

	if r.Frequency.CurrentMHz > 0 {
		v["freq"] = fmt.Sprintf("%.2fGHz", r.Frequency.CurrentMHz/1000)
		v["freq_mhz"] = fmt.Sprintf("%.0f", r.Frequency.CurrentMHz)
	}
	if r.Temperature.MaxC > 0 {
		v["temp"] = fmt.Sprintf("%.0f°C", r.Temperature.MaxC)
	}
	if r.Temperature.CritC > 0 {
		v["crit"] = fmt.Sprintf("%.0f°C", r.Temperature.CritC)
	}
	if r.CacheKB > 0 {
		v["cache"] = formatKB(r.CacheKB)
	}

	return v
}
