package client

import (
	"encoding/json"
	"runtime"
	"runtime/debug"
)

type memoryUsage struct {
	HeapAlloc    uint64 `json:"heapAlloc"`
	HeapInuse    uint64 `json:"heapInuse"`
	HeapIdle     uint64 `json:"heapIdle"`
	HeapReleased uint64 `json:"heapReleased"`
	HeapSys      uint64 `json:"heapSys"`
	StackInuse   uint64 `json:"stackInuse"`
	StackSys     uint64 `json:"stackSys"`
	MSpanInuse   uint64 `json:"mspanInuse"`
	MCacheInuse  uint64 `json:"mcacheInuse"`
	BuckHashSys  uint64 `json:"buckHashSys"`
	GCSys        uint64 `json:"gcSys"`
	OtherSys     uint64 `json:"otherSys"`
	Sys          uint64 `json:"sys"`
}

func (c *BloomClient) FreeMemory() {
	debug.FreeOSMemory()
}

func (c *BloomClient) MemoryUsageJSON() ([]byte, error) {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return json.Marshal(memoryUsage{
		HeapAlloc:    stats.HeapAlloc,
		HeapInuse:    stats.HeapInuse,
		HeapIdle:     stats.HeapIdle,
		HeapReleased: stats.HeapReleased,
		HeapSys:      stats.HeapSys,
		StackInuse:   stats.StackInuse,
		StackSys:     stats.StackSys,
		MSpanInuse:   stats.MSpanInuse,
		MCacheInuse:  stats.MCacheInuse,
		BuckHashSys:  stats.BuckHashSys,
		GCSys:        stats.GCSys,
		OtherSys:     stats.OtherSys,
		Sys:          stats.Sys,
	})
}
