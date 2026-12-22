package strategy

import (
	"sort"
	"strings"
)

// Chapter 8 九变篇：动态策略。
// 智者之虑，必杂于利害。根据运行状态动态调整执行策略。

// AdaptRequest 是 adapt 请求。
type AdaptRequest struct {
	CurrentPlan        string
	Alternatives       []string
	ConstraintsChanged []string
	Observations       map[string]interface{}
}

// AdaptResult 是 adapt 决策结果。
type AdaptResult struct {
	Action           string
	Plan             string
	Plans            []string // 候选集（多个可行备选时返回，供用户按评价依据选择）
	Unknowns         []string // 未知的约束观测值
	MissingCriterias []string
	Reason           string
}

// Adapt 根据真实约束、方案可行性及用户提供的评价依据判断。
// 当前计划仍可行 → continue；不可行 → 筛选可行备选；无可行备选 → stop；
// 多个可行备选但缺少评价依据 → 返回候选集，不替用户做决定。
func Adapt(req AdaptRequest) (*AdaptResult, error) {
	if len(req.ConstraintsChanged) == 0 {
		return &AdaptResult{
			Action: "continue",
			Plan:   req.CurrentPlan,
			Reason: "constraints still satisfied",
		}, nil
	}

	// 检查当前计划的可行性：约束观测值必须非空、非 unknown；负数值表示约束被违反。
	var unknowns []string
	infeasible := false
	for _, c := range req.ConstraintsChanged {
		v, ok := req.Observations[c]
		if !ok || v == "unknown" {
			unknowns = append(unknowns, c)
			continue
		}
		if num, isNum := v.(float64); isNum && num < 0 {
			infeasible = true
		}
	}
	if len(unknowns) > 0 {
		return &AdaptResult{
			Action:           "check",
			Plan:             req.CurrentPlan,
			Unknowns:         unknowns,
			MissingCriterias: []string{},
			Reason:           "unknown conditions for constraints: " + strings.Join(unknowns, ","),
		}, nil
	}

	if !infeasible {
		return &AdaptResult{
			Action: "continue",
			Plan:   req.CurrentPlan,
			Reason: "constraints still satisfied",
		}, nil
	}

	// 当前计划不可行，筛选可行的备选方案。
	if len(req.Alternatives) == 0 {
		return &AdaptResult{
			Action:   "stop",
			Reason:   "constraints changed, no feasible alternative available",
			Unknowns: unknowns,
		}, nil
	}

	// 备选方案无更多信息时，全部视为可行候选；按字典序排列仅用于稳定展示，不决定 superiority。
	sorted := make([]string, len(req.Alternatives))
	copy(sorted, req.Alternatives)
	sort.Strings(sorted)

	if len(sorted) == 1 {
		return &AdaptResult{
			Action:   "switch",
			Plan:     sorted[0],
			Reason:   "current plan infeasible, switch to alternative",
			Unknowns: unknowns,
		}, nil
	}

	// 多个可行备选但缺少评价依据 → 返回候选集，不替用户做决定。
	return &AdaptResult{
		Action:           "candidates",
		Plans:            sorted,
		Unknowns:         unknowns,
		MissingCriterias: []string{"evaluation criteria for alternatives"},
		Reason:           "multiple feasible alternatives, missing evaluation criteria, return candidate set",
	}, nil
}
