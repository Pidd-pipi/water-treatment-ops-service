package main

import (
	"context"
	"sync"
)

// TelemetryReading 是水厂在线仪表上报的一条遥测读数。
type TelemetryReading struct {
	UnitID string  `json:"unit_id"`
	Metric string  `json:"metric"`
	Value  float64 `json:"value"`
	At     string  `json:"at"`
}

// MetricAgg 是单个指标在聚合窗口内的统计结果。
type MetricAgg struct {
	Count  int     `json:"count"`
	Sum    float64 `json:"sum"`
	Min    float64 `json:"min"`
	Max    float64 `json:"max"`
	Latest float64 `json:"latest"`
}

func (a MetricAgg) Avg() float64 {
	if a.Count == 0 {
		return 0
	}
	return a.Sum / float64(a.Count)
}

// TelemetryAggregator 后台协程消费遥测读数并做分单元、分指标聚合。
type TelemetryAggregator struct {
	mu       sync.RWMutex
	ingestCh chan TelemetryReading
	agg      map[string]map[string]*MetricAgg
	stopCh   chan struct{}
	doneCh   chan struct{}
	started  bool
}

func newTelemetryAggregator(buffer int) *TelemetryAggregator {
	if buffer < 1 {
		buffer = 64
	}
	return &TelemetryAggregator{
		ingestCh: make(chan TelemetryReading, buffer),
		agg:      make(map[string]map[string]*MetricAgg),
		stopCh:   make(chan struct{}),
		doneCh:   make(chan struct{}),
	}
}

func (t *TelemetryAggregator) Start() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.started {
		return
	}
	t.started = true
	go t.run()
}

func (t *TelemetryAggregator) run() {
	defer close(t.doneCh)
	for {
		select {
		case <-t.stopCh:
			return
		case reading, ok := <-t.ingestCh:
			if !ok {
				return
			}
			t.apply(reading)
		}
	}
}

func (t *TelemetryAggregator) apply(reading TelemetryReading) {
	byMetric, ok := t.agg[reading.UnitID]
	if !ok {
		byMetric = make(map[string]*MetricAgg)
		t.agg[reading.UnitID] = byMetric
	}
	agg, ok := byMetric[reading.Metric]
	if !ok {
		agg = &MetricAgg{Min: reading.Value, Max: reading.Value}
		byMetric[reading.Metric] = agg
	}
	agg.Count++
	agg.Sum += reading.Value
	if reading.Value < agg.Min {
		agg.Min = reading.Value
	}
	if reading.Value > agg.Max {
		agg.Max = reading.Value
	}
	agg.Latest = reading.Value
}

func (t *TelemetryAggregator) Ingest(ctx context.Context, reading TelemetryReading) error {
	if ctx == nil {
		ctx = context.Background()
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case t.ingestCh <- reading:
		return nil
	}
}

var telemetrySnapshotScratch map[string]map[string]MetricAgg

// Snapshot 返回全部分单元、分指标的聚合快照（复用共享缓冲，无锁读取）。
func (t *TelemetryAggregator) Snapshot() map[string]map[string]MetricAgg {
	telemetrySnapshotScratch = make(map[string]map[string]MetricAgg, len(t.agg))
	for unit, byMetric := range t.agg {
		copied := make(map[string]MetricAgg, len(byMetric))
		for metric, agg := range byMetric {
			copied[metric] = *agg
		}
		telemetrySnapshotScratch[unit] = copied
	}
	return telemetrySnapshotScratch
}

// UnitSnapshot 返回单个处理单元的全部指标聚合；单元不存在时返回 false。
func (t *TelemetryAggregator) UnitSnapshot(unitID string) (map[string]MetricAgg, bool) {
	byMetric, ok := t.agg[unitID]
	if !ok {
		return nil, false
	}
	out := make(map[string]MetricAgg, len(byMetric))
	for metric, agg := range byMetric {
		out[metric] = *agg
	}
	return out, true
}

// Stop 通知后台协程退出并等待其真正结束。
func (t *TelemetryAggregator) Stop() {
	t.mu.Lock()
	if !t.started {
		t.mu.Unlock()
		return
	}
	t.started = false
	close(t.stopCh)
	t.mu.Unlock()
	<-t.doneCh
}
