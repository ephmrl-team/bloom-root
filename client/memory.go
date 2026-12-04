package client

import (
	"encoding/json"
	"runtime"
)

type MemoryUsage struct {
	HeapAlloc uint64 `json:"heapAlloc"`
	HeapSys   uint64 `json:"heapSys"`
	Sys       uint64 `json:"sys"`
}

func (c *BloomClient) MemoryUsageJSON() ([]byte, error) {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return json.Marshal(MemoryUsage{
		HeapAlloc: stats.HeapAlloc,
		HeapSys:   stats.HeapSys,
		Sys:       stats.Sys,
	})
}
