package main

import (
	"path/filepath"
	"sort"
	"strings"

	"sensors/internal/sysfs"
)

const hwmonGlob = "/sys/class/hwmon/hwmon*"

// cpuChips lists the hwmon driver names that expose processor temperatures.
var cpuChips = map[string]struct{}{
	"coretemp":    {}, // Intel
	"k10temp":     {}, // AMD
	"zenpower":    {}, // AMD, out-of-tree driver
	"cpu_thermal": {}, // ARM SoCs
}

// readTemperature collects every CPU-related hwmon sensor and reports the
// hottest one. All values are in degrees Celsius.
func readTemperature() Temperature {
	var temp Temperature

	chips, _ := filepath.Glob(hwmonGlob)
	for _, dir := range chips {
		name, ok := sysfs.ReadString(filepath.Join(dir, "name"))
		if !ok {
			continue
		}
		if _, isCPU := cpuChips[name]; !isCPU {
			continue
		}
		temp.Sensors = append(temp.Sensors, readChipSensors(dir, name)...)
	}

	for _, s := range temp.Sensors {
		if s.TempC > temp.MaxC {
			temp.MaxC = s.TempC
		}
		if s.CritC > temp.CritC {
			temp.CritC = s.CritC
		}
	}
	return temp
}

// readChipSensors reads every tempN_input of one hwmon device.
func readChipSensors(dir, chip string) []SensorTemp {
	inputs, _ := filepath.Glob(filepath.Join(dir, "temp*_input"))
	sort.Strings(inputs)

	sensors := make([]SensorTemp, 0, len(inputs))
	for _, input := range inputs {
		milli, ok := sysfs.ReadFloat(input)
		if !ok {
			continue
		}
		// Strip "_input" to get the prefix shared with _label and _crit.
		prefix := strings.TrimSuffix(input, "_input")

		sensor := SensorTemp{
			Chip:  chip,
			TempC: sysfs.RoundTo(milli/1000, 1),
		}
		sensor.Label, _ = sysfs.ReadString(prefix + "_label")
		if crit, ok := sysfs.ReadFloat(prefix + "_crit"); ok {
			sensor.CritC = sysfs.RoundTo(crit/1000, 1)
		}
		sensors = append(sensors, sensor)
	}
	return sensors
}
