package queue

import (
	"github.com/rs/zerolog"

	"github.com/aditya-191005/goboxd/internal/models"
	"github.com/aditya-191005/goboxd/internal/sandbox"
)

func (q *Queue) StartWorkers(count int, logger zerolog.Logger) {

	for i := 0; i < count; i++ {

		go func(workerID int) {

			logger.Info().
				Int("worker_id", workerID).
				Msg("worker started")

			for job := range q.Jobs {

				// Update status → running
				q.Store.Set(job.ID, models.JobResult{
					ID:     job.ID,
					Status: models.JobRunning,
				})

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

				defer sandbox.CleanupWorkspace(workspace)

				// Get language runtime config
				language := q.Registry[job.Request.Language]

				// Write source file
				_, err = sandbox.WriteSourceFile(
					workspace,
					language.Filename,
					job.Request.Source,
				)

				if err != nil {

					logger.Error().
						Err(err).
						Msg("failed to write source file")

					continue
				}

				allPassed := true

				var testResults []models.TestCaseResult

				// Execute ALL testcases
				for index, test := range job.Request.Tests {

					result := sandbox.ExecuteContainerized(
						language,
						workspace,
						test.Stdin,
					)

					passed := sandbox.OutputsMatch(
						test.ExpectedStdout,
						result.Stdout,
					)

					if !passed {
						allPassed = false
					}

					testResult := models.TestCaseResult{
						TestIndex: index,
						Passed:    passed,
						Expected:  test.ExpectedStdout,
						Actual:    result.Stdout,
						Stderr:    result.Stderr,
						Error:     result.Error,
						ExitCode:  result.ExitCode,
						TimeMS:    result.TimeMS,
					}

					testResults = append(
						testResults,
						testResult,
					)

					logger.Info().
						Str("job_id", job.ID).
						Int("test_index", index).
						Bool("passed", passed).
						Str("expected", test.ExpectedStdout).
						Str("actual", result.Stdout).
						Str("stderr", result.Stderr).
						Str("error", result.Error).
						Int("exit_code", result.ExitCode).
						Msg("testcase executed")
				}

				// Store final result
				q.Store.Set(job.ID, models.JobResult{
					ID:        job.ID,
					Status:    models.JobCompleted,
					Passed:    allPassed,
					TestCases: testResults,
				})

				logger.Info().
					Str("job_id", job.ID).
					Bool("passed", allPassed).
					Int("total_tests", len(testResults)).
					Msg("job completed")
			}

		}(i)
	}
}