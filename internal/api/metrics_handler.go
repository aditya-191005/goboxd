package api

import (
	"net/http"

	"github.com/aditya-191005/goboxd/internal/metrics"
)

func MetricsHandler(ctx *AppContext) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		avgExecution := int64(0)

		completed := metrics.CompletedJobs
		if completed > 0 {
			avgExecution = metrics.TotalExecutionTime / completed
		}

		WriteJSON(w, http.StatusOK, map[string]any{
			"jobs_total":        metrics.TotalJobs,
			"jobs_completed":   metrics.CompletedJobs,
			"jobs_failed":      metrics.FailedJobs,
			"active_workers":   metrics.ActiveWorkers,
			"queue_size":       len(ctx.Queue.Jobs),
			"avg_execution_ms": avgExecution,
		})
	}
}