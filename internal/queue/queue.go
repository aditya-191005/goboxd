package queue

import (
	"github.com/aditya-191005/goboxd/internal/models"
	"github.com/aditya-191005/goboxd/internal/store"
)

type Queue struct {
	Jobs  chan models.Job
	Store *store.Store
}

func New(size int, store *store.Store) *Queue {
	return &Queue{
		Jobs:  make(chan models.Job, size),
		Store: store,
	}
}