## 2026-05-24 · Designing worker queue architecture

### Prompt
Asked AI how to design a scalable concurrent job execution system for the sandbox service that would avoid spawning unlimited goroutines under load.

### Response summary
Suggested using a bounded worker pool with a buffered channel queue. Recommended separating request validation from execution and using workers to asynchronously process queued jobs.

### What we used / didn't use
Used the bounded queue and worker pool design because it aligns with the hackathon requirement for queued concurrency under sustained load. Did not use unbounded goroutine execution because it could cause memory spikes and unstable behavior under heavy traffic.

## 2026-05-24 · Refactoring request models to avoid import cycles

### Prompt
Asked AI how to resolve an import cycle between the API and validation packages in Go.

### Response summary
Suggested moving shared request models into a separate models package so both API handlers and validation logic could depend on it without circular imports.

### What we used / didn't use
Used the dedicated models package approach because it creates cleaner package boundaries and follows Go architectural best practices.