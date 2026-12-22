package strategy

import (
	"context"
	"fmt"
	"time"
)

// Chapter 9 行军篇：可观测性。
// 行军：观察环境，判断变化。通过运行指标识别服务异常。

// ProbeResult 是单次探测结果。
type ProbeResult struct {
	Timestamp time.Time
	OK        bool
	Latency   time.Duration
}

// Probe 是探测接口。
type Probe interface {
	Name() string
	Do(ctx context.Context) (*ProbeResult, error)
}

// HTTPProbe 是 HTTP 健康探测。
type HTTPProbe struct {
	name   string
	path   string
	period time.Duration
}

// NewHTTPProbe 创建 HTTP 健康探测。
func NewHTTPProbe(name, path string, period time.Duration) *HTTPProbe {
	return &HTTPProbe{name: name, path: path, period: period}
}

func (p *HTTPProbe) Name() string { return p.name }

func (p *HTTPProbe) Do(ctx context.Context) (*ProbeResult, error) {
	select {
	case <-time.After(p.period):
		return &ProbeResult{
			Timestamp: time.Now(),
			OK:        true,
			Latency:   p.period,
		}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Checker 是健康检查器。
type Checker struct {
	probes   []Probe
	interval time.Duration
	results  map[string][]*ProbeResult
	alerts   chan string
}

// NewChecker 创建健康检查器。
func NewChecker(interval time.Duration) *Checker {
	return &Checker{
		interval: interval,
		results:  make(map[string][]*ProbeResult),
		alerts:   make(chan string, 100),
	}
}

// AddProbe 添加探测。
func (c *Checker) AddProbe(p Probe) {
	c.probes = append(c.probes, p)
}

// Run 运行健康检查。
func (c *Checker) Run(ctx context.Context) {
	for _, p := range c.probes {
		result, err := p.Do(ctx)
		if err != nil {
			c.alerts <- fmt.Sprintf("probe %s failed: %v", p.Name(), err)
			continue
		}
		if !result.OK {
			c.alerts <- fmt.Sprintf("probe %s unhealthy", p.Name())
		}
		c.results[p.Name()] = append(c.results[p.Name()], result)
	}
}

// Alerts 返回告警通道。
func (c *Checker) Alerts() <-chan string {
	return c.alerts
}

// LastResults 返回最近探测结果。
func (c *Checker) LastResults() map[string]*ProbeResult {
	last := make(map[string]*ProbeResult)
	for name, results := range c.results {
		if len(results) > 0 {
			last[name] = results[len(results)-1]
		}
	}
	return last
}

// Healthy 返回当前健康状态。
func (c *Checker) Healthy() bool {
	for _, result := range c.LastResults() {
		if !result.OK {
			return false
		}
	}
	return true
}

// HealthStatus 返回健康状态摘要。
func (c *Checker) HealthStatus() string {
	if c.Healthy() {
		return "healthy"
	}
	return "unhealthy"
}

// AlertSummary 返回告警摘要。
func (c *Checker) AlertSummary() []string {
	var alerts []string
	select {
	case alert := <-c.alerts:
		alerts = append(alerts, alert)
	default:
	}
	return alerts
}

// AnomalyCount 返回异常探测次数。
func (c *Checker) AnomalyCount() int {
	count := 0
	for _, results := range c.results {
		for _, r := range results {
			if !r.OK {
				count++
			}
		}
	}
	return count
}

// ConsecutiveFailures 返回连续失败次数。
func (c *Checker) ConsecutiveFailures(name string) int {
	results, ok := c.results[name]
	if !ok || len(results) == 0 {
		return 0
	}
	count := 0
	for i := len(results) - 1; i >= 0; i-- {
		if !results[i].OK {
			count++
		} else {
			break
		}
	}
	return count
}

// HealthReport 返回健康报告。
func (c *Checker) HealthReport() map[string]interface{} {
	report := make(map[string]interface{})
	for name, results := range c.results {
		if len(results) == 0 {
			report[name] = map[string]interface{}{
				"status": "unknown",
				"count":  0,
			}
			continue
		}
		healthy := true
		for _, r := range results {
			if !r.OK {
				healthy = false
				break
			}
		}
		report[name] = map[string]interface{}{
			"status":          boolString(healthy),
			"count":           len(results),
			"last_ok":         results[len(results)-1].OK,
			"last_latency_ms": float64(results[len(results)-1].Latency.Milliseconds()),
		}
	}
	return report
}

func boolString(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
