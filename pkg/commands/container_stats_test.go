package commands

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCalculateContainerCPUPercentage(t *testing.T) {
	container := &ContainerStats{}
	container.CPUStats.CPUUsage.TotalUsage = 10
	container.CPUStats.SystemCPUUsage = 10
	container.PrecpuStats.CPUUsage.TotalUsage = 5
	container.PrecpuStats.SystemCPUUsage = 2

	assert.EqualValues(t, 62.5, container.CalculateContainerCPUPercentage())
}

func TestDerivedStatsAreAlwaysFinite(t *testing.T) {
	stats := &ContainerStats{}
	assert.EqualValues(t, 0, stats.CalculateContainerCPUPercentage())
	assert.EqualValues(t, 0, stats.CalculateContainerMemoryUsage())

	// No system counter and no memory limit, as reported for Windows containers.
	stats.CPUStats.CPUUsage.TotalUsage = 10
	stats.MemoryStats.Usage = 1024
	assert.EqualValues(t, 0, stats.CalculateContainerCPUPercentage())
	assert.EqualValues(t, 0, stats.CalculateContainerMemoryUsage())

	stats.CPUStats.CPUUsage.TotalUsage = 0
	stats.PrecpuStats.CPUUsage.TotalUsage = 10
	assert.EqualValues(t, 0, stats.CalculateContainerCPUPercentage())
}
