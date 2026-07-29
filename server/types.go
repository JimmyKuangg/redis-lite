package server

import (
	"sync"

	"redis-lite/data"
)

type Server struct {
	db         *data.Database
	writeCount int
	mu         sync.Mutex
	stop       chan struct{}
}
