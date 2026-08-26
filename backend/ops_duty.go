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
	stopCh  chan struct{}
	doneCh  chan struct{}
	running bool
}

func newDutyTracker(team string, clock OpsClock) *DutyTracker {
	return &DutyTracker{team: team, clock: clock, stopCh: make(chan struct{}), doneCh: make(chan struct{})}
}

// Start 启动值班心跳协程，每 500ms 刷新一次在线时间。重复启动是幂等的，不会叠加新协程。
func (d *DutyTracker) Start() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.running {
		return
	}
	stopCh := make(chan struct{})
	doneCh := make(chan struct{})
	d.stopCh = stopCh
	d.doneCh = doneCh
	d.running = true
	go d.loop(stopCh, doneCh)
}

// loop 周期性用注入时钟打一次心跳时间戳，直到收到停止信号。stopCh/doneCh 为本轮独有，
// 避免与后续 Start 重建的通道相互串扰导致 close of closed channel。
func (d *DutyTracker) loop(stopCh, doneCh chan struct{}) {
	defer close(doneCh)
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	// 启动立即记一次心跳，避免看板上线晚于服务就绪。
	d.recordHeartbeat()
	for {
		select {
		case <-stopCh:
			return
		case <-ticker.C:
			d.recordHeartbeat()
		}
	}
}

func (d *DutyTracker) recordHeartbeat() {
	d.mu.Lock()
	d.lastSeen = d.clock.Now()
	d.mu.Unlock()
}

// Heartbeat 返回当前值班心跳快照，LastSeen 固定为最近一次真实心跳时刻，停止后不再变动。
func (d *DutyTracker) Heartbeat() DutyHeartbeat {
	d.mu.Lock()
	defer d.mu.Unlock()
	lastSeen := d.lastSeen
	hb := DutyHeartbeat{Team: d.team, OnDuty: !lastSeen.IsZero()}
	if !lastSeen.IsZero() {
		hb.LastSeen = lastSeen.Format(time.RFC3339Nano)
	}
	return hb
}

// Stop 通知心跳协程退出并等待其结束。重复停止是幂等的，不会触发 close of closed channel。
func (d *DutyTracker) Stop() {
	d.mu.Lock()
	if !d.running {
		d.mu.Unlock()
		return
	}
	d.running = false
	stopCh := d.stopCh
	doneCh := d.doneCh
	d.mu.Unlock()
	close(stopCh)
	<-doneCh
}
