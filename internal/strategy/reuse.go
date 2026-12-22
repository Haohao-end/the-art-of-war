package strategy

import (
	"errors"
	"fmt"
)

// Chapter 3 谋攻篇：最优策略与最小代价。
// 不战而屈人之兵，善之善者也。通过复用已有结果，减少不必要的执行。

// StrategicOption 是可选策略。
type StrategicOption interface {
	Effect() int  // 产生效果，须为非负
	Cost() int    // 执行代价，须为非负
	Name() string // 策略名称，便于报告
}

// Direct 是直接攻击策略：一次性投入，效果稳定。
type Direct struct {
	name   string
	effect int
	cost   int
}

// Indirect 是迂回策略：前期准备，后期效果放大。
type Indirect struct {
	name       string
	prepare    int
	baseEffect int
}

// Deceive 是奇袭策略：用较小代价换取不稳定效果。
type Deceive struct {
	name string
	base int
	dev  int
}

// NewDirect 创建直接策略。
func NewDirect(name string, effect, cost int) *Direct {
	if effect < 0 || cost < 0 {
		panic("strategy: strategy effect and cost must be non-negative")
	}
	return &Direct{name: name, effect: effect, cost: cost}
}

func (d *Direct) Effect() int { return d.effect }

func (d *Direct) Cost() int { return d.cost }

func (d *Direct) Name() string { return d.name }

// NewIndirect 创建迂回策略。prepare 是准备代价，baseEffect 是基础效果。
func NewIndirect(name string, prepare, baseEffect int) *Indirect {
	if prepare < 0 || baseEffect < 0 {
		panic("strategy: indirect strategy values must be non-negative")
	}
	return &Indirect{name: name, prepare: prepare, baseEffect: baseEffect}
}

func (i *Indirect) Effect() int { return i.baseEffect }

func (i *Indirect) Cost() int { return i.prepare }

func (i *Indirect) Name() string { return i.name }

// NewDeceive 创建奇袭策略。dev 是额外波动范围。
func NewDeceive(name string, base, dev int) *Deceive {
	if base < 0 || dev < 0 {
		panic("strategy: deceive strategy values must be non-negative")
	}
	return &Deceive{name: name, base: base, dev: dev}
}

func (d *Deceive) Effect() int { return d.base + d.dev }

func (d *Deceive) Cost() int { return 0 }

func (d *Deceive) Name() string { return d.name }

var ErrNoStrategies = errors.New("strategy: no strategies provided")

var ErrUnmetEffect = fmt.Errorf("strategy: no strategy meets the effect requirement")

// Select 选择满足最小效果阈值且代价最低的策略。
func Select(strategies []StrategicOption, minEffect int) (StrategicOption, error) {
	if len(strategies) == 0 {
		return nil, ErrNoStrategies
	}
	var best StrategicOption
	bestCost := -1
	for _, s := range strategies {
		if s.Effect() < minEffect {
			continue
		}
		if best == nil || s.Cost() < bestCost {
			best = s
			bestCost = s.Cost()
		}
	}
	if best == nil {
		return nil, ErrUnmetEffect
	}
	return best, nil
}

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
