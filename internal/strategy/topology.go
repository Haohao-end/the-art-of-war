package strategy

import (
	"errors"
	"sort"
	"sync"
)

// Graph 是依赖图。
type Graph struct {
	mu    sync.RWMutex
	adj   map[string][]string
	nodes map[string]bool
}

// NewGraph 创建空图。
func NewGraph() *Graph {
	return &Graph{
		adj:   make(map[string][]string),
		nodes: make(map[string]bool),
	}
}

// AddNode 添加节点。
func (g *Graph) AddNode(id string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.nodes[id] = true
}

// AddEdge 添加依赖边：from 依赖 to。
func (g *Graph) AddEdge(from, to string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.nodes[from] = true
	g.nodes[to] = true
	g.adj[from] = append(g.adj[from], to)
}

// snapshot 在读取锁下拷贝图的邻接表与节点列表，保证读取时不会与写入并发访问 map。
// 节点列表已排序，保证遍历顺序确定性。
func (g *Graph) snapshot() (map[string][]string, []string) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	adj := make(map[string][]string, len(g.adj))
	for k, v := range g.adj {
		c := make([]string, len(v))
		copy(c, v)
		adj[k] = c
	}
	nodes := make([]string, 0, len(g.nodes))
	for n := range g.nodes {
		nodes = append(nodes, n)
	}
	sort.Strings(nodes)
	return adj, nodes
}

// HasCycle 检测是否有环。
func (g *Graph) HasCycle() bool {
	adj, nodes := g.snapshot()
	visited := make(map[string]bool)
	recStack := make(map[string]bool)
	for _, node := range nodes {
		if !visited[node] {
			if g.dfsCycle(node, visited, recStack, adj) {
				return true
			}
		}
	}
	return false
}

func (g *Graph) dfsCycle(node string, visited, recStack map[string]bool, adj map[string][]string) bool {
	visited[node] = true
	recStack[node] = true
	for _, next := range adj[node] {
		if !visited[next] {
			if g.dfsCycle(next, visited, recStack, adj) {
				return true
			}
		} else if recStack[next] {
			return true
		}
	}
	recStack[node] = false
	return false
}

// TopoSort 拓扑排序。
func (g *Graph) TopoSort() ([]string, error) {
	if g.HasCycle() {
		return nil, ErrCycleDetected
	}
	adj, nodes := g.snapshot()
	visited := make(map[string]bool)
	var stack []string
	for _, node := range nodes {
		if !visited[node] {
			g.dfsSort(node, visited, &stack, adj)
		}
	}
	for i, j := 0, len(stack)-1; i < j; i, j = i+1, j-1 {
		stack[i], stack[j] = stack[j], stack[i]
	}
	return stack, nil
}

func (g *Graph) dfsSort(node string, visited map[string]bool, stack *[]string, adj map[string][]string) {
	visited[node] = true
	for _, next := range adj[node] {
		if !visited[next] {
			g.dfsSort(next, visited, stack, adj)
		}
	}
	*stack = append(*stack, node)
}

// Connected 检查是否连通。
func (g *Graph) Connected() bool {
	adj, nodes := g.snapshot()
	if len(nodes) == 0 {
		return true
	}
	start := nodes[0]
	visited := make(map[string]bool)
	queue := []string{start}
	visited[start] = true
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		for _, next := range adj[node] {
			if !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}
	return len(visited) == len(nodes)
}

// Nodes 返回所有节点。
func (g *Graph) Nodes() []string {
	_, nodes := g.snapshot()
	return nodes
}

// Edges 返回所有边。
func (g *Graph) Edges() []struct{ From, To string } {
	adj, _ := g.snapshot()
	var edges []struct{ From, To string }
	for from := range adj {
		for _, to := range adj[from] {
			edges = append(edges, struct{ From, To string }{From: from, To: to})
		}
	}
	return edges
}

var ErrCycleDetected = errors.New("strategy: cycle detected")
