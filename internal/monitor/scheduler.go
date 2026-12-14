package monitor

import (
	"fmt"
	"time"
)

func StartScheduler(urls []string) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		results := CheckURLs(urls)
		fmt.Println("URL Check Results:")
		for i, result := range results {
			fmt.Printf(
				"%s | Status: %d | Response: %dms | Available: %t | Error: %s\n",
				urls[i],
				result.StatusCode,
				result.ResponseTimeMs,
				result.IsUp,
				result.Error,
			)
		}
	}
}
