package strategy

import (
	"errors"
)

// Chapter 6 虚实篇：资源调度。
// 避实而击虚。根据节点负载动态分配任务。

// Server 是后端服务节点。
type Server struct {
	ID     string
	Weight int
}

// Balance 是负载均衡接口。
type Balance interface {
	Next() (string, error)
	Remove(id string) error
}

// RoundRobin 是轮询负载均衡。
type RoundRobin struct {
	servers []Server
	index   int
}

// NewRoundRobin 创建轮询负载均衡器。
func NewRoundRobin(servers []Server) *RoundRobin {
	if len(servers) == 0 {
		panic("strategy: no servers provided")
	}
	return &RoundRobin{servers: servers}
}

// Next 选择下一个服务器。
func (r *RoundRobin) Next() (string, error) {
	if len(r.servers) == 0 {
		return "", ErrNoServers
	}
	id := r.servers[r.index].ID
	r.index = (r.index + 1) % len(r.servers)
	return id, nil
}

// LeastConn 是最小连接数负载均衡。
type LeastConn struct {
	servers []Server
	conn    map[string]int
}

// NewLeastConn 创建最小连接数负载均衡器。
func NewLeastConn(servers []Server) *LeastConn {
	if len(servers) == 0 {
		panic("strategy: no servers provided")
	}
	conn := make(map[string]int)
	for _, s := range servers {
		conn[s.ID] = 0
	}
	return &LeastConn{servers: servers, conn: conn}
}

// Next 选择连接数最少的服务器。
func (l *LeastConn) Next() (string, error) {
	if len(l.servers) == 0 {
		return "", ErrNoServers
	}
	var bestID string
	var bestConn int
	for _, s := range l.servers {
		if c := l.conn[s.ID]; bestID == "" || c < bestConn {
			bestID = s.ID
			bestConn = c
		}
	}
	l.conn[bestID]++
	return bestID, nil
}

// Add 增加连接数。
func (l *LeastConn) Add(id string) error {
	if _, ok := l.conn[id]; !ok {
		return ErrUnknownServer
	}
	l.conn[id]++
	return nil
}

// Remove 移除服务器。
func (l *LeastConn) Remove(id string) error {
	if _, ok := l.conn[id]; !ok {
		return ErrUnknownServer
	}
	delete(l.conn, id)
	for i, s := range l.servers {
		if s.ID == id {
			l.servers = append(l.servers[:i], l.servers[i+1:]...)
			break
		}
	}
	return nil
}

// Weighted 是加权负载均衡。
type Weighted struct {
	servers []Server
	current int
	total   int
}

// NewWeighted 创建加权负载均衡器。
func NewWeighted(servers []Server) *Weighted {
	if len(servers) == 0 {
		panic("strategy: no servers provided")
	}
	total := 0
	for _, s := range servers {
		total += s.Weight
	}
	if total <= 0 {
		panic("strategy: total weight must be positive")
	}
	return &Weighted{servers: servers, total: total}
}

// Next 选择下一个服务器（按权重）。
func (w *Weighted) Next() (string, error) {
	if len(w.servers) == 0 {
		return "", ErrNoServers
	}
	w.current += 1
	if w.current >= w.total {
		w.current = 0
	}
	for i := 0; i < len(w.servers); i++ {
		idx := (w.current + i) % len(w.servers)
		s := w.servers[idx]
		if s.Weight > 0 {
			return s.ID, nil
		}
	}
	return "", ErrNoServers
}

// Remove 移除服务器。
func (w *Weighted) Remove(id string) error {
	for i, s := range w.servers {
		if s.ID == id {
			w.servers = append(w.servers[:i], w.servers[i+1:]...)
			break
		}
	}
	w.total = 0
	for _, s := range w.servers {
		w.total += s.Weight
	}
	return nil
}

var ErrNoServers = errors.New("strategy: no servers available")

var ErrUnknownServer = errors.New("strategy: unknown server")

// Capacity 返回剩余容量。
func (w *Weighted) Capacity() int {
	return w.total
}

// Load 返回总负载。
func (l *LeastConn) Load() int {
	total := 0
	for _, c := range l.conn {
		total += c
	}
	return total
}

// Healthy 检查服务器是否健康（简化实现）。
func Healthy(servers []Server) []string {
	healthy := make([]string, 0, len(servers))
	for _, s := range servers {
		if s.Weight > 0 {
			healthy = append(healthy, s.ID)
		}
	}
	return healthy
}

// HotSpot 识别热点。
func HotSpot(load map[string]int) (string, float64) {
	if len(load) == 0 {
		return "", 0
	}
	var maxID string
	var maxVal int
	total := 0
	for id, val := range load {
		total += val
		if val > maxVal {
			maxID = id
			maxVal = val
		}
	}
	return maxID, float64(maxVal) / float64(total)
}

// NormalizeLoad 归一化负载。
func NormalizeLoad(load map[string]int) map[string]float64 {
	normalized := make(map[string]float64, len(load))
	max := 0
	for _, v := range load {
		if v > max {
			max = v
		}
	}
	if max == 0 {
		for id := range load {
			normalized[id] = 0
		}
		return normalized
	}
	for id, v := range load {
		normalized[id] = min(float64(v)/float64(max), 1.0)
	}
	return normalized
}
