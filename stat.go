package main

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Rates says what a group did while we watched it.
type Rates struct {
	Used      float64 // CPUs used on average, such as 0.2
	Throttled float64 // percent of periods in which it was frozen
}

// readStat returns the counters in cpu.stat by name.
// They only go up, from the moment the group is created.
func readStat(group string) (map[string]int64, error) {
	data, err := os.ReadFile(filepath.Join(group, "cpu.stat"))
	if err != nil {
		return nil, err
	}

	stat := make(map[string]int64)
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		value, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil {
			return nil, err
		}
		stat[fields[0]] = value
	}
	return stat, nil
}

// measure reads the counters, waits, and reads them again.
func measure(group string, wait time.Duration) (Rates, error) {
	before, err := readStat(group)
	if err != nil {
		return Rates{}, err
	}
	start := time.Now()
	time.Sleep(wait)
	after, err := readStat(group)
	if err != nil {
		return Rates{}, err
	}
	return computeRates(before, after, time.Since(start))
}

// computeRates turns two readings into averages.
func computeRates(before, after map[string]int64, passed time.Duration) (Rates, error) {
	used := after["usage_usec"] - before["usage_usec"]
	periods := after["nr_periods"] - before["nr_periods"]
	throttled := after["nr_throttled"] - before["nr_throttled"]
	if used < 0 || periods < 0 || throttled < 0 {
		return Rates{}, errors.New("the app restarted while we were watching, run it again")
	}

	rates := Rates{Used: float64(used) / float64(passed.Microseconds())}
	if periods > 0 {
		rates.Throttled = 100 * float64(throttled) / float64(periods)
	}
	return rates, nil
}
