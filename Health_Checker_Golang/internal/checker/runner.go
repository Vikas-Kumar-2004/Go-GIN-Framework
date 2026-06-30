package checker

import (
	"context"
	"healtCli/internal/model"
	"sync"
	"time"
)

// runChecks runs health checks for all URLs concurrently
func runChecks(urls []string, out chan<- model.Result) {

	// WaitGroup waits for all goroutines to finish
	var wg sync.WaitGroup

	// Loop through all URLs/services
	for _, url := range urls {

		// Increase WaitGroup counter for each goroutine
		wg.Add(1)

		// Run each health check in separate goroutine
		// so all URLs are checked in parallel
		go func(u string) {

			// Mark goroutine as completed when function exits
			defer wg.Done()

			// Create context with timeout
			// If request takes more than 2 seconds,
			// it will automatically cancel
			ctx, cancel := context.WithTimeout(
				context.Background(),
				2*time.Second,
			)

			// Release context resources after request completes
			defer cancel()

			// Run health check and send result to output channel
			out <- checkUrl(ctx, u)

		}(url)
	}

	// Wait until all goroutines complete execution
	wg.Wait()
}