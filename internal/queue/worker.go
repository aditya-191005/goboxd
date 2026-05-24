package queue

import (
	"github.com/rs/zerolog"

	"github.com/aditya-191005/goboxd/internal/sandbox"
)

func (q *Queue) StartWorkers(count int, logger zerolog.Logger) {

	for i := 0; i < count; i++ {

		go func(workerID int) {

			logger.Info().
				Int("worker_id", workerID).
				Msg("worker started")

			for job := range q.Jobs {

				logger.Info().
					Str("job_id", job.ID).
					Int("worker_id", workerID).
					Msg("processing job")

				// Create isolated workspace
				workspace, err := sandbox.CreateWorkspace()
				if err != nil {

					logger.Error().
						Err(err).
						Msg("failed to create workspace")

					continue
				}

				// Cleanup workspace after execution
				defer sandbox.CleanupWorkspace(workspace)

				// Write source file
				sourcePath, err := sandbox.WriteSourceFile(
					workspace,
					"solution.py",
					job.Request.Source,
				)

				if err != nil {

					logger.Error().
						Err(err).
						Msg("failed to write source file")

					continue
				}

				// Run first test case
				test := job.Request.Tests[0]

				// Execute Python code with stdin
				result := sandbox.ExecutePythonDocker(
					workspace,
					sourcePath,
					test.Stdin,
				)

				// Compare expected vs actual output
				passed := sandbox.OutputsMatch(
					test.ExpectedStdout,
					result.Stdout,
				)

				logger.Info().
					Str("job_id", job.ID).
					Bool("passed", passed).
					Str("expected", test.ExpectedStdout).
					Str("actual", result.Stdout).
					Str("stderr", result.Stderr).
					Int("exit_code", result.ExitCode).
					Msg("test execution completed")

				logger.Info().
					Str("job_id", job.ID).
					Int("worker_id", workerID).
					Msg("job completed")
			}

		}(i)
	}
}