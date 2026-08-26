package main

import (
	"errors"
	"sort"
	"sync"
	"time"
)

// AlertRule 定义一条告警规则：指标超过阈值时触发告警。
type AlertRule struct {
	Code      string        `json:"code"`
	Metric    string        `json:"metric"`
	Threshold float64       `json:"threshold"`
	Above     bool          `json:"above"`
	Severity  OpsPriority   `json:"severity"`
	Cooldown  time.Duration `json:"cooldown_seconds"`
}

// Alert 是一条已产生的告警。
type Alert struct {
	ID        string      `json:"id"`
	RuleCode  string      `json:"rule_code"`
	UnitID    string      `json:"unit_id"`
	Metric    string      `json:"metric"`
	Value     float64     `json:"value"`
	Severity  OpsPriority `json:"severity"`
	CreatedAt time.Time   `json:"created_at"`
	Acked     bool        `json:"acked"`
}

// AlertManager 根据遥测快照评估规则并做冷却去重。
type AlertManager struct {
	mu        sync.RWMutex
	rules     map[string]AlertRule
	alerts    []Alert
	lastFired map[string]time.Time
	clock     OpsClock
	sequence  uint64
}

func newAlertManager(clock OpsClock) *AlertManager {
	return &AlertManager{
		rules:     make(map[string]AlertRule),
		alerts:    []Alert{},
		lastFired: make(map[string]time.Time),
		clock:     clock,
	}
}

func (m *AlertManager) nextID() string {
	m.sequence++
	return "alert-" + formatOpsInt(int(m.sequence))
}

// AddRule 注册一条告警规则。
func (m *AlertManager) AddRule(rule AlertRule) error {
	if rule.Code == "" || rule.Metric == "" {
		return ErrOpsInvalid
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rules[rule.Code] = rule
	return nil
}

// Rules 返回规则列表。
func (m *AlertManager) Rules() []AlertRule {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]AlertRule, 0, len(m.rules))
	for _, rule := range m.rules {
		out = append(out, rule)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out
}

// Evaluate 用一组单元指标快照评估全部规则，产生新告警（受冷却时间约束）。
func (m *AlertManager) Evaluate(units map[string]map[string]MetricAgg) []Alert {
	now := m.clock.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	var produced []Alert
	for unitID, byMetric := range units {
		for metric, agg := range byMetric {
			for _, rule := range m.rules {
				if rule.Metric != metric {
					continue
				}
				value := agg.Latest
				hit := rule.Above && value > rule.Threshold
				if !rule.Above {
					hit = value < rule.Threshold
				}
				if !hit {
					continue
				}
				key := rule.Code + "|" + unitID
				if last, ok := m.lastFired[key]; ok && now.Sub(last) < rule.Cooldown {
					continue
				}
				alert := Alert{
					ID:        m.nextID(),
					RuleCode:  rule.Code,
					UnitID:    unitID,
					Metric:    metric,
					Value:     value,
					Severity:  rule.Severity,
					CreatedAt: now,
				}
				m.alerts = append(m.alerts, alert)
				m.lastFired[key] = now
				produced = append(produced, alert)
			}
		}
	}
	return produced
}

// List 返回全部告警，按时间倒序。
func (m *AlertManager) List() []Alert {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Alert, len(m.alerts))
	copy(out, m.alerts)
	reverseAlerts(out)
	return out
}

func reverseAlerts(alerts []Alert) {
	for i, j := 0, len(alerts)-1; i < j; i, j = i+1, j-1 {
		alerts[i], alerts[j] = alerts[j], alerts[i]
	}
}

// Acknowledge 将指定告警标记为已确认；不存在时返回错误。
func (m *AlertManager) Acknowledge(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.alerts {
		if m.alerts[i].ID == id {
			m.alerts[i].Acked = true
			return nil
		}
	}
	return errors.Join(ErrOpsNotFound, errors.New("alert "+id))
}

// ActiveCount 返回未确认告警数量。
func (m *AlertManager) ActiveCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	count := 0
	for _, alert := range m.alerts {
		if !alert.Acked {
			count++
		}
	}
	return count
}
