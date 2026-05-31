# Benchmark Results

## Environment

- Docker Desktop
- Windows 11
- Go 1.26
- 4 worker goroutines
- nsjail-supervised execution
- Docker resource limits enabled

---

## Metrics Collected

- Execution latency
- Queue throughput
- Concurrent job handling
- Infinite loop timeout handling
- Output limiting behavior

## Concurrent Submission Stress Test

### Scenario
Executed 25 simultaneous Python judge submissions using PowerShell background jobs against the async execution API.

### Runtime Configuration
- 4 worker goroutines
- Docker sandbox isolation
- nsjail-supervised execution
- Queue-based asynchronous job processing

### Observation
All requests were accepted successfully and queued without API failures. Worker pool processed jobs concurrently while maintaining stable execution behavior under load.

### Result
- No server crashes observed
- No deadlocks observed
- Queue buffering worked correctly
- Worker concurrency distributed execution successfully
- Async polling architecture remained responsive during stress load

## Live Observability Dashboard

### Features
- Real-time infrastructure metrics
- Queue visibility
- Worker activity monitoring
- Execution timing telemetry
- Live auto-refreshing operational dashboard

### Metrics Exposed
- Total jobs
- Completed jobs
- Failed jobs
- Active workers
- Queue size
- Average execution time

### Result
Successfully visualized live infrastructure activity during concurrent stress testing and async job execution.