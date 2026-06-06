package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	TasksReceived = promauto.NewCounter(prometheus.CounterOpts{
		Name: "hermes_tasks_received_total",
		Help: "Total number of tasks submitted to the queue.",
	})

	TasksProcessed = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "hermes_tasks_processed_total",
		Help: "Total number of tasks successfully completed by workers.",
	})

	TasksFailed = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "hermes_tasks_failed_total",
		Help: "Total number of tasks that failed during execution.",
	})

	TasksRequeued = promauto.NewCounter(prometheus.CounterOpts{
		Name: "hermes_tasks_requeued_total",
		Help: "Total number of tasks requeued due to lease expiry.",
	})

	QueueLength = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "hermes_queue_length",
		Help: "Current number of tasks in the pending queue.",
	})

	InflightCount = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "hermes_inflight_count",
		Help: "Current number of tasks being processed.",
	})

	ActiveWorkers = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "hermes_active_workers",
		Help: "Number of workers with a live heartbeat.",
	})
)
