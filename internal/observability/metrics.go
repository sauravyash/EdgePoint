package observability

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	RunTransitions = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "edgepoint_run_transitions_total",
			Help: "Run status transitions by destination status",
		},
		[]string{"status"},
	)
	TargetTransitions = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "edgepoint_run_target_transitions_total",
			Help: "Run target status transitions by destination status",
		},
		[]string{"status"},
	)
	ProvisioningLatency = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "edgepoint_provisioning_latency_seconds",
			Help:    "Time from target creation until awaiting_agent",
			Buckets: prometheus.ExponentialBuckets(0.01, 2, 16),
		},
	)
	ActiveExecutions = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "edgepoint_active_executions",
			Help: "Executions in pending, awaiting_agent, running, or teardown",
		},
	)
	ArtifactUploads = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "edgepoint_artifact_uploads_total",
			Help: "Artifact metadata records created",
		},
	)
	RunsByStatus = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "edgepoint_runs_by_status",
			Help: "Number of runs grouped by status (refreshed periodically)",
		},
		[]string{"status"},
	)
)
