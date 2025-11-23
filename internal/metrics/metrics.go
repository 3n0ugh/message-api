package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	MessagesProcessedTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "message_processed_total",
			Help: "Total number of messages processed",
		},
		[]string{"status"},
	)

	MessagesSentTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "message_sent_total",
			Help: "Total number of messages successfully sent",
		},
	)

	MessagesFailedTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "message_failed_total",
			Help: "Total number of messages that failed to send",
		},
	)

	BatchProcessingDuration = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "batch_processing_duration_seconds",
			Help:    "Duration of batch processing in seconds",
			Buckets: prometheus.DefBuckets,
		},
	)

	WebhookRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "webhook_request_duration_seconds",
			Help:    "Duration of webhook requests in seconds",
			Buckets: []float64{0.1, 0.5, 1, 2, 5, 10},
		},
		[]string{"status"},
	)

	WebhookRequestTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "webhook_request_total",
			Help: "Total number of webhook requests",
		},
		[]string{"status"},
	)

	RedisOperationDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "redis_operation_duration_seconds",
			Help:    "Duration of Redis operations in seconds",
			Buckets: []float64{0.001, 0.005, 0.01, 0.05, 0.1},
		},
		[]string{"operation"},
	)

	RedisOperationTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "redis_operation_total",
			Help: "Total number of Redis operations",
		},
		[]string{"operation", "status"},
	)

	StuckMessagesRecovered = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "stuck_messages_recovered_total",
			Help: "Total number of stuck messages recovered",
		},
	)

	CacheHitTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "cache_hit_total",
			Help: "Total number of cache hits",
		},
	)

	CacheMissTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "cache_miss_total",
			Help: "Total number of cache misses",
		},
	)

	HTTPRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests in seconds",
			Buckets: []float64{0.01, 0.05, 0.1, 0.5, 1, 2, 5},
		},
		[]string{"method", "path", "status"},
	)

	HTTPRequestTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_request_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	SchedulerRunning = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "scheduler_running",
			Help: "Whether the scheduler is currently running (1) or stopped (0)",
		},
	)
)
