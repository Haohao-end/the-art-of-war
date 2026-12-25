//go:build js && wasm

// Package main is the WebAssembly entry point for the Art of War strategic laboratory.
// It registers the `assess` function on the JS global scope so the HTML page can call
// it with a JSON string and receive the same ranking algorithm as the Go CLI.
package main

import (
	"encoding/json"
	"math"
	"syscall/js"

	"github.com/Haohao-end/the-art-of-war/internal/strategy"
)

// assess 是页面端调用评估算法的入口。
// 委托给 strategy 包的真实算法，不做任何 JS 层面的重写。
func assess(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 {
		return nil
	}
	input := args[0].String()

	// 解析为 strategy.Metric 结构，与 CLI 保持一致。
	var optStruct struct {
		Options []struct {
			Name    string            `json:"name"`
			Metrics []strategy.Metric `json:"metrics"`
		} `json:"options"`
	}
	if err := json.Unmarshal([]byte(input), &optStruct); err != nil {
		return err.Error()
	}
	if len(optStruct.Options) == 0 {
		return "assess: empty options"
	}

	scores := make([]struct {
		Name    string
		Overall float64
		Worst   string
		Metrics []struct {
			Name    string
			Contrib float64
		}
	}, 0, len(optStruct.Options))

	for _, opt := range optStruct.Options {
		metrics := make([]strategy.Metric, 0, len(opt.Metrics))
		for _, m := range opt.Metrics {
			metrics = append(metrics, m)
		}

		normalized, err := strategy.Normalize(metrics)
		if err != nil {
			return err.Error()
		}
		overall := 0.0
		worstMetric := ""
		worstVal := math.MaxFloat64
		var metricList []struct {
			Name    string
			Contrib float64
		}
		for _, m := range normalized {
			overall += m.Value
			if m.Value < worstVal {
				worstVal = m.Value
				worstMetric = m.Name
			}
			metricList = append(metricList, struct {
				Name    string
				Contrib float64
			}{Name: m.Name, Contrib: m.Value})
		}
		scores = append(scores, struct {
			Name    string
			Overall float64
			Worst   string
			Metrics []struct {
				Name    string
				Contrib float64
			}
		}{
			Name:    opt.Name,
			Overall: overall,
			Worst:   worstMetric,
			Metrics: metricList,
		})
	}

	// 按 overall 降序。
	for i := 0; i < len(scores); i++ {
		for j := i + 1; j < len(scores); j++ {
			if scores[j].Overall > scores[i].Overall {
				scores[i], scores[j] = scores[j], scores[i]
			}
		}
	}

	ranking := make([]string, len(scores))
	scoresMap := make(map[string]map[string]interface{})
	for i, s := range scores {
		ranking[i] = s.Name
		metricList := make([]map[string]interface{}, 0, len(s.Metrics))
		for _, m := range s.Metrics {
			metricList = append(metricList, map[string]interface{}{
				"name":         m.Name,
				"contribution": m.Contrib,
			})
		}
		scoresMap[s.Name] = map[string]interface{}{
			"overall": s.Overall,
			"metrics": metricList,
			"worst":   s.Worst,
		}
	}

	result := map[string]interface{}{
		"overall":      scores[0].Overall,
		"worst_metric": scores[0].Worst,
		"ranking":      ranking,
		"scores":       scoresMap,
	}
	out, err := json.Marshal(result)
	if err != nil {
		return err.Error()
	}
	return string(out)
}

func main() {
	// Register the assess function on the JS global scope so lab.html can call it.
	js.Global().Set("artOfWar", js.FuncOf(assess))
	// Keep the Go runtime alive (WASM has no traditional main return).
	select {}
}
