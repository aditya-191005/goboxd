package metrics

import "sync/atomic"

var TotalJobs int64
var CompletedJobs int64
var FailedJobs int64
var ActiveWorkers int64
var TotalExecutionTime int64

func IncrementTotalJobs() {
	atomic.AddInt64(&TotalJobs, 1)
}

func IncrementCompletedJobs() {
	atomic.AddInt64(&CompletedJobs, 1)
}

func IncrementFailedJobs() {
	atomic.AddInt64(&FailedJobs, 1)
}

func IncrementActiveWorkers() {
	atomic.AddInt64(&ActiveWorkers, 1)
}

func DecrementActiveWorkers() {
	atomic.AddInt64(&ActiveWorkers, -1)
}

func AddExecutionTime(ms int64) {
	atomic.AddInt64(&TotalExecutionTime, ms)
}