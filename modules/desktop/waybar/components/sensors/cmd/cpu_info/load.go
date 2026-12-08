package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"sensors/internal/sysfs"
)

// statSample holds the tick counters of one /proc/stat snapshot, indexed by
// the logical CPU number. The "cpu" aggregate line lives under cpu -1.
type statSample struct {
	perCPU map[int]statTicks
	total  statTicks
}

// statTicks is a subset of a /proc/stat cpu line: the counters needed to
// compute usage. All values are in USER_HZ ticks (1/100 s by default).
type statTicks struct {
	user, nice, system, idle, iowait, irq, softirq, steal float64
}

// busy is the number of ticks the CPU was doing work.
func (t statTicks) busy() float64 {
	// nice counts as busy, and guest time is already folded into user/nice,
	// so it must not be added a second time.
	return t.user + t.nice + t.system + t.irq + t.softirq + t.steal
}

// totalTicks is the number of ticks accounted for in this sample.
func (t statTicks) totalTicks() float64 {
	return t.busy() + t.idle + t.iowait
}

// readStat parses /proc/stat once.
func readStat() (statSample, error) {
	s := statSample{perCPU: map[int]statTicks{}}

	f, err := os.Open("/proc/stat")
	if err != nil {
		return s, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "cpu") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}

		// "cpu" is the aggregate, "cpu0".."cpuN" are the individual cores.
		id := -1
		if fields[0] != "cpu" {
			if _, err := fmt.Sscanf(fields[0], "cpu%d", &id); err != nil {
				continue
			}
		}

		ticks := statTicks{
			user:    parseTicks(fields, 1),
			nice:    parseTicks(fields, 2),
			system:  parseTicks(fields, 3),
			idle:    parseTicks(fields, 4),
			iowait:  parseTicks(fields, 5),
			irq:     parseTicks(fields, 6),
			softirq: parseTicks(fields, 7),
			steal:   parseTicks(fields, 8),
		}
		if id < 0 {
			s.total = ticks
		} else {
			s.perCPU[id] = ticks
		}
	}
	return s, scanner.Err()
}

// parseTicks reads field i as a tick count, returning 0 when it is absent.
// Older kernels expose fewer columns, so out-of-range indexes are expected.
func parseTicks(fields []string, i int) float64 {
	if i >= len(fields) {
		return 0
	}
	v, ok := sysfs.ReadFloatString(fields[i])
	if !ok {
		return 0
	}
	return v
}

// usageBetween returns the busy percentage of two consecutive samples. When
// the counters did not advance (a very short window on an idle machine) it
// falls back to 0 instead of dividing by zero.
func usageBetween(prev, cur statTicks) float64 {
	deltaTotal := cur.totalTicks() - prev.totalTicks()
	if deltaTotal <= 0 {
		return 0
	}
	deltaBusy := cur.busy() - prev.busy()
	return sysfs.Clamp(deltaBusy/deltaTotal*100, 0, 100)
}

// percentOf returns part/total of the deltas as a percentage.
func percentOf(prev, cur statTicks, pick func(statTicks) float64) float64 {
	deltaTotal := cur.totalTicks() - prev.totalTicks()
	if deltaTotal <= 0 {
		return 0
	}
	delta := pick(cur) - pick(prev)
	return sysfs.Clamp(delta/deltaTotal*100, 0, 100)
}

// sampleLoad takes two /proc/stat snapshots separated by window and turns the
// difference into the Load report plus a per-thread breakdown.
func sampleLoad(window time.Duration) (Load, []Thread) {
	var ld Load

	prev, err := readStat()
	if err != nil {
		return ld, nil
	}
	time.Sleep(window)
	cur, err := readStat()
	if err != nil {
		return ld, nil
	}

	ld.UsagePercent = sysfs.RoundTo(usageBetween(prev.total, cur.total), 1)
	ld.UserPercent = sysfs.RoundTo(percentOf(prev.total, cur.total,
		func(t statTicks) float64 { return t.user }), 1)
	ld.SystemPercent = sysfs.RoundTo(percentOf(prev.total, cur.total,
		func(t statTicks) float64 { return t.system }), 1)
	ld.IdlePercent = sysfs.RoundTo(percentOf(prev.total, cur.total,
		func(t statTicks) float64 { return t.idle }), 1)
	ld.IOWaitPercent = sysfs.RoundTo(percentOf(prev.total, cur.total,
		func(t statTicks) float64 { return t.iowait }), 1)

	ld.LoadAvg1, ld.LoadAvg5, ld.LoadAvg15 = readLoadAvg()

	threads := make([]Thread, 0, len(cur.perCPU))
	for id := 0; id < len(cur.perCPU); id++ {
		p, okPrev := prev.perCPU[id]
		c, okCur := cur.perCPU[id]
		if !okPrev || !okCur {
			continue
		}
		threads = append(threads, Thread{
			ID:       id,
			UsagePct: sysfs.RoundTo(usageBetween(p, c), 1),
		})
	}
	return ld, threads
}

// readLoadAvg parses the three load averages from /proc/loadavg. On failure
// all three are returned as zero.
func readLoadAvg() (one, five, fifteen float64) {
	s, ok := sysfs.ReadString("/proc/loadavg")
	if !ok {
		return 0, 0, 0
	}
	fields := strings.Fields(s)
	if len(fields) < 3 {
		return 0, 0, 0
	}
	one, _ = sysfs.ReadFloatString(fields[0])
	five, _ = sysfs.ReadFloatString(fields[1])
	fifteen, _ = sysfs.ReadFloatString(fields[2])
	return sysfs.RoundTo(one, 2), sysfs.RoundTo(five, 2), sysfs.RoundTo(fifteen, 2)
}

// readUptime returns the system uptime in seconds, or 0 when unavailable.
func readUptime() float64 {
	s, ok := sysfs.ReadString("/proc/uptime")
	if !ok {
		return 0
	}
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return 0
	}
	v, _ := sysfs.ReadFloatString(fields[0])
	return sysfs.RoundTo(v, 0)
}
