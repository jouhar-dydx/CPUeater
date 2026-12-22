package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// readLimit returns the CPU limit of a group in CPUs, such as 0.2 or 2.
// It returns 0 when the group has no limit.
func readLimit(group string) (float64, error) {
	data, err := os.ReadFile(filepath.Join(group, "cpu.max"))
	if os.IsNotExist(err) {
		return 0, nil // CPU limits aren't switched on for this group
	}
	if err != nil {
		return 0, err
	}

	// The file holds "quota period", such as "20000 100000".
	fields := strings.Fields(string(data))
	if len(fields) != 2 {
		return 0, fmt.Errorf("cpu.max: want 2 values, got %q", data)
	}
	if fields[0] == "max" {
		return 0, nil
	}

	quota, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0, err
	}
	period, err := strconv.ParseFloat(fields[1], 64)
	if err != nil {
		return 0, err
	}
	return quota / period, nil
}
