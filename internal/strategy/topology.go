package strategy

import "errors"

// Graph 是依赖图。
type Graph struct {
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
	g.nodes[id] = true
}

// AddEdge 添加依赖边：from 依赖 to。
func (g *Graph) AddEdge(from, to string) {
	g.nodes[from] = true
	g.nodes[to] = true
	g.adj[from] = append(g.adj[from], to)
}

// HasCycle 检测是否有环。
func (g *Graph) HasCycle() bool {
	visited := make(map[string]bool)
	recStack := make(map[string]bool)
	for node := range g.nodes {
		if !visited[node] {
			if g.dfsCycle(node, visited, recStack) {
				return true
			}
		}
	}
	return false
}

func (g *Graph) dfsCycle(node string, visited, recStack map[string]bool) bool {
	visited[node] = true
	recStack[node] = true
	for _, next := range g.adj[node] {
		if !visited[next] {
			if g.dfsCycle(next, visited, recStack) {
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
	visited := make(map[string]bool)
	var stack []string
	for node := range g.nodes {
		if !visited[node] {
			g.dfsSort(node, visited, &stack)
		}
	}
	for i, j := 0, len(stack)-1; i < j; i, j = i+1, j-1 {
		stack[i], stack[j] = stack[j], stack[i]
	}
	return stack, nil
}

func (g *Graph) dfsSort(node string, visited map[string]bool, stack *[]string) {
	visited[node] = true
	for _, next := range g.adj[node] {
		if !visited[next] {
			g.dfsSort(next, visited, stack)
		}
	}
	*stack = append(*stack, node)
}

// Connected 检查是否连通。
func (g *Graph) Connected() bool {
	if len(g.nodes) == 0 {
		return true
	}
	var start string
	for node := range g.nodes {
		start = node
		break
	}
	visited := make(map[string]bool)
	queue := []string{start}
	visited[start] = true
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		for _, next := range g.adj[node] {
			if !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}
	return len(visited) == len(g.nodes)
}

// Nodes 返回所有节点。
func (g *Graph) Nodes() []string {
	var nodes []string
	for node := range g.nodes {
		nodes = append(nodes, node)
	}
	return nodes
}

// Edges 返回所有边。
func (g *Graph) Edges() []struct{ From, To string } {
	var edges []struct{ From, To string }
	for from := range g.adj {
		for _, to := range g.adj[from] {
			edges = append(edges, struct{ From, To string }{From: from, To: to})
		}
	}
	return edges
}

var ErrCycleDetected = errors.New("strategy: cycle detected")
