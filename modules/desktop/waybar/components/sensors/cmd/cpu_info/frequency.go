package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"sensors/internal/sysfs"
)

const cpuSysfsGlob = "/sys/devices/system/cpu/cpu[0-9]*"

// readFrequency collects current, minimum and maximum clocks from cpufreq.
// The current value is the mean over all cores that report one.
func readFrequency() Frequency {
	var freq Frequency

	for _, dir := range cpuDirs() {
		khz, ok := sysfs.ReadFloat(filepath.Join(dir, "cpufreq", "scaling_cur_freq"))
		if !ok {
			continue
		}
		freq.PerCoreMHz = append(freq.PerCoreMHz, sysfs.RoundTo(khz/1000, 0))
	}
	freq.CurrentMHz = sysfs.RoundTo(mean(freq.PerCoreMHz), 0)

	policy := "/sys/devices/system/cpu/cpu0/cpufreq"
	if v, ok := sysfs.ReadFloat(filepath.Join(policy, "cpuinfo_min_freq")); ok {
		freq.MinMHz = sysfs.RoundTo(v/1000, 0)
	}
	if v, ok := sysfs.ReadFloat(filepath.Join(policy, "cpuinfo_max_freq")); ok {
		freq.MaxMHz = sysfs.RoundTo(v/1000, 0)
	}
	freq.Governor, _ = sysfs.ReadString(filepath.Join(policy, "scaling_governor"))
	freq.Driver, _ = sysfs.ReadString(filepath.Join(policy, "scaling_driver"))

	if freq.CurrentMHz == 0 {
		freq.CurrentMHz = frequencyFromCPUInfo()
	}
	return freq
}

// cpuDirs lists /sys/devices/system/cpu/cpuN directories ordered by N.
func cpuDirs() []string {
	dirs, _ := filepath.Glob(cpuSysfsGlob)
	sort.Slice(dirs, func(i, j int) bool {
		return cpuIndex(dirs[i]) < cpuIndex(dirs[j])
	})
	return dirs
}

// cpuIndex extracts N from a path ending in "cpuN".
func cpuIndex(dir string) int {
	var n int
	fmt.Sscanf(filepath.Base(dir), "cpu%d", &n)
	return n
}

// frequencyFromCPUInfo is a fallback for systems without cpufreq, such as
// many virtual machines. It averages the "cpu MHz" lines of /proc/cpuinfo.
func frequencyFromCPUInfo() float64 {
	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return 0
	}
	var values []float64
	for _, line := range strings.Split(string(data), "\n") {
		key, value, ok := splitCPUInfoLine(line)
		if !ok || key != "cpu MHz" {
			continue
		}
		var mhz float64
		if _, err := fmt.Sscanf(value, "%f", &mhz); err == nil {
			values = append(values, mhz)
		}
	}
	return sysfs.RoundTo(mean(values), 0)
}

// mean returns the arithmetic mean of values, or 0 for an empty slice.
func mean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	var sum float64
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}
