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

// ConstraintStatus 是约束的明确满足状态。
type ConstraintStatus int

const (
	// ConstraintSatisfied 明确满足。
	ConstraintSatisfied ConstraintStatus = iota
	// ConstraintViolated 明确违反。
	ConstraintViolated
	// ConstraintUnknown 未知，缺少可判定的观测值。
	ConstraintUnknown
)

// adaptConstraint 按明确语义判断约束状态：
// 观测值缺失 → unknown；显式 "unknown" → unknown；显式 "ok" → satisfied；
// 显式 "violated" → violated；其他字符串 → unknown（不臆断）；
// 数值 >= 0 → satisfied；数值 < 0 → violated。
func adaptConstraint(obs map[string]interface{}, name string) ConstraintStatus {
	v, ok := obs[name]
	if !ok {
		return ConstraintUnknown
	}
	switch value := v.(type) {
	case string:
		switch value {
		case "ok":
			return ConstraintSatisfied
		case "violated":
			return ConstraintViolated
		case "unknown":
			return ConstraintUnknown
		}
		return ConstraintUnknown
	case float64:
		if value >= 0 {
			return ConstraintSatisfied
		}
		return ConstraintViolated
	}
	return ConstraintUnknown
}

// feasibilityStatus 综合当前计划观测结果：unknown 约束按未知处理；
// 任一明确违反 → infeasible；全部明确满足 → feasible。
func feasibilityStatus(obs map[string]interface{}, constraints []string) (infeasible bool, unknowns []string) {
	for _, c := range constraints {
		switch adaptConstraint(obs, c) {
		case ConstraintUnknown:
			unknowns = append(unknowns, c)
		case ConstraintViolated:
			infeasible = true
		}
	}
	return infeasible, unknowns
}

// Adapt 根据明确约束满足状态、方案可行性和评价依据判断。
// 约束未知 → check；当前可行 → continue；不可行 → 筛选可行备选；
// 无可行备选 → stop；多个可行备选但缺少评价依据 → 返回候选集，不替用户做决定。
func Adapt(req AdaptRequest) (*AdaptResult, error) {
	if len(req.ConstraintsChanged) == 0 {
		return &AdaptResult{
			Action: "continue",
			Plan:   req.CurrentPlan,
			Reason: "constraints still satisfied",
		}, nil
	}

	// 只根据明确观测值判断当前计划可行性；缺失不等于可行。
	infeasible, unknowns := feasibilityStatus(req.Observations, req.ConstraintsChanged)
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

	// 只有一个备选时仍必须有明确依据才 switch，不能默认视为可行。
	if len(req.Alternatives) == 1 {
		return &AdaptResult{
			Action:           "candidates",
			Plans:            []string{req.Alternatives[0]},
			Unknowns:         unknowns,
			MissingCriterias: []string{"evaluation criteria for alternative " + req.Alternatives[0]},
			Reason:           "current plan infeasible, one alternative but no evaluation criteria, return candidate set",
		}, nil
	}

	// 多个可行备选但缺少评价依据 → 返回候选集，不替用户做决定。
	sorted := make([]string, len(req.Alternatives))
	copy(sorted, req.Alternatives)
	sort.Strings(sorted)
	return &AdaptResult{
		Action:           "candidates",
		Plans:            sorted,
		Unknowns:         unknowns,
		MissingCriterias: []string{"evaluation criteria for alternatives"},
		Reason:           "multiple feasible alternatives, missing evaluation criteria, return candidate set",
	}, nil
}
