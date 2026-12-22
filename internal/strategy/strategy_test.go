package strategy

import (
	"context"
	"errors"
	"math"
	"sync"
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
	_, err = Compare([]Metric{{Name: "a", Weight: 1, Value: 1}}, nil)
	if !errors.Is(err, ErrLengthMismatch) {
		t.Fatalf("want ErrLengthMismatch, got %v", err)
	}
}

func TestDominant(t *testing.T) {
	if !Dominant(
		[]Metric{{Name: "a", Weight: 1, Value: 10, BaseLine: 1, Type: "benefit"}},
		[]Metric{{Name: "a", Weight: 1, Value: 5, BaseLine: 1, Type: "benefit"}},
	) {
		t.Fatal("expected dominant")
	}
	if Dominant(
		[]Metric{{Name: "a", Weight: 1, Value: 5, BaseLine: 1, Type: "benefit"}},
		[]Metric{{Name: "a", Weight: 1, Value: 10, BaseLine: 1, Type: "benefit"}},
	) {
		t.Fatal("expected not dominant")
	}
}

// --- budget.go ---

func TestBudgetBasic(t *testing.T) {
	b := NewBudget([]Stage{{Name: "dev", Budget: 10}}, time.Hour)
	if b.Total() != 10 {
		t.Fatalf("want 10, got %d", b.Total())
	}
	if err := b.ChargeStage("dev", 3); err != nil {
		t.Fatal(err)
	}
	if b.Remaining("dev") != 7 {
		t.Fatalf("want 7, got %d", b.Remaining("dev"))
	}
	if b.Consumed("dev") != 3 {
		t.Fatalf("want 3, got %d", b.Consumed("dev"))
	}
	if b.ConsumedTotal() != 3 {
		t.Fatalf("want 3, got %d", b.ConsumedTotal())
	}
	if b.RemainingGlobal() != 7 {
		t.Fatalf("want 7, got %d", b.RemainingGlobal())
	}
	if b.Percent("dev") != 30.0 {
		t.Fatalf("want 30, got %v", b.Percent("dev"))
	}
}

func TestBudgetErrors(t *testing.T) {
	b := NewBudget([]Stage{{Name: "dev", Budget: 10}}, time.Hour)
	if err := b.ChargeStage("dev", 0); !errors.Is(err, ErrOverCharge) {
		t.Fatalf("want ErrOverCharge for zero charge, got %v", err)
	}
	if err := b.ChargeStage("dev", 11); !errors.Is(err, ErrOverCharge) {
		t.Fatalf("want ErrOverCharge for overcharge, got %v", err)
	}
	if err := b.ChargeStage("unknown", 1); !errors.Is(err, ErrUnknownStage) {
		t.Fatalf("want ErrUnknownStage, got %v", err)
	}
}

func TestFleet(t *testing.T) {
	f := NewFleet(100, 50, 200, 300)
	if f.Total() != 650 {
		t.Fatalf("want 650, got %d", f.Total())
	}
	if err := f.ChargeStage("粮", 10); err != nil {
		t.Fatal(err)
	}
	if f.Remaining("粮") != 90 {
		t.Fatalf("want 90, got %d", f.Remaining("粮"))
	}
	if err := f.ChargeStage("unknown", 1); !errors.Is(err, ErrUnknownStage) {
		t.Fatalf("want ErrUnknownStage, got %v", err)
	}
}

func TestImpactScope(t *testing.T) {
	deps := map[string][]string{
		"a": {"b", "c"},
		"b": {"d"},
	}
	got := ImpactScope(deps, "a")
	if len(got) != 3 {
		t.Fatalf("want 3 affected, got %v", got)
	}
}

// --- conflicts.go ---

func TestStore(t *testing.T) {
	s := NewStore()
	if _, err := s.Get("key"); !errors.Is(err, ErrKeyNotFound) {
		t.Fatalf("want ErrKeyNotFound, got %v", err)
	}
	s.Set("key", 1)
	v, err := s.Get("key")
	if err != nil {
		t.Fatal(err)
	}
	if v != 1 {
		t.Fatalf("want 1, got %d", v)
	}
	if err := s.Del("key"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get("key"); !errors.Is(err, ErrKeyNotFound) {
		t.Fatalf("want ErrKeyNotFound, got %v", err)
	}
	keys := s.Keys()
	if len(keys) != 0 {
		t.Fatalf("want empty keys, got %v", keys)
	}
	s.Set("k", 1)
	snap := s.Snapshot()
	if len(snap) != 1 || snap["k"] != 1 {
		t.Fatalf("unexpected snapshot %v", snap)
	}
	s.Reset()
	if len(s.Keys()) != 0 {
		t.Fatalf("want empty after reset")
	}
	m := Merge(NewStore(), NewStore())
	if m == nil {
		t.Fatal("merged store nil")
	}
}

func TestCounterRace(t *testing.T) {
	c := NewCounter()
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Inc()
		}()
	}
	wg.Wait()
	if c.Val() != 100 {
		t.Fatalf("want 100, got %d", c.Val())
	}
}

func TestSharedVar(t *testing.T) {
	sv := NewSharedVar()
	sv.Set(42)
	if sv.Get() != 42 {
		t.Fatalf("want 42, got %d", sv.Get())
	}
	if !sv.CompareAndSwap(42, 1) {
		t.Fatal("expected CAS success")
	}
	if sv.Get() != 1 {
		t.Fatalf("want 1, got %d", sv.Get())
	}
	if sv.CompareAndSwap(42, 1) {
		t.Fatal("expected CAS failure")
	}
}

func TestCASCounterRace(t *testing.T) {
	c := NewCASCounter()
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Inc()
		}()
	}
	wg.Wait()
	if c.Val() != 100 {
		t.Fatalf("want 100, got %d", c.Val())
	}
}

// --- guard.go ---

func TestMachineTransitions(t *testing.T) {
	m := NewMachine()
	if err := m.Start(); err != nil {
		t.Fatal(err)
	}
	if !m.IsRunning() {
		t.Fatal("expected running")
	}
	if err := m.Process(); err != nil {
		t.Fatal(err)
	}
	if err := m.Pause(); err != nil {
		t.Fatal(err)
	}
	if err := m.Resume(); err != nil {
		t.Fatal(err)
	}
	if err := m.Stop(); err != nil {
		t.Fatal(err)
	}
	if err := m.Reset(); err != nil {
		t.Fatal(err)
	}
	if err := m.Start(); err != nil {
		t.Fatal(err)
	}
	if err := m.Fail(); err != nil {
		t.Fatal(err)
	}
	if err := m.Recover(); err != nil {
		t.Fatal(err)
	}
	if err := m.Stop(); err != nil {
		t.Fatal(err)
	}
	if err := m.Process(); err == nil {
		t.Fatal("expected error processing while stopped")
	}
	if err := m.Transition(Running); err == nil {
		t.Fatal("expected invalid transition error")
	}
	_, ok := interface{}(m.Transition(Running)).(*ErrInvalidTransition)
	if !ok {
		t.Fatal("expected ErrInvalidTransition")
	}
}

func TestGuard(t *testing.T) {
	m := NewMachine()
	if err := m.Start(); err != nil {
		t.Fatal(err)
	}
	status, err := Guard(m, nil)
	if err != nil {
		t.Fatal(err)
	}
	if status != "ok" {
		t.Fatalf("want ok, got %s", status)
	}
	cond := Condition{Name: "disk", Unknown: true}
	status, err = Guard(m, []Condition{cond})
	if err != nil {
		t.Fatal(err)
	}
	if status != "unknown: disk" {
		t.Fatalf("want unknown: disk, got %s", status)
	}
	m2 := NewMachine()
	status, err = Guard(m2, nil)
	if err != nil {
		t.Fatal(err)
	}
	if status != "not running: Idle" {
		t.Fatalf("want not running, got %s", status)
	}
}

func TestGuardStatus(t *testing.T) {
	m := NewMachine()
	if err := m.Start(); err != nil {
		t.Fatal(err)
	}
	if GuardStatus(m, nil) != "ok" {
		t.Fatal("want ok")
	}
	m2 := NewMachine()
	if GuardStatus(m2, nil) != "blocked" {
		t.Fatal("want blocked")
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

func TestChainAndAffected(t *testing.T) {
	chain := Chain([]string{"a", "b", "c"}, []struct{ From, To string }{
		{From: "a", To: "b"},
		{From: "b", To: "c"},
	}, "a")
	if len(chain) != 3 {
		t.Fatalf("want 3, got %v", chain)
	}
	if res, err := Affected([]string{"a"}, nil, "a"); err != nil {
		t.Fatal(err)
	} else if len(res.Direct) != 0 || len(res.Indirect) != 0 {
		t.Fatalf("want empty, got %+v", res)
	}
	if _, err := CheckHealth(false); err != nil {
		t.Fatal(err)
	}
	got, err := CheckHealth(false)
	if err != nil {
		t.Fatal(err)
	}
	if got != "unhealthy" {
		t.Fatalf("want unhealthy, got %s", got)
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

// --- observe.go ---

func TestChecker(t *testing.T) {
	c := NewChecker(time.Millisecond)
	c.AddProbe(NewHTTPProbe("web", "/", time.Millisecond))
	ctx := context.Background()
	c.Run(ctx)
	if !c.Healthy() {
		t.Fatal("expected healthy")
	}
	if c.HealthStatus() != "healthy" {
		t.Fatalf("want healthy, got %s", c.HealthStatus())
	}
	report := c.HealthReport()
	if len(report) != 1 {
		t.Fatalf("want one report, got %v", report)
	}
	if c.AlertSummary() != nil {
		t.Fatal("unexpected alerts")
	}
	if c.ConsecutiveFailures("web") != 0 {
		t.Fatalf("want 0, got %d", c.ConsecutiveFailures("web"))
	}
	if c.AnomalyCount() != 0 {
		t.Fatalf("want 0, got %d", c.AnomalyCount())
	}
}

// --- prioritize.go ---

func TestRoundRobin(t *testing.T) {
	r := NewRoundRobin([]Server{
		{ID: "a"},
		{ID: "b"},
	})
	id, err := r.Next()
	if err != nil {
		t.Fatal(err)
	}
	if id != "a" {
		t.Fatalf("want a, got %s", id)
	}
	id, err = r.Next()
	if err != nil {
		t.Fatal(err)
	}
	if id != "b" {
		t.Fatalf("want b, got %s", id)
	}
	// Rotates back to start.
	id, err = r.Next()
	if err != nil {
		t.Fatal(err)
	}
	if id != "a" {
		t.Fatalf("want a (cycle), got %s", id)
	}
}

func TestLeastConn(t *testing.T) {
	l := NewLeastConn([]Server{
		{ID: "a"},
		{ID: "b"},
	})
	if _, err := l.Next(); err != nil {
		t.Fatal(err)
	}
	if err := l.Add("z"); err == nil || !errors.Is(err, ErrUnknownServer) {
		t.Fatalf("want ErrUnknownServer, got %v", err)
	}
	if err := l.Remove("z"); err == nil || !errors.Is(err, ErrUnknownServer) {
		t.Fatalf("want ErrUnknownServer, got %v", err)
	}
	if l.Load() != 1 {
		t.Fatalf("want 1, got %d", l.Load())
	}
}

func TestWeighted(t *testing.T) {
	w := NewWeighted([]Server{
		{ID: "a", Weight: 3},
		{ID: "b", Weight: 1},
	})
	if w.Capacity() != 4 {
		t.Fatalf("want 4, got %d", w.Capacity())
	}
	if _, err := w.Next(); err != nil {
		t.Fatal(err)
	}
	if err := w.Remove("a"); err != nil {
		t.Fatal(err)
	}
	if w.Capacity() != 1 {
		t.Fatalf("want 1 after remove, got %d", w.Capacity())
	}
}

func TestLoadBalancingHelpers(t *testing.T) {
	got := Healthy([]Server{
		{ID: "a", Weight: 1},
		{ID: "b", Weight: 0},
	})
	if len(got) != 1 || got[0] != "a" {
		t.Fatalf("want [a], got %v", got)
	}
	id, p := HotSpot(map[string]int{
		"a": 10,
		"b": 30,
	})
	if id != "b" {
		t.Fatalf("want b, got %s", id)
	}
	equalFloat(t, 0.75, p)
}

// --- recover.go ---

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
	if !IsRetryable(Transient) {
		t.Fatal("expected retryable transient")
	}
	if IsRetryable(Permanent) {
		t.Fatal("expected non-retryable permanent")
	}
}

// --- reuse.go ---

func TestStrategicOptionsValidation(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic on negative effect")
		}
	}()
	NewDirect("x", -1, 1)
}

func TestSelect(t *testing.T) {
	opts := []StrategicOption{
		NewDirect("cheap", 10, 1),
		NewDirect("expensive", 10, 5),
	}
	sel, err := Select(opts, 5)
	if err != nil {
		t.Fatal(err)
	}
	if sel.Name() != "cheap" {
		t.Fatalf("want cheap, got %s", sel.Name())
	}
	if _, err := Select(nil, 5); err == nil || !errors.Is(err, ErrNoStrategies) {
		t.Fatalf("want ErrNoStrategies, got %v", err)
	}
	if _, err := Select([]StrategicOption{NewDirect("weak", 1, 1)}, 10); err == nil || !errors.Is(err, ErrUnmetEffect) {
		t.Fatalf("want ErrUnmetEffect, got %v", err)
	}
}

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

// --- schedule.go ---

func TestWorkerPool(t *testing.T) {
	ctx := context.Background()
	p := NewPool(ctx, 2)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		p.Submit(func() {
			defer wg.Done()
		})
	}
	wg.Wait()
	// Wait 等待所有已提交任务完成，不应挂起。
	p.Wait()
	if p.Pending() != 0 {
		t.Fatalf("want 0 pending, got %d", p.Pending())
	}
}

func TestRunner(t *testing.T) {
	r := NewRunner()
	err := r.Run(context.Background(), 3, func(i int) (*Result, error) {
		return &Result{Value: i}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	got := r.Results()
	if len(got) != 3 {
		t.Fatalf("want 3 results, got %v", got)
	}
}

func TestPanicValue(t *testing.T) {
	pv := NewPanicValue()
	pv.Capture(func() {
		panic("boom")
	})
	if !pv.Caught() {
		t.Fatal("expected panic caught")
	}
}

func TestPriorityQueue(t *testing.T) {
	pq := NewPriorityQueue()
	pq.Push(&PriorityTask{Priority: 1})
	pq.Push(&PriorityTask{Priority: 3})
	if pq.Len() != 2 {
		t.Fatalf("want 2, got %d", pq.Len())
	}
	best := pq.Pop()
	if best == nil || best.Priority != 3 {
		t.Fatalf("want priority 3, got %+v", best)
	}
	if pq.Len() != 1 {
		t.Fatalf("want 1, got %d", pq.Len())
	}
}

func TestDoneCallback(t *testing.T) {
	d := NewDoneCallback(1)
	done := make(chan struct{})
	go func() {
		d.Done()
		close(done)
	}()
	d.Wait()
	<-done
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
