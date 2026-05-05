package main

import "sync"

type Semaphore struct {
	permit int
	cond   *sync.Cond
}

func NewSemaphore(permit int) *Semaphore {
	return &Semaphore{
		permit: permit,
		cond:   sync.NewCond(&sync.Mutex{}),
	}
}

func (s *Semaphore) Accquire() {
	s.cond.L.Lock()
	defer s.cond.L.Unlock()

	for s.permit <= 0 {
		s.cond.Wait()
	}
	s.permit--

}

func (s *Semaphore) Release() {
	s.cond.L.Lock()
	s.permit++
	s.cond.Signal()
	defer s.cond.L.Unlock()
}
