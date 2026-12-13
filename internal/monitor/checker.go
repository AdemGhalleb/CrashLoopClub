package monitor

import (
	"net/http"
	"time"
)

type CheckResult struct {
	StatusCode     int
	ResponseTimeMs int64
	IsUp           bool
	Error          string
}

func errorResult(err error, responseTime int64) CheckResult {
	return CheckResult{
		StatusCode:     0,
		ResponseTimeMs: responseTime,
		IsUp:           false,
		Error:          err.Error(),
	}
}

func CheckURL(url string) CheckResult {
	client := http.Client{
		Timeout: 5 * time.Second,
	}
	start := time.Now()
	resp, err := client.Get(url)
	responseTime := time.Since(start).Milliseconds()
	if err != nil {
		return errorResult(err, responseTime)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		return CheckResult{
			StatusCode:     resp.StatusCode,
			ResponseTimeMs: responseTime,
			IsUp:           true,
			Error:          "",
		}
	}

	return CheckResult{
		StatusCode:     resp.StatusCode,
		ResponseTimeMs: responseTime,
		IsUp:           false,
		Error:          http.StatusText(resp.StatusCode),
	}
}
