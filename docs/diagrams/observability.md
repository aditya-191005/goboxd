# Observability Pipeline

```text
┌────────────────────┐
│   Worker Pool      │
└─────────┬──────────┘
          │
          ▼
┌────────────────────┐
│ Atomic Metrics     │
│ Counters           │
└─────────┬──────────┘
          │
          ▼
┌────────────────────┐
│ Runtime Telemetry  │
│ - jobs total       │
│ - failures         │
│ - queue size       │
│ - worker activity  │
│ - avg execution    │
└─────────┬──────────┘
          │
          ▼
┌────────────────────┐
│   GET /metrics     │
└─────────┬──────────┘
          │
          ▼
┌────────────────────┐
│ Live Dashboard     │
│ dashboard.html     │
└────────────────────┘
```