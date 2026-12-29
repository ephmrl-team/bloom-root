package core

import (
	"runtime"
	"runtime/debug"

	"github.com/ephmrl-team/bloom-root/protocol"
)

func FreeMemory() {
	debug.FreeOSMemory()
}

func (r *Runtime) FreeMemory() {
	FreeMemory()
}

func MemoryUsage() ([]byte, error) {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return protocol.Marshal(&protocol.MemoryUsage{
		HeapAlloc:    stats.HeapAlloc,
		HeapInuse:    stats.HeapInuse,
		HeapIdle:     stats.HeapIdle,
		HeapReleased: stats.HeapReleased,
		HeapSys:      stats.HeapSys,
		StackInuse:   stats.StackInuse,
		StackSys:     stats.StackSys,
		MspanInuse:   stats.MSpanInuse,
		McacheInuse:  stats.MCacheInuse,
		BuckHashSys:  stats.BuckHashSys,
		GcSys:        stats.GCSys,
		OtherSys:     stats.OtherSys,
		Sys:          stats.Sys,
	})
}
