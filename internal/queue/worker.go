package queue

import (
	"strings"

	"github.com/aditya-191005/goboxd/internal/config"
	"github.com/aditya-191005/goboxd/internal/metrics"
	"github.com/aditya-191005/goboxd/internal/models"
	"github.com/aditya-191005/goboxd/internal/sandbox"

	"github.com/rs/zerolog"
)

func StartWorker(
	id int,
	q *Queue,
	registry map[string]config.Language,
	logger zerolog.Logger,
) {

	logger.Info().
		Int("worker_id", id).
		Msg("worker started")

	for job := range q.Jobs {

		metrics.IncrementActiveWorkers()

		logger.Info().
			Str("job_id", job.ID).
			Int("worker_id", id).
			Msg("processing job")

		language := registry[job.Request.Language]

		workspace, err := sandbox.CreateWorkspace()
		if err != nil {

			logger.Error().
				Err(err).
				Msg("failed to create workspace")

			metrics.DecrementActiveWorkers()
			continue
		}

		sourcePath, err := sandbox.WriteSourceFile(
			workspace,
			language.Filename,
			job.Request.Source,
		)

		if err != nil {

			logger.Error().
				Err(err).
				Msg("failed to write source file")

			sandbox.CleanupWorkspace(workspace)

			metrics.DecrementActiveWorkers()
			continue
		}

		allPassed := true

		testResults := []models.TestCaseResult{}

		var lastResult models.ExecutionResult

		for index, test := range job.Request.Tests {

			result := sandbox.ExecuteContainerized(
				language,
				workspace,
				sourcePath,
			)

			metrics.AddExecutionTime(result.TimeMS)

			actual := strings.TrimSpace(result.Stdout)
			expected := strings.TrimSpace(test.ExpectedStdout)

			passed := actual == expected && result.ExitCode == 0

			if !passed {
				allPassed = false
			}

			testResults = append(testResults, models.TestCaseResult{
				TestIndex: index,
				Passed:    passed,
				Expected:  expected,
				Actual:    actual,
				Stderr:    result.Stderr,
				Error:     result.Error,
				ExitCode:  result.ExitCode,
				TimeMS:    result.TimeMS,
			})

			logger.Info().
				Str("job_id", job.ID).
				Int("test_index", index).
				Bool("passed", passed).
				Str("expected", expected).
				Str("actual", actual).
				Str("stderr", result.Stderr).
				Str("error", result.Error).
				Int("exit_code", result.ExitCode).
				Int64("time_ms", result.TimeMS).
				Msg("testcase executed")

			lastResult = result
		}

		if allPassed {
			metrics.IncrementCompletedJobs()
		} else {
			metrics.IncrementFailedJobs()
		}

		q.Store.Set(job.ID, models.JobResult{
			ID:        job.ID,
			Status:    "completed",
			Passed:    allPassed,
			Result:    lastResult,
			TestCases: testResults,
		})

		sandbox.CleanupWorkspace(workspace)

		metrics.DecrementActiveWorkers()

		logger.Info().
			Str("job_id", job.ID).
			Bool("passed", allPassed).
			Int("total_tests", len(job.Request.Tests)).
			Msg("job completed")
	}
}