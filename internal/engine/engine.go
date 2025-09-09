package engine

import (
	"fmt"
	"sync/atomic"
	"time"

	"game-engine/internal/models"
)

type Engine struct {
	submissions chan models.Submission
	winner      int64 
	total       int64
	correct     int64
}

// NewEngine creates and initializes a new Engine
func NewEngine(bufferSize int) *Engine {
	return &Engine{
		submissions: make(chan models.Submission, bufferSize),
		winner:      0,
	}
}

// Run starts the engine loop
func (e *Engine) Run() {
	for submission := range e.submissions {
		atomic.AddInt64(&e.total, 1)
		if submission.Correct {
			atomic.AddInt64(&e.correct, 1)
			// if winner not yet set, set this UserID
			if atomic.LoadInt64(&e.winner) == 0 {
				atomic.StoreInt64(&e.winner, submission.UserID)
				fmt.Printf("Winner declared: User %d at %s\\n", submission.UserID, time.Now().Format(time.RFC3339))
			}
		}
	}
}

// Submit adds a submission to the queue
func (e *Engine) Submit(sub models.Submission) {
	e.submissions <- sub
}

// Metrics returns total and correct submission counts
func (e *Engine) Metrics() (total int64, correct int64, winner int64) {
	return atomic.LoadInt64(&e.total), atomic.LoadInt64(&e.correct), atomic.LoadInt64(&e.winner)
}
