package strategy

import (
	"errors"
	"math"
	"testing"
	"time"
)

func equalFloat(t *testing.T, expected, actual float64) {
	t.Helper()
	if expected != actual && math.Abs(expected-actual) > 1e-6 {
		t.Fatalf("expected %v, got %v", expected, actual)
	}
}

// --- assess.go ---

func TestNormalize(t *testing.T) {
	got, err := Normalize([]Metric{
		{Name: "cost", Weight: 1, Value: 10, BaseLine: 20, Type: "cost"},
		{Name: "speed", Weight: 1, Value: 60, BaseLine: 0, Type: "benefit"},
	})
	if err != nil {
		t.Fatal(err)
	}
	// cost: 1/(1+10)=0.0909, /20=0.004545, *1/2=0.0022727
	// speed: 60 (baseline 0), *1/2=30
	equalFloat(t, 0.333333333, got[0].Value)
	equalFloat(t, 30.0, got[1].Value)
}

func TestNormalizeErrors(t *testing.T) {
	_, err := Normalize(nil)
	if !errors.Is(err, ErrNoMetrics) {
		t.Fatalf("want ErrNoMetrics, got %v", err)
	}
	_, err = Normalize([]Metric{{Weight: -1, Value: 1}})
	if !errors.Is(err, ErrNegativeWeight) {
		t.Fatalf("want ErrNegativeWeight, got %v", err)
	}
	_, err = Normalize([]Metric{{Weight: -1}, {Weight: -1}})
	if !errors.Is(err, ErrNegativeWeight) {
		t.Fatalf("want ErrNegativeWeight, got %v", err)
	}
	_, err = Normalize([]Metric{{Weight: 0, Value: 1}, {Weight: 0, Value: 2}})
	if !errors.Is(err, ErrZeroWeight) {
		t.Fatalf("want ErrZeroWeight, got %v", err)
	}
	// 未知指标类型不得默认为收益型。
	_, err = Normalize([]Metric{{Name: "x", Weight: 1, Value: 1, Type: "bogus"}})
	if !errors.Is(err, ErrUnknownMetricType) {
		t.Fatalf("want ErrUnknownMetricType, got %v", err)
	}
}

func TestWeighedScoresSorted(t *testing.T) {
	got := WeighedScores([]Metric{
		{Name: "low", Weight: 1, Value: 5, Type: "benefit"},
		{Name: "high", Weight: 1, Value: 100, Type: "benefit"},
	})
	if len(got) != 2 || got[0].Name != "high" {
		t.Fatalf("want high first, got %v", got)
	}
}

func TestOverallScore(t *testing.T) {
	score, err := OverallScore([]Metric{
		{Name: "a", Weight: 1, Value: 10, BaseLine: 20, Type: "cost"},
		{Name: "b", Weight: 1, Value: 100, Type: "benefit"},
	})
	if err != nil {
		t.Fatal(err)
	}
	// Normalize weights each by 1/2: cost=(1/11)/20*0.5=0.0022727, benefit=100*0.5=50.
	// OverallScore sums the weighted contributions.
	equalFloat(t, 50.3333333, score)
}

func TestWorstMetric(t *testing.T) {
	name, err := WorstMetric([]Metric{
		{Name: "cost", Weight: 1, Value: 10, BaseLine: 20, Type: "cost"},
		{Name: "speed", Weight: 1, Value: 100, BaseLine: 1, Type: "benefit"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if name != "cost" {
		t.Fatalf("want cost, got %s", name)
	}
}

func TestDecision(t *testing.T) {
	// Benefit-only: good option has score > 0.5.
	score, best, ranking, err := Decision([]Metric{
		{Name: "a", Weight: 1, Value: 100, Type: "benefit"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if best != "a" || ranking[0] != "a" {
		t.Fatalf("want best=ranking[0]=a, got %v %v", best, ranking)
	}
	score, _, _, err = Decision([]Metric{
		{Name: "a", Weight: 1, Value: 0.3, Type: "benefit"},
	})
	if err != nil {
		t.Fatal(err)
	}
	// Decision is now objective: just returns the score.
	equalFloat(t, 0.3, score)
}

func TestCompare(t *testing.T) {
	// 按指标身份对齐：白方 a=10 优于黑方 a=5（收益）。
	res, err := Compare(
		[]Metric{{Name: "a", Weight: 1, Value: 10, Type: "benefit"}},
		[]Metric{{Name: "a", Weight: 1, Value: 5, Type: "benefit"}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if res.Black > res.White {
		t.Fatalf("unexpected compare result %v", res)
	}
	if len(res.ByWhat) != 1 || res.ByWhat[0] != "a" {
		t.Fatalf("want byWhat=[a], got %v", res.ByWhat)
	}
	// 指标身份不同：白方 a、黑方 b，按名字对齐后白方 a 有值、黑方无 a。
	res, err = Compare(
		[]Metric{{Name: "a", Weight: 1, Value: 10, Type: "benefit"}},
		[]Metric{{Name: "b", Weight: 1, Value: 5, Type: "benefit"}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if res.Black > res.White {
		t.Fatalf("unexpected compare result %v", res)
	}
	_, err = Compare([]Metric{{Name: "a", Weight: 1, Value: 1}}, nil)
	if !errors.Is(err, ErrLengthMismatch) {
		t.Fatalf("want ErrLengthMismatch, got %v", err)
	}
}

func TestDominant(t *testing.T) {
	// 同指标身份：收益 10 > 5，白方占优。
	if !Dominant(
		[]Metric{{Name: "a", Weight: 1, Value: 10, BaseLine: 1, Type: "benefit"}},
		[]Metric{{Name: "a", Weight: 1, Value: 5, BaseLine: 1, Type: "benefit"}},
	) {
		t.Fatal("expected dominant")
	}
	// 指标身份不同（数组位置相同但名字不同）：不知道另一方的指标，不能判定占优。
	if Dominant(
		[]Metric{{Name: "a", Weight: 1, Value: 10, BaseLine: 1, Type: "benefit"}},
		[]Metric{{Name: "b", Weight: 1, Value: 5, BaseLine: 1, Type: "benefit"}},
	) {
		t.Fatal("expected not dominant for different metric names")
	}
	// 成本型：值越小越好；白方 5 优于黑方 10。
	if !Dominant(
		[]Metric{{Name: "cost", Weight: 1, Value: 5, BaseLine: 1, Type: "cost"}},
		[]Metric{{Name: "cost", Weight: 1, Value: 10, BaseLine: 1, Type: "cost"}},
	) {
		t.Fatal("expected dominant for lower cost")
	}
	if Dominant(
		[]Metric{{Name: "cost", Weight: 1, Value: 10, BaseLine: 1, Type: "cost"}},
		[]Metric{{Name: "cost", Weight: 1, Value: 5, BaseLine: 1, Type: "cost"}},
	) {
		t.Fatal("expected not dominant for higher cost")
	}
}

// --- adapt.go ---

func TestAdaptContinue(t *testing.T) {
	res, err := Adapt(AdaptRequest{
		CurrentPlan:        "A",
		Alternatives:       []string{"B", "C"},
		ConstraintsChanged: []string{},
		Observations:       map[string]interface{}{},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != "continue" || res.Plan != "A" {
		t.Fatalf("want continue A, got %+v", res)
	}
}

func TestAdaptFeasibleCurrent(t *testing.T) {
	// 观测值 ok，当前计划可行 → continue。
	res, err := Adapt(AdaptRequest{
		CurrentPlan:        "A",
		Alternatives:       []string{"B", "C"},
		ConstraintsChanged: []string{"latency"},
		Observations:       map[string]interface{}{"latency": "ok"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != "continue" || res.Plan != "A" {
		t.Fatalf("want continue A, got %+v", res)
	}
}

func TestAdaptUnknownConstraints(t *testing.T) {
	// 约束观测值 unknown → 先核对状态。
	res, err := Adapt(AdaptRequest{
		CurrentPlan:        "A",
		Alternatives:       []string{"B"},
		ConstraintsChanged: []string{"latency"},
		Observations:       map[string]interface{}{"latency": "unknown"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != "check" {
		t.Fatalf("want check, got %+v", res)
	}
	if len(res.Unknowns) != 1 || res.Unknowns[0] != "latency" {
		t.Fatalf("want unknowns [latency], got %v", res.Unknowns)
	}
}

func TestAdaptCandidatesSet(t *testing.T) {
	// 当前不可行 + 多个可行备选 + 缺评价依据 → 候选集。
	// 注意：观察值必须是显式约束状态（violated），而不是任意数值。
	res, err := Adapt(AdaptRequest{
		CurrentPlan:        "A",
		Alternatives:       []string{"C", "B"},
		ConstraintsChanged: []string{"latency"},
		Observations:       map[string]interface{}{"latency": "violated"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != "candidates" {
		t.Fatalf("want candidates, got %+v", res)
	}
	if len(res.Plans) != 2 || res.Plans[0] != "B" || res.Plans[1] != "C" {
		t.Fatalf("want plans [B C], got %v", res.Plans)
	}
	if len(res.MissingCriterias) == 0 {
		t.Fatal("want missing_criteria for multiple candidates")
	}
}

func TestAdaptSwitchSingle(t *testing.T) {
	// 当前不可行且恰一个备选：缺少评价依据，不能默认视为可行，返回候选集。
	res, err := Adapt(AdaptRequest{
		CurrentPlan:        "A",
		Alternatives:       []string{"B"},
		ConstraintsChanged: []string{"latency"},
		Observations:       map[string]interface{}{"latency": "violated"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != "candidates" || len(res.Plans) != 1 || res.Plans[0] != "B" {
		t.Fatalf("want candidates [B], got %+v", res)
	}
	if len(res.MissingCriterias) == 0 {
		t.Fatal("want missing_criteria for the single alternative")
	}
}

func TestAdaptNoFirstItemBias(t *testing.T) {
	// 当前不可行、多个备选且无评价依据 → 候选集按字典序展示，不偏袒第一个。
	res, err := Adapt(AdaptRequest{
		CurrentPlan:        "A",
		Alternatives:       []string{"B", "A"},
		ConstraintsChanged: []string{"latency"},
		Observations:       map[string]interface{}{"latency": "violated"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != "candidates" {
		t.Fatalf("want candidates, got %+v", res)
	}
	if len(res.Plans) != 2 || res.Plans[0] != "A" || res.Plans[1] != "B" {
		t.Fatalf("want plans [A B], got %v", res.Plans)
	}
}

func TestAdaptObsTypeSatisfaction(t *testing.T) {
	// "ok" 是显式满足，不能误判为违反。
	res, err := Adapt(AdaptRequest{
		CurrentPlan:        "A",
		Alternatives:       []string{"B"},
		ConstraintsChanged: []string{"latency"},
		Observations:       map[string]interface{}{"latency": "ok"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != "continue" || res.Plan != "A" {
		t.Fatalf("want continue A for explicit ok, got %+v", res)
	}
}

func TestAdaptNoFeasible(t *testing.T) {
	// 当前不可行且无备选 → stop。
	res, err := Adapt(AdaptRequest{
		CurrentPlan:        "A",
		Alternatives:       []string{},
		ConstraintsChanged: []string{"latency"},
		Observations:       map[string]interface{}{"latency": "violated"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != "stop" {
		t.Fatalf("want stop, got %+v", res)
	}
}

// --- recover.go ---

func TestBackoffOverflowSafe(t *testing.T) {
	// Backoff 有明确上限（128ms），不会因大 attempts 造成负等待时间。
	d1 := Backoff(100)
	d2 := Backoff(200)
	if d1 <= 0 || d2 <= 0 {
		t.Fatalf("Backoff must be positive, got %v %v", d1, d2)
	}
	if d1 != d2 {
		t.Fatalf("Backoff should saturate at 128ms, got %v %v", d1, d2)
	}
	if d1 > 128*time.Millisecond {
		t.Fatalf("Backoff should stay <= 128ms, got %v", d1)
	}
	if int(d1) < 0 {
		t.Fatalf("Backoff must not overflow to negative, got %v", d1)
	}
}

func TestBackoffGrowing(t *testing.T) {
	d1 := Backoff(1)
	d2 := Backoff(2)
	if d1 >= d2 {
		t.Fatalf("Backoff should grow with attempts, got %v %v", d1, d2)
	}
}

func TestRecover(t *testing.T) {
	res, err := Recover(Transient, 0, 3)
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != "retry" || !res.Retry {
		t.Fatalf("want retry, got %+v", res)
	}
	res, err = Recover(Transient, 5, 3)
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != "stop" || !res.Stop {
		t.Fatalf("want stop, got %+v", res)
	}
	res, err = Recover(Permanent, 0, 3)
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != "switch" || !res.Stop {
		t.Fatalf("want switch+stop, got %+v", res)
	}
	res, err = Recover(Unknown, 0, 3)
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != "check" {
		t.Fatalf("want check, got %+v", res)
	}
	if _, err := Recover(FailureKind("bogus"), 0, 3); err == nil || !errors.Is(err, ErrUnknownFailureKind) {
		t.Fatalf("want ErrUnknownFailureKind, got %v", err)
	}
	if _, err := Recover(Transient, -1, 3); err == nil || !errors.Is(err, ErrNegativeAttempts) {
		t.Fatalf("want ErrNegativeAttempts, got %v", err)
	}
	if _, err := Recover(Transient, 0, -1); err == nil || !errors.Is(err, ErrNegativeBudget) {
		t.Fatalf("want ErrNegativeBudget, got %v", err)
	}
}

// --- reuse.go ---

func TestSetCover(t *testing.T) {
	res, err := SetCover(
		[]string{"auth", "db"},
		[]ImplementationCapability{
			{Name: "sdk", Capabilities: []string{"auth", "cache"}},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Missing) != 1 || res.Missing[0] != "db" {
		t.Fatalf("want missing [db], got %v", res.Missing)
	}
	if _, err := SetCover(nil, nil); err == nil || !errors.Is(err, ErrEmptyRequirement) {
		t.Fatalf("want ErrEmptyRequirement, got %v", err)
	}
}

// --- topology.go ---

func TestGraph(t *testing.T) {
	g := NewGraph()
	g.AddNode("a")
	g.AddNode("b")
	g.AddEdge("a", "b")
	if g.HasCycle() {
		t.Fatal("expected no cycle")
	}
	sort, err := g.TopoSort()
	if err != nil {
		t.Fatal(err)
	}
	if len(sort) != 2 {
		t.Fatalf("want 2, got %v", sort)
	}
	if !g.Connected() {
		t.Fatal("expected connected")
	}
	// Adding b->a creates a cycle.
	g.AddEdge("b", "a")
	if !g.HasCycle() {
		t.Fatal("expected cycle")
	}
	if _, err := g.TopoSort(); err == nil {
		t.Fatal("expected error")
	}
	nodes := g.Nodes()
	if len(nodes) != 2 {
		t.Fatalf("want 2 nodes, got %v", nodes)
	}
	edges := g.Edges()
	if len(edges) != 2 {
		t.Fatalf("want 2 edges, got %v", edges)
	}
}

// --- impact.go ---

func TestImpact(t *testing.T) {
	res, err := Impact([]string{"a", "b", "c"}, []struct{ From, To string }{
		{From: "a", To: "b"},
		{From: "b", To: "c"},
	}, "a")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Direct) != 1 || res.Direct[0] != "b" {
		t.Fatalf("want direct [b], got %v", res.Direct)
	}
	if len(res.Indirect) != 1 || res.Indirect[0] != "c" {
		t.Fatalf("want indirect [c], got %v", res.Indirect)
	}
	if _, err := Impact([]string{"a"}, nil, ""); err == nil || !errors.Is(err, ErrEmptyChange) {
		t.Fatalf("want ErrEmptyChange, got %v", err)
	}
	if _, err := Impact([]string{"a"}, nil, "z"); err == nil || !errors.Is(err, ErrUnknownNode) {
		t.Fatalf("want ErrUnknownNode, got %v", err)
	}
}

// --- investigate.go ---

func TestInvestigate(t *testing.T) {
	res, err := Investigate(
		"safe?",
		[]string{"disk", "memory"},
		[]EvidenceSource{
			{Name: "host", Related: "disk", Value: "ok"},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if res.Confidence {
		t.Fatalf("want not confident (has gap), got %v", res.Confidence)
	}
	if len(res.Gaps) != 1 || res.Gaps[0].Question != "memory" {
		t.Fatalf("want gap memory, got %v", res.Gaps)
	}
	res, err = Investigate(
		"safe?",
		[]string{"disk"},
		[]EvidenceSource{
			{Name: "h1", Related: "disk", Value: "ok"},
			{Name: "h2", Related: "disk", Value: "fail"},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	// Two distinct values for the same requirement counts as contradiction.
	if len(res.Contrad) != 1 {
		t.Fatalf("want contradiction, got %v", res.Contrad)
	}
	if _, err := Investigate("", []string{"disk"}, nil); err == nil || !errors.Is(err, ErrEmptyQuestion) {
		t.Fatalf("want ErrEmptyQuestion, got %v", err)
	}
	if _, err := Investigate("q?", nil, nil); err == nil || !errors.Is(err, ErrEmptyRequirement) {
		t.Fatalf("want ErrEmptyRequirement, got %v", err)
	}
}

func TestVerifyEvidence(t *testing.T) {
	m := VerifyEvidence([]EvidenceSource{
		{Name: "h", Related: "disk", Value: "ok"},
		{Name: "h", Related: "net", Value: "ok"},
	})
	if len(m["h"]) != 2 {
		t.Fatalf("want 2, got %v", m["h"])
	}
}
