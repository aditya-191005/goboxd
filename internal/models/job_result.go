package models

type JobStatus string

const (
	JobQueued    JobStatus = "queued"
	JobRunning   JobStatus = "running"
	JobCompleted JobStatus = "completed"
	JobFailed    JobStatus = "failed"
)

type JobResult struct {
	ID        string          `json:"id"`
	Status    JobStatus       `json:"status"`
	Passed    bool            `json:"passed"`
	Stdout    string          `json:"stdout"`
	Stderr    string          `json:"stderr"`
	ExitCode  int             `json:"exit_code"`
	Error     string          `json:"error"`
	Result    ExecutionResult `json:"result"`
}