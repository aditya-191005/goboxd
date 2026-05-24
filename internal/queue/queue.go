package queue

import (
	"sync"

	"github.com/aditya-191005/goboxd/internal/models"
)

type Queue struct {
	Jobs chan models.Job
	wg   sync.WaitGroup
}

func New(size int) *Queue {
	return &Queue{
		Jobs: make(chan models.Job, size),
	}
}