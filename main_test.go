package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

func testCLI(t *testing.T, argv []string, stdin string) (string, int) {
	t.Helper()
	// Use two pipes: one for stdin, one for stdout, so closing the stdin
	// writer does not close the redirected stdout.
	rIn, wIn, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	rOut, wOut, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	oldOut := os.Stdout
	os.Stdout = wOut
	oldIn := os.Stdin
	os.Stdin = rIn
	if _, err := io.Copy(wIn, strings.NewReader(stdin)); err != nil {
		t.Fatal(err)
	}
	wIn.Close()

	code := NewCLI().Run(argv)

	os.Stdout = oldOut
	os.Stdin = oldIn
	wOut.Close()
	defer rIn.Close()
	defer rOut.Close()
	buf := new(bytes.Buffer)
	io.Copy(buf, rOut)
	return buf.String(), code
}

func TestListCommand(t *testing.T) {
	output, code := testCLI(t, []string{"list"}, "")
	if code != 0 {
		t.Fatalf("list exit %d", code)
	}
	if !strings.Contains(output, "assess") {
		t.Fatalf("expected assess in list: %s", output)
	}
}

func TestHelpCommand(t *testing.T) {
	output, code := testCLI(t, []string{"help", "assess"}, "")
	if code != 0 {
		t.Fatalf("help exit %d", code)
	}
	if !strings.Contains(output, "加权评估") {
		t.Fatalf("unexpected help: %s", output)
	}
}

func TestUnknownCommand(t *testing.T) {
	_, code := testCLI(t, []string{"nope"}, "")
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

func TestInvalidJSON(t *testing.T) {
	for _, cmd := range []string{"assess", "budget", "reuse", "guard", "schedule", "prioritize",
		"conflicts", "adapt", "observe", "topology", "recover", "impact", "investigate"} {
		_, code := testCLI(t, []string{cmd}, "not json")
		if code != 1 {
			t.Fatalf("expected exit 1 for %s, got %d", cmd, code)
		}
	}
}

func TestAssessCommand(t *testing.T) {
	output, code := testCLI(t, []string{"assess"}, `{
		"options": [
			{"name": "A", "metrics": [{"name": "cost", "weight": 1.0, "value": 10, "baseline": 20, "type": "cost"}]},
			{"name": "B", "metrics": [{"name": "cost", "weight": 1.0, "value": 30, "baseline": 20, "type": "cost"}]}
		]
	}`)
	if code != 0 {
		t.Fatalf("assess exit %d: %s", code, output)
	}
	if !strings.Contains(output, `"B"`) || !strings.Contains(output, `"A"`) {
		t.Fatalf("unexpected output: %s", output)
	}
}

func TestBudgetCommand(t *testing.T) {
	output, code := testCLI(t, []string{"budget"}, `{"resource":"memory","total":100,"used":60,"planned":50}`)
	if code != 0 {
		t.Fatalf("budget exit %d: %s", code, output)
	}
	if !strings.Contains(output, `"feasible":false`) {
		t.Fatalf("unexpected output: %s", output)
	}
}

func TestReuseCommand(t *testing.T) {
	output, code := testCLI(t, []string{"reuse"}, `{"requirements":["auth","db"],"implementations":[{"name":"sdk","capabilities":["auth","cache"]}]}`)
	if code != 0 {
		t.Fatalf("reuse exit %d: %s", code, output)
	}
	if !strings.Contains(output, `"missing":["db"]`) {
		t.Fatalf("unexpected output: %s", output)
	}
}

func TestGuardCommand(t *testing.T) {
	output, code := testCLI(t, []string{"guard"}, `{"state":"running","conditions":[{"name":"db_ok","unknown":true}]}`)
	if code != 0 {
		t.Fatalf("guard exit %d: %s", code, output)
	}
	if !strings.Contains(output, `"status":"unknown"`) {
		t.Fatalf("unexpected output: %s", output)
	}
}

func TestScheduleCommand(t *testing.T) {
	output, code := testCLI(t, []string{"schedule"}, `{"tasks":[{"id":"a","deps":["b"],"reads":[],"writes":["x"]},{"id":"b","deps":[],"reads":[],"writes":["y"]}],"max_concurrency":2}`)
	if code != 0 {
		t.Fatalf("schedule exit %d: %s", code, output)
	}
	if !strings.Contains(output, `"batches"`) {
		t.Fatalf("unexpected output: %s", output)
	}
}

func TestPrioritizeCommand(t *testing.T) {
	output, code := testCLI(t, []string{"prioritize"}, `{"tasks":[{"id":"a","value":10,"cost":2},{"id":"b","value":8,"cost":1}],"budget":3}`)
	if code != 0 {
		t.Fatalf("prioritize exit %d: %s", code, output)
	}
	if !strings.Contains(output, `"selected"`) {
		t.Fatalf("unexpected output: %s", output)
	}
}

func TestConflictsCommand(t *testing.T) {
	output, code := testCLI(t, []string{"conflicts"}, `{"tasks":[{"id":"a","reads":["x"],"writes":["y"]},{"id":"b","reads":["x"],"writes":["y"]}]}`)
	if code != 0 {
		t.Fatalf("conflicts exit %d: %s", code, output)
	}
	if !strings.Contains(output, `"conflicts"`) {
		t.Fatalf("unexpected output: %s", output)
	}
}

func TestAdaptCommand(t *testing.T) {
	// 约束观测值 ok，当前计划可行 → continue。
	output, code := testCLI(t, []string{"adapt"}, `{"current_plan":"A","alternatives":["B","C"],"constraints_changed":["latency"],"observations":{"latency":"ok"}}`)
	if code != 0 {
		t.Fatalf("adapt exit %d: %s", code, output)
	}
	if !strings.Contains(output, `"action":"continue"`) {
		t.Fatalf("unexpected output: %s", output)
	}
}

func TestAdaptSwitchSingle(t *testing.T) {
	// 只有一个备选时，缺少评价依据不应直接建议切换。
	output, code := testCLI(t, []string{"adapt"}, `{"current_plan":"A","alternatives":["B"],"constraints_changed":["latency"],"observations":{"latency":"violated"}}`)
	if code != 0 {
		t.Fatalf("adapt exit %d: %s", code, output)
	}
	if !strings.Contains(output, `"action":"candidates"`) || !strings.Contains(output, `"B"`) {
		t.Fatalf("want action candidates with plan B, got: %s", output)
	}
	if !strings.Contains(output, `"missing_criteria"`) {
		t.Fatalf("want missing_criteria, got: %s", output)
	}
}

func TestAdaptNoFirstItemBias(t *testing.T) {
	// 当前不可行（violated）且多个备选时返回待评估候选，不偏袒第一个。
	output, code := testCLI(t, []string{"adapt"}, `{"current_plan":"A","alternatives":["C","B"],"constraints_changed":["latency"],"observations":{"latency":"violated"}}`)
	if code != 0 {
		t.Fatalf("adapt exit %d: %s", code, output)
	}
	if !strings.Contains(output, `"action":"candidates"`) {
		t.Fatalf("want action candidates, got: %s", output)
	}
	if !strings.Contains(output, `"plans":["B","C"]`) {
		t.Fatalf("want plans B,C (sorted display), got: %s", output)
	}
	if !strings.Contains(output, `"missing_criteria"`) {
		t.Fatalf("want missing_criteria, got: %s", output)
	}
}

func TestAdaptNoFeasible(t *testing.T) {
	// 当前不可行且无备选 → stop。
	output, code := testCLI(t, []string{"adapt"}, `{"current_plan":"A","alternatives":[],"constraints_changed":["latency"],"observations":{"latency":"violated"}}`)
	if code != 0 {
		t.Fatalf("adapt exit %d: %s", code, output)
	}
	if !strings.Contains(output, `"action":"stop"`) {
		t.Fatalf("want action stop, got: %s", output)
	}
}

func TestAdaptUnknownConstraints(t *testing.T) {
	// 约束观测值 unknown → 先核对状态，不重试也不切换。
	output, code := testCLI(t, []string{"adapt"}, `{"current_plan":"A","alternatives":["B"],"constraints_changed":["latency"],"observations":{"latency":"unknown"}}`)
	if code != 0 {
		t.Fatalf("adapt exit %d: %s", code, output)
	}
	if !strings.Contains(output, `"action":"check"`) {
		t.Fatalf("want action check, got: %s", output)
	}
	if !strings.Contains(output, `"unknowns":["latency"]`) {
		t.Fatalf("want unknowns latency, got: %s", output)
	}
}

func TestObserveCommand(t *testing.T) {
	output, code := testCLI(t, []string{"observe"}, `{"metrics":[{"name":"cpu","values":[50,55,60]}],"baseline":{"cpu":50},"threshold":10}`)
	if code != 0 {
		t.Fatalf("observe exit %d: %s", code, output)
	}
	if !strings.Contains(output, `"anomalies"`) {
		t.Fatalf("unexpected output: %s", output)
	}
}

func TestTopologyCommand(t *testing.T) {
	output, code := testCLI(t, []string{"topology"}, `{"nodes":["a","b"],"edges":[{"from":"a","to":"b"}]}`)
	if code != 0 {
		t.Fatalf("topology exit %d: %s", code, output)
	}
	if !strings.Contains(output, `"topo_sort"`) {
		t.Fatalf("unexpected output: %s", output)
	}
}

func TestRecoverCommand(t *testing.T) {
	output, code := testCLI(t, []string{"recover"}, `{"failure_kind":"permanent","attempts":0,"budget":3,"is_idempotent":true}`)
	if code != 0 {
		t.Fatalf("recover exit %d: %s", code, output)
	}
	if !strings.Contains(output, `"action":"switch"`) {
		t.Fatalf("unexpected output: %s", output)
	}
}

func TestRecoverCommandTransientRetry(t *testing.T) {
	// transient + 预算未耗尽 → retry，退避饱和在时间范围内（无 int 溢出）。
	// Backoff(5)=32ms；大 attempts 也不溢出。
	output, code := testCLI(t, []string{"recover"}, `{"failure_kind":"transient","attempts":5,"budget":10,"is_idempotent":true}`)
	if code != 0 {
		t.Fatalf("recover exit %d: %s", code, output)
	}
	if !strings.Contains(output, `"action":"retry"`) {
		t.Fatalf("want action retry, got: %s", output)
	}
	if !strings.Contains(output, `"wait_ms":32`) {
		t.Fatalf("want wait_ms 32, got: %s", output)
	}
}

func TestRecoverCommandUnknownNonIdempotent(t *testing.T) {
	// unknown + 非幂等 → check（核对状态优先）。
	output, code := testCLI(t, []string{"recover"}, `{"failure_kind":"unknown","attempts":0,"budget":3,"is_idempotent":false}`)
	if code != 0 {
		t.Fatalf("recover exit %d: %s", code, output)
	}
	if !strings.Contains(output, `"action":"check"`) {
		t.Fatalf("want action check, got: %s", output)
	}
}

func TestImpactCommand(t *testing.T) {
	output, code := testCLI(t, []string{"impact"}, `{"nodes":["a","b","c"],"edges":[{"from":"a","to":"b"},{"from":"b","to":"c"}],"changed":"a"}`)
	if code != 0 {
		t.Fatalf("impact exit %d: %s", code, output)
	}
	if !strings.Contains(output, `"direct":["b"]`) {
		t.Fatalf("unexpected output: %s", output)
	}
}

func TestInvestigateCommand(t *testing.T) {
	output, code := testCLI(t, []string{"investigate"}, `{"question":"safe?","needed":["disk","net"],"evidence":[{"name":"host","related":"disk","value":"ok"}]}`)
	if code != 0 {
		t.Fatalf("investigate exit %d: %s", code, output)
	}
	if !strings.Contains(output, `"gaps"`) {
		t.Fatalf("unexpected output: %s", output)
	}
}
