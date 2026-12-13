package main

import (
	"fmt"

	"github.com/AdemGhalleb/ItWorksOnMyCluster/internal/monitor"
)

func main() {
	urls := []string{
		"https://api.github.com",
		"https://httpbin.org/status/500",
		"http://localhost:9999",
	}

	for _, url := range urls {
		result := monitor.CheckURL(url)

		fmt.Printf(
			"URL: %s\nStatus: %d\nResponse time: %d ms\nAvailable: %t\nError: %s\n\n",
			url,
			result.StatusCode,
			result.ResponseTimeMs,
			result.IsUp,
			result.Error,
		)
	}
}
