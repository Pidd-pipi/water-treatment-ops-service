package main

import (
	"context"
	"sync"
	"time"
)

// SweeperStats 是后台清理任务的统计。
type SweeperStats struct {
	Rounds      int    `json:"rounds"`
	Closed      int    `json:"closed"`
	LastRoundAt string `json:"last_round_at"`
}

// OpsSweeper 周期性扫描运维记录，把超过滞留时长的待处理记录自动关闭。
type OpsSweeper struct {
	store   *OpsStore
	clock   OpsClock
	mu      sync.Mutex
	stats   SweeperStats
	stopCh  chan struct{}
	doneCh  chan struct{}
	running bool
}

func newOpsSweeper(store *OpsStore, clock OpsClock) *OpsSweeper {
	return &OpsSweeper{store: store, clock: clock, stopCh: make(chan struct{}), doneCh: make(chan struct{})}
}

func (s *OpsSweeper) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return
	}
	s.running = true
	go s.loop()
}

func (s *OpsSweeper) loop() {
	defer close(s.doneCh)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			s.sweepOnce()
		}
	}
}

func (s *OpsSweeper) sweepOnce() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	items, err := s.store.List(ctx)
	if err != nil {
		return
	}
	closed := 0
	for _, item := range items {
		if item.Status != OpsStatusActive {
			continue
		}
		updated, parseErr := opsParseStamp(item.UpdatedAt)
		if parseErr != nil {
			continue
		}
		if s.clock.Now().Sub(updated) >= 24*time.Hour {
			item.Status = OpsStatusClosed
			if _, err := s.store.Update(ctx, item, item.Revision); err == nil {
				closed++
			}
		}
	}
	s.mu.Lock()
	s.stats.Rounds++
	s.stats.Closed += closed
	s.stats.LastRoundAt = s.clock.Stamp()
	s.mu.Unlock()
}

// Stats 返回清理统计副本。
func (s *OpsSweeper) Stats() SweeperStats {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stats
}

// Stop 通知后台协程退出并等待其结束。
func (s *OpsSweeper) Stop() {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return
	}
	s.running = false
	close(s.stopCh)
	s.mu.Unlock()
	<-s.doneCh
}
