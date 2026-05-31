# goboxd Architecture

## Overview

goboxd is a secure asynchronous online judge infrastructure for executing untrusted user code inside isolated sandbox environments.

The system combines:

- Go worker-pool concurrency
- Queue-based async execution
- Docker sandbox isolation
- nsjail execution supervision
- Runtime telemetry
- Live observability dashboard
- Multi-language runtime support

---

# High-Level Architecture

```text
Client
   ↓
HTTP API
   ↓
Async Job Queue
   ↓
Worker Pool
   ↓
Docker Sandbox
   ↓
nsjail Supervision
   ↓
Language Runtime
   ↓
Testcase Judge Engine
   ↓
Result Store
   ↓
Metrics + Dashboard