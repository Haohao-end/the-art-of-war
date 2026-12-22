package strategy

import (
	"math"
	"sort"
)

// Chapter 1 始计篇：决策评估。
// 多算胜，少算不胜。五事七因，万物基于度量。

// Metric 是可度量的维度。
type Metric struct {
	Name     string
	Weight   float64
	Value    float64
	BaseLine float64
	Type     string // benefit 或 cost
}

// benefitScore 是收益度量的归属值。
// baseline>0 时取相对值 value/baseline（单位无关，>1 表示优于基线）。
func benefitScore(value, baseline float64) float64 {
	if baseline > 0 {
		return value / baseline
	}
	return value
}

// costScore 是成本度量的归属值：value=0 时为最好(1.0)，value 越大越差。
// baseline>0 时取 1/(1+value/baseline)，单位无关且避免除以零。
func costScore(value, baseline float64) float64 {
	if baseline > 0 {
		return 1.0 / (1.0 + value/baseline)
	}
	return 1.0 / (1.0 + value)
}

// Normalize 将度量归一化后加权。权重须非负，总权须为正。
// benefit 类型用 benefitScore，cost 类型用 costScore；两者均经权重归一。
func Normalize(metrics []Metric) ([]Metric, error) {
	if len(metrics) == 0 {
		return nil, ErrNoMetrics
	}
	var totalWeight float64
	for _, m := range metrics {
		if m.Weight < 0 {
			return nil, ErrNegativeWeight
		}
		totalWeight += m.Weight
	}
	if totalWeight == 0 {
		return nil, ErrZeroWeight
	}
	result := make([]Metric, 0, len(metrics))
	for _, m := range metrics {
		var score float64
		switch m.Type {
		case "cost":
			score = costScore(m.Value, m.BaseLine)
		case "benefit":
			score = benefitScore(m.Value, m.BaseLine)
		default:
			return nil, ErrUnknownMetricType
		}
		result = append(result, Metric{
			Name:  m.Name,
			Value: score * m.Weight / totalWeight,
		})
	}
	return result, nil
}

// WeighedScores 返回加权得分，按得分降序排列。
func WeighedScores(metrics []Metric) []Metric {
	result, err := Normalize(metrics)
	if err != nil {
		return nil
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Value > result[j].Value
	})
	return result
}

// OverallScore 返回整体得分。
func OverallScore(metrics []Metric) (float64, error) {
	normalized, err := Normalize(metrics)
	if err != nil {
		return 0, err
	}
	var total float64
	for _, m := range normalized {
		total += m.Value
	}
	return total, nil
}

// WorstMetric 返回最差度量名称。
func WorstMetric(metrics []Metric) (string, error) {
	scores := WeighedScores(metrics)
	if len(scores) == 0 {
		return "", ErrNoMetrics
	}
	return scores[len(scores)-1].Name, nil
}

// scoreMetric 按类型计算单一度量的归属值（direction-aware：成本越低越好，收益越高越好）。
func scoreMetric(m Metric) float64 {
	switch m.Type {
	case "cost":
		return costScore(m.Value, m.BaseLine)
	case "benefit":
		return benefitScore(m.Value, m.BaseLine)
	}
	return 0
}

// Dominant 检查一方是否在所有度量上都优于另一方。
// 按指标身份（Name）对齐，而不是按数组位置；方向由类型决定。
func Dominant(white, black []Metric) bool {
	if len(white) == 0 {
		return false
	}
	wByName := map[string]Metric{}
	for _, m := range white {
		wByName[m.Name] = m
	}
	for _, b := range black {
		w, ok := wByName[b.Name]
		if !ok || scoreMetric(w) <= scoreMetric(b) {
			return false
		}
	}
	return true
}

// CompareResult 是两方对比的结果。
type CompareResult struct {
	White  float64
	Black  float64
	ByWhat []string
}

// Compare 对双方进行对比评估。
// 按指标身份（Name）对齐双方；byWhat 列出评估结果不同的指标。
func Compare(white, black []Metric) (CompareResult, error) {
	if len(white) != len(black) || len(white) == 0 {
		return CompareResult{}, ErrLengthMismatch
	}
	wByName := map[string]Metric{}
	bByName := map[string]Metric{}
	for _, m := range white {
		wByName[m.Name] = m
	}
	for _, m := range black {
		bByName[m.Name] = m
	}
	var byWhat []string
	var wScore, bScore float64
	seen := map[string]bool{}
	for _, m := range white {
		seen[m.Name] = true
		w := scoreMetric(m)
		b := scoreMetric(bByName[m.Name])
		if math.Abs(w-b) > 1e-9 {
			byWhat = append(byWhat, m.Name)
		}
		wScore += w
		bScore += b
	}
	for _, m := range black {
		if !seen[m.Name] {
			byWhat = append(byWhat, m.Name)
			bScore += scoreMetric(m)
		}
	}
	if byWhat == nil {
		byWhat = []string{}
	}
	return CompareResult{White: wScore, Black: bScore, ByWhat: byWhat}, nil
}

// Decision 返回客观评估结果：整体得分、最优度量与排序。
// 固定阈值（如 0.7 可战）依赖领域偏好，不在算法层硬编码；
// 需要分类的用户可自己按阈值判断，或使用 OptionalThresholds。
func Decision(metrics []Metric) (float64, string, []string, error) {
	scores, err := Normalize(metrics)
	if err != nil {
		return 0, "", nil, err
	}
	sort.Slice(scores, func(i, j int) bool {
		return scores[i].Value > scores[j].Value
	})
	overall := 0.0
	for _, m := range scores {
		overall += m.Value
	}
	ranking := make([]string, len(scores))
	for i, m := range scores {
		ranking[i] = m.Name
	}
	return overall, ranking[0], ranking, nil
}
