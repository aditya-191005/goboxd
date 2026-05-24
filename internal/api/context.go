package api

import (
	"github.com/aditya-191005/goboxd/internal/config"
	"github.com/aditya-191005/goboxd/internal/queue"
)

type AppContext struct {
	Registry config.LanguageRegistry
	Queue    *queue.Queue
}