package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	requestsAllowed = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "rateguard_requests_allowed_total",
			Help: "Total number of requests allowed by the rate limiter",
		},
		[]string{"path"},
	)
	requestsRejected = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "rateguard_requests_rejected_total",
			Help: "Total number of requests rejected (rate limited)",
		},
		[]string{"path"},
	)
)

// IncAllowed increments the allowed counter for the given path.
func IncAllowed(path string) {
	requestsAllowed.WithLabelValues(path).Inc()
}

// IncRejected increments the rejected counter for the given path.
func IncRejected(path string) {
	requestsRejected.WithLabelValues(path).Inc()
}
