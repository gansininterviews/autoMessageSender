package scheduler

import (
	"time"

	"auto-message-sender/internal/core/services"
)

type Scheduler struct {
	Service  *services.SendMessageService
	Ticker   *time.Ticker
	Done     chan bool
	Interval time.Duration
}

func NewScheduler(service *services.SendMessageService, interval time.Duration) *Scheduler {
	return &Scheduler{
		Service:  service,
		Interval: interval,
		Done:     make(chan bool),
	}
}

func (s *Scheduler) Start() {
	if s.Ticker != nil {
		return
	}

	s.Ticker = time.NewTicker(s.Interval)

	go func() {
		for {
			select {
			case <-s.Ticker.C:
				s.Service.SendUnsentMessages()
			case <-s.Done:
				s.Ticker.Stop()
				s.Ticker = nil
				return
			}
		}
	}()
}

func (s *Scheduler) Stop() {
	if s.Ticker != nil {
		s.Done <- true
	}
}
