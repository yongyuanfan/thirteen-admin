//go:build linux

package services

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

func readHostCPUTimes() (idle, total uint64, err error) {
	file, err := os.Open("/proc/stat")
	if err != nil {
		return 0, 0, err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	if !scanner.Scan() {
		return 0, 0, os.ErrInvalid
	}
	fields := strings.Fields(scanner.Text())
	if len(fields) < 5 || fields[0] != "cpu" {
		return 0, 0, os.ErrInvalid
	}
	for i, field := range fields[1:] {
		value, parseErr := strconv.ParseUint(field, 10, 64)
		if parseErr != nil {
			continue
		}
		total += value
		// user nice system idle iowait irq softirq steal
		if i == 3 || i == 4 {
			idle += value
		}
	}
	return idle, total, nil
}
