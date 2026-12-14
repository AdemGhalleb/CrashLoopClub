package monitor

import "github.com/prometheus/client_golang/prometheus"

var (
	checksTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "crashloop_checks_total",
			Help: "Total number of URL checks performed.",
		},
		[]string{"outcome"},
	)

	checkDuration = prometheus.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "crashloop_check_duration_seconds",
			Help:    "Duration of URL checks in seconds.",
			Buckets: prometheus.DefBuckets,
		},
	)
)

func init() {
	prometheus.MustRegister(checksTotal, checkDuration)
}
