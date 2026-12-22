package strategy

// Chapter 3 谋攻篇：最优策略与最小代价。
// 不战而屈人之兵，善之善者也。通过复用已有结果，减少不必要的执行。

// ImplementationCapability 是已有实现及其提供的能力。
type ImplementationCapability struct {
	Name         string
	Capabilities []string
}

// SetCoverResult 是能力复用分析结果。
type SetCoverResult struct {
	Covered    []string
	Missing    []string
	Candidates []string
	Note       string
}

// SetCover 用已有实现做集合覆盖，识别复用机会。
// 贪心近似：每步选覆盖最多未满足需求的实现。
func SetCover(requirements []string, implementations []ImplementationCapability) (*SetCoverResult, error) {
	if len(requirements) == 0 {
		return nil, ErrEmptyRequirement
	}
	needed := make(map[string]bool)
	for _, r := range requirements {
		needed[r] = true
	}
	covered := make(map[string]bool)
	var candidates []string
	// 每步选覆盖最多未满足需求的实现
	for len(needed) > 0 {
		var best ImplementationCapability
		bestCover := 0
		for _, impl := range implementations {
			cover := 0
			for _, cap := range impl.Capabilities {
				if needed[cap] {
					cover++
				}
			}
			if cover > bestCover {
				best = impl
				bestCover = cover
			}
		}
		if bestCover == 0 {
			break
		}
		candidates = append(candidates, best.Name)
		for _, cap := range best.Capabilities {
			if needed[cap] {
				covered[cap] = true
				delete(needed, cap)
			}
		}
	}
	for req := range needed {
		covered[req] = false
	}
	var missing []string
	for _, req := range requirements {
		if !covered[req] {
			missing = append(missing, req)
		}
	}
	return &SetCoverResult{
		Covered:    collectCovered(requirements, covered),
		Missing:    missing,
		Candidates: candidates,
		Note:       "greedy approximate set cover",
	}, nil
}

func collectCovered(requirements []string, covered map[string]bool) []string {
	var result []string
	for _, req := range requirements {
		if covered[req] {
			result = append(result, req)
		}
	}
	return result
}
