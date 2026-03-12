package main

import (
	"context"
	"sync"
)

type Scanner struct {
	checker      *Checker
	progressChan chan struct{}
	queue        chan *Server
	wg           sync.WaitGroup
}

func NewScanner(checker *Checker, progressChan chan struct{}) *Scanner {
	return &Scanner{
		checker:      checker,
		queue:        make(chan *Server),
		progressChan: progressChan,
	}
}

func (s *Scanner) Scan(ctx context.Context, workerCount int, servers []*Server) error {
	for i := 0; i < workerCount; i++ {
		s.wg.Add(1)
		go s.worker(ctx)
	}

	for i := range servers {
		s.queue <- servers[i]
	}

	close(s.queue)
	s.wg.Wait()

	return nil
}

func (s *Scanner) worker(ctx context.Context) {
	defer s.wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case server, ok := <-s.queue:
			if !ok {
				return
			}

			s.scanServer(ctx, server)
			s.progressChan <- struct{}{}
		}
	}
}

func (s *Scanner) scanServer(ctx context.Context, server *Server) error {
	return s.checker.Check(ctx, server)
}
