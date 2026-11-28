package services

import (
	"sync"
	"time"
)

var (
	cpuSampleMu   sync.Mutex
	cpuLastIdle   uint64
	cpuLastTotal  uint64
	cpuLastSample time.Time
)

// sampleHostCPU 返回自上次采样以来的主机 CPU 使用率；首次采样返回 0。
func sampleHostCPU() (used float64, sys float64, free float64) {
	cpuSampleMu.Lock()
	defer cpuSampleMu.Unlock()

	idle, total, err := readHostCPUTimes()
	if err != nil {
		return 0, 0, 100
	}
	now := time.Now()
	if cpuLastTotal == 0 || now.Sub(cpuLastSample) < 200*time.Millisecond {
		cpuLastIdle, cpuLastTotal, cpuLastSample = idle, total, now
		return 0, 0, 100
	}
	deltaTotal := total - cpuLastTotal
	deltaIdle := idle - cpuLastIdle
	cpuLastIdle, cpuLastTotal, cpuLastSample = idle, total, now
	if deltaTotal == 0 {
		return 0, 0, 100
	}
	used = float64(deltaTotal-deltaIdle) / float64(deltaTotal) * 100
	if used < 0 {
		used = 0
	}
	if used > 100 {
		used = 100
	}
	return round2(used), round2(used * 0.3), round2(100 - used)
}
