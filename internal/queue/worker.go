package queue

import (
	"time"

	"github.com/rs/zerolog"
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

				// placeholder execution
				time.Sleep(2 * time.Second)

				logger.Info().
					Str("job_id", job.ID).
					Int("worker_id", workerID).
					Msg("job completed")
			}

		}(i)
	}
}