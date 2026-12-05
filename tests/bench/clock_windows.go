package main

import (
	"syscall"
	"time"
	"unsafe"
)

// Go's monotonic clock on Windows ticks in steps of about a millisecond, too
// coarse for a single Add. QueryPerformanceCounter is monotonic as well and
// resolves well under a microsecond.
var (
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	qpc      = kernel32.NewProc("QueryPerformanceCounter")
	qpf      = kernel32.NewProc("QueryPerformanceFrequency")
	qpcFreq  = func() int64 {
		var f int64
		qpf.Call(uintptr(unsafe.Pointer(&f)))
		return f
	}()
)

const clockName = "QueryPerformanceCounter (monotonik)"

type instant int64

func now() instant {
	var c int64
	qpc.Call(uintptr(unsafe.Pointer(&c)))
	return instant(c)
}

func since(start instant) time.Duration {
	ticks := int64(now() - start)
	return time.Duration(ticks/qpcFreq*int64(time.Second) + ticks%qpcFreq*int64(time.Second)/qpcFreq)
}

func clockResolution() time.Duration {
	return time.Duration(int64(time.Second) / qpcFreq)
}
