package strategy

import (
	"fmt"
	"sort"
)

// Chapter 12 火攻篇：事件传播。
// 非利不动，非得不用。分析变更影响范围。

// ImpactResult 是变更影响分析结果。
type ImpactResult struct {
	Direct   []string
	Indirect []string
	Path     []string
}

// Impact 计算依赖图中某节点变化的影响范围。
func Impact(nodes []string, edges []struct{ From, To string }, changed string) (*ImpactResult, error) {
	if changed == "" {
		return nil, ErrEmptyChange
	}
	changedFound := false
	for _, node := range nodes {
		if node == changed {
			changedFound = true
			break
		}
	}
	if !changedFound {
		return nil, ErrUnknownNode
	}
	dependents := map[string][]string{}
	for _, edge := range edges {
		dependents[edge.From] = append(dependents[edge.From], edge.To)
	}
	direct := dependents[changed]
	seen := map[string]bool{}
	var indirect []string
	queue := []string{}
	for _, dep := range direct {
		seen[dep] = true
		queue = append(queue, dep)
	}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		for _, next := range dependents[node] {
			if !seen[next] {
				seen[next] = true
				indirect = append(indirect, next)
				queue = append(queue, next)
			}
		}
	}
	if indirect == nil {
		indirect = []string{}
	}
	var path []string
	if changed != "" {
		path = []string{changed}
	}
	// 排序保证结果稳定。
	sort.Strings(direct)
	sort.Strings(indirect)
	return &ImpactResult{
		Direct:   direct,
		Indirect: indirect,
		Path:     path,
	}, nil
}

// ErrEmptyChange 不能对空变更进行分析。
var ErrEmptyChange = fmt.Errorf("strategy: empty change")

// ErrUnknownNode 变更节点不在图中。
var ErrUnknownNode = fmt.Errorf("strategy: unknown node")
