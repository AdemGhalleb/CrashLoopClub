package monitor

import "sync"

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
