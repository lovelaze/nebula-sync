package sync

import (
	"sync"
	"time"
)

const stackSize = 5

type State struct {
	mu    sync.RWMutex
	Stack []Outcome
}

func NewState() *State {
	return &State{
		Stack: []Outcome{},
	}
}

type Outcome struct {
	Timestamp time.Time
	Success   bool
}

func NewOutcome(success bool) *Outcome {
	return &Outcome{
		Timestamp: time.Now(),
		Success:   success,
	}
}

func (s *State) Add(outcome Outcome) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Stack = append([]Outcome{outcome}, s.Stack...)

	if len(s.Stack) > stackSize {
		s.Stack = s.Stack[:stackSize]
	}
}

func (s *State) OnSuccess() {
	s.Add(*NewOutcome(true))
}

func (s *State) OnFailure(err error) {
	s.Add(*NewOutcome(false))
}

// Healthy reads the latest completed result while cron updates the history.
func (s *State) Healthy() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.Stack) > 0 && s.Stack[0].Success
}
