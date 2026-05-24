package models

type ExecutionResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
	Error    string
}