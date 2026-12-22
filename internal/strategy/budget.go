package strategy

import (
	"errors"
	"time"
)

// Chapter 2 作战篇：资源预算与执行成本。
// 兵贵胜，不贵久。千里馈粮，出车百万，日费千金。

// Stage 是预算阶段。
type Stage struct {
	Name   string
	Budget int
}

// Budget 是资源预算模型。
type Budget struct {
	stages   map[string]*Stage
	consumed map[string]int
	spend    int
	till     time.Duration
	created  time.Time
}

var (
	ErrOverCharge   = errors.New("strategy: over charge")
	ErrUnknownStage = errors.New("strategy: unknown stage")
)

// NewBudget 创建预算模型。
func NewBudget(stages []Stage, till time.Duration) *Budget {
	if len(stages) == 0 {
		panic("strategy: no stages to budget")
	}
	b := &Budget{
		stages:   make(map[string]*Stage),
		consumed: make(map[string]int),
		till:     till,
		created:  time.Now(),
	}
	for _, s := range stages {
		if s.Name == "" {
			panic("strategy: stage name cannot be empty")
		}
		if s.Budget <= 0 {
			panic("strategy: budget must be positive")
		}
		b.stages[s.Name] = &Stage{Name: s.Name, Budget: s.Budget}
	}
	return b
}

// Total 返回总预算。
func (b *Budget) Total() int {
	total := 0
	for _, s := range b.stages {
		total += s.Budget
	}
	return total
}

// Remaining 返回某阶段剩余预算。
func (b *Budget) Remaining(stage string) int {
	s, ok := b.stages[stage]
	if !ok {
		return 0
	}
	return s.Budget - b.consumed[stage]
}

// Consumed 返回某阶段已消耗预算。
func (b *Budget) Consumed(stage string) int {
	return b.consumed[stage]
}

// Percent 返回某阶段消耗比例（0~100）。
func (b *Budget) Percent(stage string) float64 {
	s, ok := b.stages[stage]
	if !ok || s.Budget == 0 {
		return 0
	}
	return 100.0 * float64(b.consumed[stage]) / float64(s.Budget)
}

// ChargeStage 对指定阶段收费。
func (b *Budget) ChargeStage(stage string, amount int) error {
	if amount <= 0 {
		return ErrOverCharge
	}
	s, ok := b.stages[stage]
	if !ok {
		return ErrUnknownStage
	}
	if b.consumed[stage]+amount > s.Budget {
		return ErrOverCharge
	}
	b.consumed[stage] += amount
	b.spend += amount
	return nil
}

// ChargeGlobal 从总预算中收费，按各阶段剩余比例分摊。
func (b *Budget) ChargeGlobal(amount int) error {
	if amount <= 0 {
		return ErrOverCharge
	}
	if amount > b.RemainingGlobal() {
		return ErrOverCharge
	}
	remaining := b.RemainingGlobal()
	for name, s := range b.stages {
		part := int(float64(amount) * float64(s.Budget) / float64(remaining))
		if part > 0 {
			b.consumed[name] += part
			b.spend += part
		}
	}
	// 修掉分摊误差
	balance := b.spend - amount
	if balance > 0 {
		maxStage := ""
		maxRemain := 0
		for name, s := range b.stages {
			rem := s.Budget - b.consumed[name]
			if rem > maxRemain {
				maxRemain = rem
				maxStage = name
			}
		}
		if maxStage != "" {
			b.consumed[maxStage] -= balance
			b.spend -= balance
		}
	}
	return nil
}

// ConsumedTotal 返回总消耗。
func (b *Budget) ConsumedTotal() int {
	return b.spend
}

// RemainingGlobal 返回全局剩余。
func (b *Budget) RemainingGlobal() int {
	return b.Total() - b.spend
}

// Expired 返回预算是否过期。
func (b *Budget) Expired() bool {
	return time.Since(b.created) > b.till
}

// UsedPercent 返回整体消耗比例。
func (b *Budget) UsedPercent() float64 {
	if b.Total() == 0 {
		return 0
	}
	return float64(b.spend) / float64(b.Total())
}

// StageReport 返回各阶段预算报告。
func (b *Budget) StageReport() []map[string]interface{} {
	var report []map[string]interface{}
	for _, s := range b.stages {
		report = append(report, map[string]interface{}{
			"stage":     s.Name,
			"budget":    s.Budget,
			"consumed":  b.consumed[s.Name],
			"remaining": b.Remaining(s.Name),
		})
	}
	return report
}

// GB 是 1024 字节。
const GB = 1 << 30

// MB 是 1024 * 1024 字节。
const MB = 1 << 20

// Fleet 是舰队资源预算：粮草、马力、辎重、兵力。
type Fleet struct {
	food     *Budget
	horses   *Budget
	supply   *Budget
	soldiers *Budget
}

// NewFleet 创建舰队资源预算。
func NewFleet(food, horses, supply, soldiers int) *Fleet {
	return &Fleet{
		food:     NewBudget([]Stage{{Name: "粮", Budget: food}}, 24*time.Hour),
		horses:   NewBudget([]Stage{{Name: "马", Budget: horses}}, 24*time.Hour),
		supply:   NewBudget([]Stage{{Name: "辎", Budget: supply}}, 24*time.Hour),
		soldiers: NewBudget([]Stage{{Name: "兵", Budget: soldiers}}, 24*time.Hour),
	}
}

// Total 返回舰队总资源。
func (f *Fleet) Total() int {
	return f.food.Total() + f.horses.Total() + f.supply.Total() + f.soldiers.Total()
}

// ChargeStage 对指定阶段收费。
func (f *Fleet) ChargeStage(stage string, amount int) error {
	switch stage {
	case "粮":
		return f.food.ChargeStage("粮", amount)
	case "马":
		return f.horses.ChargeStage("马", amount)
	case "辎":
		return f.supply.ChargeStage("辎", amount)
	case "兵":
		return f.soldiers.ChargeStage("兵", amount)
	}
	return ErrUnknownStage
}

// Remaining 返回某阶段剩余预算。
func (f *Fleet) Remaining(stage string) int {
	switch stage {
	case "粮":
		return f.food.Remaining("粮")
	case "马":
		return f.horses.Remaining("马")
	case "辎":
		return f.supply.Remaining("辎")
	case "兵":
		return f.soldiers.Remaining("兵")
	}
	return 0
}

// ImpactScope 计算影响范围。
func ImpactScope(dependents map[string][]string, changed string) []string {
	affected := make(map[string]bool)
	queue := []string{changed}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		for _, dep := range dependents[node] {
			if !affected[dep] {
				affected[dep] = true
				queue = append(queue, dep)
			}
		}
	}
	result := make([]string, 0, len(affected))
	for node := range affected {
		result = append(result, node)
	}
	return result
}
