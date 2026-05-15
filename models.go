package main

import "time"

type LogEntry struct {
	Timestamp  time.Time
	Method     string
	Path       string
	StatusCode int
	Duration   int
	IP         string
}