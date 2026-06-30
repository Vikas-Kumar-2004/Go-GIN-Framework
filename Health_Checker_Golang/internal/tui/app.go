package tui

import (
	"healtCli/internal/model"

	tea "github.com/charmbracelet/bubbletea"
)

// App represents the Terminal UI application
type App struct {

	// Stream channel receives live health check results
	stream chan model.Result
}

// New creates and returns a new TUI app instance
func New(stream chan model.Result) *App {
	return &App{
		stream: stream,
	}
}

// Run starts the Bubble Tea terminal application
func (a *App) Run() {

	// Initialize dashboard model
	m := dashboard{

		// Stores latest result for each URL
		results: make(map[string]model.Result),

		// Stores latency history for charts/graphs
		history: make(map[string][]float64),

		// Incoming live monitoring data stream
		stream: a.stream,
	}

	// Create Bubble Tea program
	p := tea.NewProgram(m)

	// Start TUI event loop
	// This keeps UI running and listening for updates
	p.Run()
}