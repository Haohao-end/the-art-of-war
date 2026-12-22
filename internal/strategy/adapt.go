package strategy

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Chapter 8 九变篇：动态策略。
// 智者之虑，必杂于利害。根据运行状态动态调整执行策略。

// Option 是执行选项。
type Option struct {
	Name  string
	When  func(ctx context.Context) bool // 何时启用
	Value int
}

// Config 是动态配置。
type Config struct {
	options []*Option
}

// NewConfig 创建动态配置。
func NewConfig() *Config {
	return &Config{options: make([]*Option, 0)}
}

// Add 添加执行选项。
func (c *Config) Add(o *Option) {
	c.options = append(c.options, o)
}

// Evaluate 根据当前 context 评估所有启用的选项。
func (c *Config) Evaluate(ctx context.Context) []string {
	if ctx == nil {
		return nil
	}
	var enabled []string
	for _, o := range c.options {
		if o.When != nil && o.When(ctx) {
			enabled = append(enabled, o.Name)
		}
	}
	return enabled
}

// Value 返回指定选项的值。
func (c *Config) Value(name string) (int, error) {
	for _, o := range c.options {
		if o.Name == name {
			return o.Value, nil
		}
	}
	return 0, ErrOptionNotFound
}

// Apply 应用配置到 context（返回新 context）。
func (c *Config) Apply(ctx context.Context) context.Context {
	if ctx == nil {
		return nil
	}
	enabled := c.Evaluate(ctx)
	// 合并启用的选项到 context
	for _, name := range enabled {
		value, err := c.Value(name)
		if err != nil {
			continue
		}
		ctx = context.WithValue(ctx, name, value)
	}
	return ctx
}

var ErrOptionNotFound = errors.New("strategy: option not found")

// Strategy 是执行策略。
type Strategy struct {
	Name      string
	Condition func(ctx context.Context) bool
	Action    func(ctx context.Context) (int, error)
}

// StrategyRunner 是策略执行器。
type StrategyRunner struct {
	strategies []*Strategy
}

// NewStrategyRunner 创建策略执行器。
func NewStrategyRunner() *StrategyRunner {
	return &StrategyRunner{strategies: make([]*Strategy, 0)}
}

// AddStrategy 添加策略。
func (r *StrategyRunner) AddStrategy(s *Strategy) {
	r.strategies = append(r.strategies, s)
}

// Run 按顺序运行启用的策略。
func (r *StrategyRunner) Run(ctx context.Context) ([]string, error) {
	var executed []string
	for _, s := range r.strategies {
		if s.Condition != nil && s.Condition(ctx) {
			if _, err := s.Action(ctx); err != nil {
				return executed, fmt.Errorf("strategy: strategy %s failed: %w", s.Name, err)
			}
			executed = append(executed, s.Name)
		}
	}
	return executed, nil
}

// 退避时间计算。
func Backoff(attempts int) time.Duration {
	if attempts <= 0 {
		return time.Millisecond
	}
	d := time.Millisecond * 2
	for i := 0; i < attempts; i++ {
		d *= 2
	}
	return d
}

// DeadlineFromContext 从 context 提取 deadline。
func DeadlineFromContext(ctx context.Context) (time.Time, bool) {
	if ctx == nil {
		return time.Time{}, false
	}
	return ctx.Deadline()
}
