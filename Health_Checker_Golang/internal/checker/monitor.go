package checker

import (
	"healtCli/internal/model"
	"time"
)

// List of services/websites that we want to monitor continuously
var services = []string{
	"https://www.deliverit.net.in/",
	"https://google.com",
	"https://github.com",
	"https://stackoverflow.com",
}

// Start starts continuous health monitoring for all services
func Start() chan model.Result {

	// Channel used to send health check results to main application
	out := make(chan model.Result)

	// Run monitoring in a separate goroutine
	// so main thread does not get blocked
	go func() {

		// Ticker triggers every 5 seconds
		// Unlike time.Sleep(), ticker is better for continuous periodic tasks
		ticker := time.NewTicker(5 * time.Second)

		// Infinite loop to continuously monitor services
		for {

			// Run health checks for all services
			runChecks(services, out)

			// Wait for next ticker signal before running again
			<-ticker.C
		}
	}()

	// Return output channel so caller can receive results
	return out
}