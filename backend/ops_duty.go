package main

import (
	"sync"
	"time"
)

// DutyHeartbeat 记录当前值班班组的心跳与在线状态。
type DutyHeartbeat struct {
	Team     string `json:"team"`
	OnDuty   bool   `json:"on_duty"`
	LastSeen string `json:"last_seen"`
}

// DutyTracker 周期性刷新值班班组心跳，用于交接班看板。
type DutyTracker struct {
	mu       sync.Mutex
	team     string
	lastSeen time.Time
	clock    OpsClock
	ticker   *time.Ticker
	stopCh   chan struct{}
	doneCh   chan struct{}
	running  bool
}

func newDutyTracker(team string, clock OpsClock) *DutyTracker {
	return &DutyTracker{team: team, clock: clock, stopCh: make(chan struct{}), doneCh: make(chan struct{})}
}

// Start 启动值班心跳协程，每 500ms 刷新一次在线时间。
func (d *DutyTracker) Start() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.running {
		return
	}
	d.running = true
	d.ticker = time.NewTicker(500 * time.Millisecond)
	go d.loop()
}

func (d *DutyTracker) loop() {
	defer close(d.doneCh)
	for {
		select {
		case <-d.stopCh:
			return
		case now := <-d.ticker.C:
			d.mu.Lock()
			d.lastSeen = now
			d.mu.Unlock()
		}
	}
}

// Heartbeat 返回当前值班心跳快照。
func (d *DutyTracker) Heartbeat() DutyHeartbeat {
	d.mu.Lock()
	defer d.mu.Unlock()
	return DutyHeartbeat{
		Team:     d.team,
		OnDuty:   !d.lastSeen.IsZero(),
		LastSeen: d.clock.Stamp(),
	}
}

// Stop 停止心跳协程并等待退出。
func (d *DutyTracker) Stop() {
	d.mu.Lock()
	if !d.running {
		d.mu.Unlock()
		return
	}
	d.running = false
	d.ticker.Stop()
	close(d.stopCh)
	d.mu.Unlock()
	<-d.doneCh
}
