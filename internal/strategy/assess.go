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

// Normalize 将度量归一化后加权。权重须非负，总权须为正。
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
		norm := m.Value
		if m.Type == "cost" {
			if m.Value != 0 {
				norm = 1.0 / m.Value
			}
		}
		if m.BaseLine != 0 {
			norm = norm / m.BaseLine
		}
		result = append(result, Metric{
			Name:  m.Name,
			Value: norm * m.Weight / totalWeight,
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

// Dominant 检查一方是否在所有度量上都优于另一方。
func Dominant(white, black []Metric) bool {
	if len(white) != len(black) || len(white) == 0 {
		return false
	}
	for i := range white {
		var wVal, bVal float64
		if white[i].BaseLine != 0 {
			wVal = white[i].Value / white[i].BaseLine
		}
		if black[i].BaseLine != 0 {
			bVal = black[i].Value / black[i].BaseLine
		}
		if wVal <= bVal {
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
func Compare(white, black []Metric) (CompareResult, error) {
	if len(white) != len(black) || len(white) == 0 {
		return CompareResult{}, ErrLengthMismatch
	}
	wScore, err := OverallScore(white)
	if err != nil {
		return CompareResult{}, err
	}
	bScore, err := OverallScore(black)
	if err != nil {
		return CompareResult{}, err
	}
	var byWhat []string
	for i := range white {
		var wVal, bVal float64
		if white[i].BaseLine != 0 {
			wVal = white[i].Value / white[i].BaseLine
		}
		if black[i].BaseLine != 0 {
			bVal = black[i].Value / black[i].BaseLine
		}
		if math.Abs(wVal-bVal) > 1e-9 {
			byWhat = append(byWhat, white[i].Name)
		}
	}
	return CompareResult{White: wScore, Black: bScore, ByWhat: byWhat}, nil
}

// Decision 返回决策建议。score >= 0.7 可战，>= 0.4 待观，否则可避。
func Decision(metrics []Metric) (string, error) {
	score, err := OverallScore(metrics)
	if err != nil {
		return "", err
	}
	switch {
	case score >= 0.7:
		return "可战", nil
	case score >= 0.4:
		return "待观", nil
	default:
		return "可避", nil
	}
}
