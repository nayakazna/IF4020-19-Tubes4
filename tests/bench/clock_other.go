//go:build !windows

package main

import "time"

const clockName = "time.Now/time.Since (jam monotonik Go)"

type instant = time.Time

func now() instant { return time.Now() }

func since(start instant) time.Duration { return time.Since(start) }

func clockResolution() time.Duration { return time.Nanosecond }
