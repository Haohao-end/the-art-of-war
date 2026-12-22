package strategy

import (
	"errors"
	"time"
)

// Chapter 13 用间篇：信息与反馈。
// 先知者，不可取于鬼神。根据可靠证据识别缺口和矛盾。

// EvidenceSource 是信息来源。
type EvidenceSource struct {
	Name    string
	AtTime  time.Time
	Value   string
	Related string
}

// Gap 是需要补充的信息。
type Gap struct {
	Question string
	Evidence []string
}

// InvestigateResult 是信息核查结果。
type InvestigateResult struct {
	Confident bool
	Gaps      []Gap
	Contrad   []string
	Actions   []string
}

// Investigate 识别证据缺口、矛盾和待核实事项。
func Investigate(question string, needed []string, evidence []EvidenceSource) (*InvestigateResult, error) {
	if question == "" {
		return nil, ErrEmptyQuestion
	}
	if len(needed) == 0 {
		return nil, ErrEmptyRequirement
	}
	available := make(map[string][]EvidenceSource)
	for _, e := range evidence {
		available[e.Related] = append(available[e.Related], e)
	}
	var gaps []Gap
	var contradictions []string
	var actions []string
	for _, req := range needed {
		if ev, ok := available[req]; ok && len(ev) > 0 {
			seen := map[string]bool{}
			first := true
			for _, e := range ev {
				if seen[e.Value] {
					continue
				}
				seen[e.Value] = true
				if first {
					first = false
					actions = append(actions, "verify "+req)
					continue
				}
				contradictions = append(contradictions, req)
			}
		} else {
			gaps = append(gaps, Gap{Question: req, Evidence: []string{}})
		}
	}
	confident := len(contradictions) == 0
	if gaps == nil {
		gaps = []Gap{}
	}
	if contradictions == nil {
		contradictions = []string{}
	}
	if actions == nil {
		actions = []string{}
	}
	return &InvestigateResult{
		Confident: confident,
		Gaps:      gaps,
		Contrad:   contradictions,
		Actions:   actions,
	}, nil
}

var ErrEmptyQuestion = errors.New("strategy: empty question")

// VerifyEvidence 按来源名称分组。
func VerifyEvidence(evidence []EvidenceSource) map[string][]EvidenceSource {
	result := map[string][]EvidenceSource{}
	for _, e := range evidence {
		result[e.Name] = append(result[e.Name], e)
	}
	return result
}
