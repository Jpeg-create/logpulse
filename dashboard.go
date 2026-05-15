package main

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// NewEntryMsg is sent to the dashboard every time a new log line arrives
type NewEntryMsg struct {
	Entry  LogEntry
	Config Config
}

// model is the dashboard's brain — holds everything the UI needs to display
type model struct {
	stats          Stats
	lastEntry      LogEntry
	ready          bool
	alertThreshold int
	alertTriggered bool
}

// styles — defined once, reused everywhere
var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			Padding(0, 1)

	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("62")).
			Padding(1, 2).
			Width(50)

	labelStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	valueStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("86")).
			Bold(true)

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true)

	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("99")).
			MarginBottom(1)
)

// InitialModel creates the starting state of the dashboard
func InitialModel(stats Stats, cfg Config) model {
	return model{
		stats:          stats,
		ready:          true,
		alertThreshold: cfg.AlertThreshold,
	}
}

// Init runs once when the dashboard starts
func (m model) Init() tea.Cmd {
	return nil
}

// Update handles incoming messages and updates the model
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	// a new log entry arrived
	case NewEntryMsg:
		// if errors-only flag is set, skip successful requests
		if msg.Config.ErrorsOnly && msg.Entry.StatusCode < 400 {
			return m, nil
		}
		updateStats(&m.stats, msg.Entry)
		m.lastEntry = msg.Entry

		// check if errors have crossed the alert threshold
		if m.stats.TotalErrors >= m.alertThreshold {
			m.alertTriggered = true
		}
		return m, nil

	// keyboard input
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}

	return m, nil
}

// renderBar draws a simple progress bar
func renderBar(value, max float64, width int) string {
	if max == 0 {
		max = 1
	}
	filled := int((value / max) * float64(width))
	if filled > width {
		filled = width
	}
	bar := ""
	for i := 0; i < width; i++ {
		if i < filled {
			bar += "█"
		} else {
			bar += "░"
		}
	}
	return bar
}

// View draws the entire dashboard — called automatically after every Update
func (m model) View() string {
	if !m.ready {
		return "Loading..."
	}

	// Header
	header := titleStyle.Render("⚡ LOGPULSE") + "  " +
		labelStyle.Render("press q to quit")

	// Metrics
	reqPerSec := m.stats.RequestsPerSec()
	errorRate := m.stats.ErrorRate()
	avgDuration := m.stats.AvgDuration()

	metrics := headerStyle.Render("Live Metrics") +
		fmt.Sprintf("\n%s  %s  %s\n",
			labelStyle.Render("Requests/sec "),
			renderBar(reqPerSec, 100, 20),
			valueStyle.Render(fmt.Sprintf("%.1f/s", reqPerSec)),
		) +
		fmt.Sprintf("%s  %s  %s\n",
			labelStyle.Render("Error rate   "),
			renderBar(errorRate, 100, 20),
			errorStyle.Render(fmt.Sprintf("%.1f%%", errorRate)),
		) +
		fmt.Sprintf("%s  %s  %s\n",
			labelStyle.Render("Avg latency  "),
			renderBar(avgDuration, 2000, 20),
			valueStyle.Render(fmt.Sprintf("%.0fms", avgDuration)),
		)

	// Top Endpoints
	endpoints := headerStyle.Render("Top Endpoints") + "\n"
	for i, p := range m.stats.TopNPaths(5) {
		endpoints += fmt.Sprintf("  %s  %-25s  %s\n",
			labelStyle.Render(fmt.Sprintf("%d.", i+1)),
			p.Path,
			valueStyle.Render(fmt.Sprintf("%d hits", p.Count)),
		)
	}

	// Error Breakdown
	errors := headerStyle.Render("Errors by Status Code") + "\n"
	if len(m.stats.TopErrors) == 0 {
		errors += labelStyle.Render("  No errors yet 🎉\n")
	} else {
		for code, count := range m.stats.TopErrors {
			errors += fmt.Sprintf("  %s  →  %s\n",
				errorStyle.Render(fmt.Sprintf("%d", code)),
				valueStyle.Render(fmt.Sprintf("%d occurrences", count)),
			)
		}
	}

	// Totals
	totals := fmt.Sprintf("%s %s    %s %s",
		labelStyle.Render("Total requests:"),
		valueStyle.Render(fmt.Sprintf("%d", m.stats.TotalRequests)),
		labelStyle.Render("Total errors:"),
		errorStyle.Render(fmt.Sprintf("%d", m.stats.TotalErrors)),
	)

	// Last Entry
	lastEntry := labelStyle.Render("Last entry: ") +
		valueStyle.Render(fmt.Sprintf("%s %s → %d (%dms)",
			m.lastEntry.Method,
			m.lastEntry.Path,
			m.lastEntry.StatusCode,
			m.lastEntry.Duration,
		))

	// Assemble everything into one box 
	content := metrics + "\n" +
		endpoints + "\n" +
		errors + "\n" +
		totals + "\n\n" +
		lastEntry

	// Alert Banner 
	alert := ""
	if m.alertTriggered {
		alertStyle := lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("196")).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("196")).
			Padding(0, 2)
		alert = "\n" + alertStyle.Render(
			fmt.Sprintf("⚠️  ALERT: error count has exceeded %d!", m.alertThreshold),
		)
	}

	return "\n" + header + "\n\n" + boxStyle.Render(content) + alert
}