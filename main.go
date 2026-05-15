package main

import (
	"bufio"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func processExisting(filename string, stats *Stats, cfg Config) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		entry, err := parseLine(scanner.Text())
		if err != nil {
			continue
		}
		if cfg.ErrorsOnly && entry.StatusCode < 400 {
			continue
		}
		updateStats(stats, entry)
	}
}

func updateStats(stats *Stats, entry LogEntry) {
	stats.TotalRequests++
	stats.TopPaths[entry.Path]++
	stats.RecentRequests = append(stats.RecentRequests, entry.Timestamp)
	stats.RecentDurations = append(stats.RecentDurations, entry.Duration)

	if entry.StatusCode >= 400 {
		stats.TotalErrors++
		stats.TopErrors[entry.StatusCode]++
		stats.RecentErrors = append(stats.RecentErrors, entry.Timestamp)
	}
}

func main() {
	cfg := parseConfig()

	stats := NewStats()

	processExisting(cfg.Filename, &stats, cfg)

	initialModel := InitialModel(stats, cfg)
	if stats.TotalErrors >= cfg.AlertThreshold {
		initialModel.alertTriggered = true
	}
	p := tea.NewProgram(initialModel)

	lines := make(chan string)

	go Tail(cfg.Filename, lines)

	go func() {
		for line := range lines {
			entry, err := parseLine(line)
			if err != nil {
				continue
			}
			p.Send(NewEntryMsg{Entry: entry, Config: cfg})
		}
	}()

	if _, err := p.Run(); err != nil {
		fmt.Println("Error running dashboard:", err)
		os.Exit(1)
	}
}