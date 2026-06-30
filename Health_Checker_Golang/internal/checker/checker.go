package checker

import (
	"context"
	"healtCli/internal/model"
	"net/http"
	"time"
)

// checkUrl checks whether a service/website is working or not
func checkUrl(ctx context.Context, url string) model.Result {

	// Store request start time
	// Used to calculate response latency
	start := time.Now()

	// Create HTTP GET request with context
	// Context helps in timeout/cancellation handling
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)

	// HTTP client used to send request
	client := &http.Client{}

	// Send request to target URL
	resp, err := client.Do(req)

	// Calculate total response time
	latency := time.Since(start)

	// If request failed -> service is DOWN
	if err != nil {
		return model.Result{
			URL:     url,
			Status:  "DOWN",
			Latency: latency,
			Error:   err.Error(),
			Checked: time.Now(),
		}
	}

	// Close response body after function completes
	// Prevents memory/resource leaks
	defer resp.Body.Close()

	// Default status is UP
	status := "UP"

	// If server returns error status code
	// Example: 404, 500, 503 etc.
	if resp.StatusCode >= 400 {
		status = "DEGRADED"
	}

	// Return final health check result
	return model.Result{
		URL:     url,
		Status:  status,
		Latency: latency,
		Checked: time.Now(),
	}
}