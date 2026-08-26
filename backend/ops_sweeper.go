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

// Start 启动后台清理协程；重复调用是空操作。停止后可再次启动，
// 每次启动都会重建退出/完成通道，避免复用已关闭的通道导致 panic。
func (s *OpsSweeper) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return
	}
	stopCh := make(chan struct{})
	doneCh := make(chan struct{})
	s.stopCh = stopCh
	s.doneCh = doneCh
	s.running = true
	go s.loop(stopCh, doneCh)
}

func (s *OpsSweeper) loop(stopCh, doneCh chan struct{}) {
	defer close(doneCh)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-stopCh:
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

// Stats 返回清理统计副本；只读，不触发任何清理。
func (s *OpsSweeper) Stats() SweeperStats {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stats
}

// Run 手动触发一轮清理并返回最新统计；与后台协程互不干扰，
// 即使后台未启动也可单独调用。
func (s *OpsSweeper) Run() SweeperStats {
	s.sweepOnce()
	return s.Stats()
}

// Stop 通知后台协程退出并等待其真正结束。重复调用是空操作，
// 停止后可再次 Start 继续工作。
func (s *OpsSweeper) Stop() {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return
	}
	s.running = false
	close(s.stopCh)
	doneCh := s.doneCh
	s.mu.Unlock()
	<-doneCh
}
