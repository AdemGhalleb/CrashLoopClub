package monitor

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"sync"
)

func CheckURLs(urls []string) []CheckResult {
	results := make([]CheckResult, len(urls))

	var wg sync.WaitGroup

	sem := make(chan struct{}, 10)
	for i, url := range urls {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, url string) {
			defer wg.Done()
			defer func() { <-sem }()
			results[i] = CheckURL(url)

		}(i, url)
	}
	wg.Wait()

	return results
}
func RunOnce(ctx context.Context, db *sql.DB) error {
	targets, err := GetEnabledTargets(ctx, db)
	if err != nil {
		return fmt.Errorf("failed to retrieve enabled targets: %w", err)
	}

	log.Printf("Found %d enabled targets", len(targets))
	if len(targets) == 0 {
		log.Println("No enabled targets found")
		return nil
	}
	urls := make([]string, len(targets))

	// Populate urls
	for i, target := range targets {
		urls[i] = target.URL
	}

	results := CheckURLs(urls)
	for i, result := range results {
		err := SaveCheckResult(ctx, db, targets[i].ID, result)
		if err != nil {
			log.Printf("Failed to save check result for target %d: %v", targets[i].ID, err)
			continue
		}
		log.Printf("Saved check result for target %d: %+v", targets[i].ID, result)
	}
	return nil
}
