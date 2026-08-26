package main

import (
	"context"
	"sync"
	"time"
)

// DosingPlan 是一条加药计划：按固定间隔给指定处理单元投加药剂。
type DosingPlan struct {
	ID       string        `json:"id"`
	UnitID   string        `json:"unit_id"`
	Chemical string        `json:"chemical"`
	DoseML   float64       `json:"dose_ml"`
	Interval time.Duration `json:"interval_seconds"`
	NextRun  time.Time     `json:"next_run"`
	Enabled  bool          `json:"enabled"`
}

// DosingLog 记录一次实际加药执行。
type DosingLog struct {
	ID        string    `json:"id"`
	PlanID    string    `json:"plan_id"`
	UnitID    string    `json:"unit_id"`
	Chemical  string    `json:"chemical"`
	DoseML    float64   `json:"dose_ml"`
	AppliedAt time.Time `json:"applied_at"`
}

// DosingScheduler 持有加药计划并在后台按计划执行投加。
type DosingScheduler struct {
	mu       sync.RWMutex
	plans    map[string]DosingPlan
	logs     []DosingLog
	clock    OpsClock
	sequence uint64
}

func newDosingScheduler(clock OpsClock) *DosingScheduler {
	return &DosingScheduler{plans: make(map[string]DosingPlan), logs: []DosingLog{}, clock: clock}
}

func (s *DosingScheduler) nextID() string {
	s.sequence++
	return "dose-" + formatOpsInt(int(s.sequence))
}

// AddPlan 注册一条加药计划，返回计划副本。
func (s *DosingScheduler) AddPlan(plan DosingPlan) (DosingPlan, error) {
	if plan.UnitID == "" || plan.Chemical == "" {
		return DosingPlan{}, ErrOpsInvalid
	}
	if plan.Interval <= 0 {
		return DosingPlan{}, ErrOpsInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if plan.ID == "" {
		plan.ID = s.nextID()
	}
	plan.NextRun = s.clock.Now().Add(plan.Interval)
	plan.Enabled = true
	s.plans[plan.ID] = plan
	return plan, nil
}

// Plans 返回全部计划副本，按 ID 排序。
func (s *DosingScheduler) Plans() []DosingPlan {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]DosingPlan, 0, len(s.plans))
	for _, p := range s.plans {
		out = append(out, p)
	}
	sortDosingPlans(out)
	return out
}

// DuePlans 返回当前已到期的计划副本。
func (s *DosingScheduler) DuePlans(now time.Time) []DosingPlan {
	s.mu.RLock()
	defer s.mu.RUnlock()
	due := make([]DosingPlan, 0, len(s.plans))
	for _, p := range s.plans {
		if p.Enabled && !p.NextRun.After(now) {
			due = append(due, p)
		}
	}
	sortDosingPlans(due)
	return due
}

// Apply 执行一次投加并把执行记录写入日志，同时推进下一次执行时间。
// 若计划已被取消（Enabled=false）或 ctx 已取消，则拒绝投加并返回相应错误，
// 避免值班员取消后后台调度仍然把药剂加进去。
func (s *DosingScheduler) Apply(ctx context.Context, planID string) (DosingLog, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return DosingLog{}, err
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	plan, ok := s.plans[planID]
	if !ok {
		return DosingLog{}, ErrOpsNotFound
	}
	if !plan.Enabled {
		return DosingLog{}, ErrOpsCancelled
	}
	log := DosingLog{
		ID:        s.nextID(),
		PlanID:    plan.ID,
		UnitID:    plan.UnitID,
		Chemical:  plan.Chemical,
		DoseML:    plan.DoseML,
		AppliedAt: s.clock.Now(),
	}
	plan.NextRun = s.clock.Now().Add(plan.Interval)
	s.plans[planID] = plan
	s.logs = append(s.logs, log)
	return log, nil
}

// Cancel 取消一条加药计划：把 Enabled 置为 false，使其不再被后台调度投加，
// 也使 Apply 显式拒绝执行。重复取消是幂等的。
func (s *DosingScheduler) Cancel(planID string) (DosingPlan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	plan, ok := s.plans[planID]
	if !ok {
		return DosingPlan{}, ErrOpsNotFound
	}
	plan.Enabled = false
	s.plans[planID] = plan
	return plan, nil
}

// Logs 返回按时间倒序的投加日志副本。
func (s *DosingScheduler) Logs() []DosingLog {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]DosingLog, len(s.logs))
	copy(out, s.logs)
	reverseDosingLogs(out)
	return out
}

func sortDosingPlans(plans []DosingPlan) {
	for i := 1; i < len(plans); i++ {
		for j := i; j > 0 && plans[j].ID < plans[j-1].ID; j-- {
			plans[j], plans[j-1] = plans[j-1], plans[j]
		}
	}
}

func reverseDosingLogs(logs []DosingLog) {
	for i, j := 0, len(logs)-1; i < j; i, j = i+1, j-1 {
		logs[i], logs[j] = logs[j], logs[i]
	}
}

// Run 后台循环执行到期计划，直到 ctx 被取消。
// ctx 被取消后立即退出，包括中断重试等待；被取消（Enabled=false）的计划不再投加。
func (s *DosingScheduler) Run(ctx context.Context) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		// 任何一轮开始前都先检查取消信号，确保 ctx 取消后不再投加。
		if err := ctx.Err(); err != nil {
			return
		}
		now := time.Now()
		for _, plan := range s.DuePlans(now) {
			if _, err := s.Apply(ctx, plan.ID); err != nil {
				// 已取消的计划会返回 ErrOpsCancelled，直接跳过；其它错误做可中断的退避重试。
				if opsIsCancelled(err) || ctx.Err() != nil {
					continue
				}
				if err := opsDelay(ctx, opsBackoff(1)); err != nil {
					// ctx 被取消，退出整个调度循环。
					return
				}
			}
		}
		// 用 select 等待下一轮，使 ctx 取消能够中断这段空闲等待。
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
