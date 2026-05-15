package main

import (
	"fmt"
	"sort"
	"time"
)

// Stats holds all metrics logpulse tracks
type Stats struct {
	TotalRequests    int
	TotalErrors      int
	RecentRequests   []time.Time // timestamps of recent requests
	RecentErrors     []time.Time // timestamps of recent errors
	RecentDurations  []int       // response times in ms
	TopPaths         map[string]int
	TopErrors        map[int]int
}

func NewStats() Stats {
	return Stats{
		TopPaths:  make(map[string]int),
		TopErrors: make(map[int]int),
	}
}

// windowDuration is how far back we look for live metrics
const windowDuration = 60 * time.Second

// pruneOld removes entries outside the time window
func pruneOld(times []time.Time) []time.Time {
	cutoff := time.Now().Add(-windowDuration)
	for len(times) > 0 && times[0].Before(cutoff) {
		times = times[1:] // remove the first element
	}
	return times
}

// RequestsPerSec calculates requests in the last 60 seconds
func (s *Stats) RequestsPerSec() float64 {
	s.RecentRequests = pruneOld(s.RecentRequests)
	return float64(len(s.RecentRequests)) / windowDuration.Seconds()
}

// ErrorRate calculates percentage of errors in last 60 seconds
func (s *Stats) ErrorRate() float64 {
	s.RecentRequests = pruneOld(s.RecentRequests)
	s.RecentErrors = pruneOld(s.RecentErrors)

	if len(s.RecentRequests) == 0 {
		return 0
	}
	return float64(len(s.RecentErrors)) / float64(len(s.RecentRequests)) * 100
}

// AvgDuration calculates average response time in last 60 seconds
func (s *Stats) AvgDuration() float64 {
	if len(s.RecentDurations) == 0 {
		return 0
	}
	total := 0
	for _, d := range s.RecentDurations {
		total += d
	}
	return float64(total) / float64(len(s.RecentDurations))
}

// TopNPaths returns the N most hit endpoints sorted by count
type PathCount struct {
	Path  string
	Count int
}

func (s *Stats) TopNPaths(n int) []PathCount {
	var sorted []PathCount
	for path, count := range s.TopPaths {
		sorted = append(sorted, PathCount{path, count})
	}
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Count > sorted[j].Count
	})
	if len(sorted) > n {
		return sorted[:n]
	}
	return sorted
}

// Print displays a clean summary of current stats
func (s *Stats) Print() {
	fmt.Println("\n── Live Stats ─────────────────────────")
	fmt.Printf("Total requests    : %d\n", s.TotalRequests)
	fmt.Printf("Total errors      : %d\n", s.TotalErrors)
	fmt.Printf("Requests/sec      : %.2f\n", s.RequestsPerSec())
	fmt.Printf("Error rate        : %.1f%%\n", s.ErrorRate())
	fmt.Printf("Avg response time : %.0fms\n", s.AvgDuration())

	fmt.Println("\nTop endpoints:")
	for i, p := range s.TopNPaths(5) {
		fmt.Printf("  %d. %-25s %d hits\n", i+1, p.Path, p.Count)
	}

	fmt.Println("\nErrors by status code:")
	for code, count := range s.TopErrors {
		fmt.Printf("  %d  →  %d occurrences\n", code, count)
	}
}