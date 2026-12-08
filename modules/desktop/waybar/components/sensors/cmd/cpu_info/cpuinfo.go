package main

import (
	"bufio"
	"os"
	"runtime"
	"strings"

	"sensors/internal/sysfs"
)

// Identity describes static properties of the processor.
type Identity struct {
	Name         string
	Vendor       string
	Architecture string
	Sockets      int
	Cores        int
	Threads      int
	CacheKB      int
}

// readIdentity gathers static processor information from /proc/cpuinfo.
// Fields that are missing on a given architecture are left at their zero value.
func readIdentity() Identity {
	id := Identity{Architecture: runtime.GOARCH}

	f, err := os.Open("/proc/cpuinfo")
	if err != nil {
		id.Threads = runtime.NumCPU()
		return id
	}
	defer f.Close()

	physicalIDs := map[string]struct{}{}
	// Unique "physical id:core id" pairs give the physical core count.
	coreKeys := map[string]struct{}{}
	var physID, coreID string

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		key, value, ok := splitCPUInfoLine(scanner.Text())
		if !ok {
			continue
		}
		switch key {
		case "model name", "Model", "cpu model":
			id.Name = sysfs.FirstNonEmpty(id.Name, value)
		case "vendor_id":
			id.Vendor = sysfs.FirstNonEmpty(id.Vendor, value)
		case "cache size":
			if id.CacheKB == 0 {
				id.CacheKB = sysfs.ParseSizeKB(value)
			}
		case "processor":
			id.Threads++
		case "physical id":
			physID = value
			physicalIDs[value] = struct{}{}
		case "core id":
			coreID = value
			coreKeys[physID+":"+coreID] = struct{}{}
		}
	}

	id.Sockets = len(physicalIDs)
	id.Cores = len(coreKeys)
	applyIdentityFallbacks(&id)
	return id
}

// splitCPUInfoLine splits a "key : value" line from /proc/cpuinfo.
func splitCPUInfoLine(line string) (key, value string, ok bool) {
	i := strings.Index(line, ":")
	if i < 0 {
		return "", "", false
	}
	return strings.TrimSpace(line[:i]), strings.TrimSpace(line[i+1:]), true
}

// applyIdentityFallbacks fills values that /proc/cpuinfo does not expose,
// which is common on virtual machines and ARM boards.
func applyIdentityFallbacks(id *Identity) {
	if id.Threads == 0 {
		id.Threads = runtime.NumCPU()
	}
	if id.Cores == 0 {
		id.Cores = id.Threads
	}
	if id.Sockets == 0 {
		id.Sockets = 1
	}
	if id.Name == "" {
		id.Name = "Unknown CPU"
	}
}
