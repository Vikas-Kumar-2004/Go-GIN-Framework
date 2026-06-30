package tui

import (
	"healtCli/internal/model"

	tea "github.com/charmbracelet/bubbletea"
)

// waitResult waits for new monitoring result from channel
// Bubble Tea uses Cmd to handle async operations
func waitResult(ch chan model.Result) tea.Cmd {

	return func() tea.Msg {

		// Block until new result arrives from checker
		return <-ch
	}
}

// Init runs when Bubble Tea program starts
func (d dashboard) Init() tea.Cmd {

	// Start listening for first incoming result
	return waitResult(d.stream)
}

// Update handles all incoming messages/events
// This is the core event handler of Bubble Tea
func (d dashboard) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {

	// Handle incoming health check result
	case model.Result:

		// Store latest result for service
		d.results[msg.URL] = msg

		// If service history does not exist yet
		if _, ok := d.history[msg.URL]; !ok {

			// Create latency history array
			d.history[msg.URL] = []float64{}

			// Auto-select first detected service
			if d.selected == "" {
				d.selected = msg.URL
			}
		}

		// Store latency in milliseconds
		d.history[msg.URL] = append(
			d.history[msg.URL],
			float64(msg.Latency.Milliseconds()),
		)

		// Keep only last 30 latency records
		// Prevents memory growth
		if len(d.history[msg.URL]) > 30 {
			d.history[msg.URL] = d.history[msg.URL][1:]
		}

		// Continue waiting for next result
		return d, waitResult(d.stream)

	// Handle keyboard input
	case tea.KeyMsg:

		// Convert map keys into slice
		// Used for navigation between services
		keys := make([]string, 0, len(d.results))

		for k := range d.results {
			keys = append(keys, k)
		}

		switch msg.String() {

		// Press q to quit application
		case "q":
			return d, tea.Quit

		// Move selection upward
		case "up":
			d.selected = prevKey(keys, d.selected)

		// Move selection downward
		case "down":
			d.selected = nextKey(keys, d.selected)
		}
	}

	return d, nil
}

// nextKey returns next service in list
// Used for DOWN arrow navigation
func nextKey(keys []string, current string) string {

	for i, k := range keys {

		if k == current {

			// Circular navigation
			// Last item -> first item
			return keys[(i+1)%len(keys)]
		}
	}

	return current
}

// prevKey returns previous service in list
// Used for UP arrow navigation
func prevKey(keys []string, current string) string {

	for i, k := range keys {

		if k == current {

			// If already at first item,
			// move to last item
			if i == 0 {
				return keys[len(keys)-1]
			}

			return keys[i-1]
		}
	}

	return current
}