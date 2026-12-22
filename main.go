package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

// 各命令帮助文本。
const (
	assessHelp = `assess <json> — 多算胜，少算不胜。加权评估候选方案。
输入: {"options":[{"name":"A","metrics":[{"name":"cost","weight":0.3,"value":10,"baseline":20,"type":"cost"}]}],"baseline":{"cost":20}}
输出: {"overall":0.5,"worst_metric":"cost","ranking":["A"],"scores":{"A":{"overall":0.5,"metrics":[{"name":"cost","contribution":0.5}]},"decision":"可战"}}`
	budgetHelp = `budget <json> — 兵贵胜，不贵久。管理有限资源。
输入: {"resource":"memory","total":100,"used":60,"planned":50}
输出: {"resource":"memory","total":100,"used":60,"remaining":40,"planned_total":110,"shortfall":10,"feasible":false,"usage_pct":60}`
	reuseHelp = `reuse <json> — 不战而屈人之兵，善之善者也。识别已有能力复用。
输入: {"requirements":["auth","db"],"implementations":[{"name":"sdk","capabilities":["auth","cache"]}]}
输出: {"covered":["auth"],"missing":["db"],"candidates":["sdk"],"note":"greedy approximate set cover"}`
	guardHelp = `guard <json> — 先为不可胜，以待敌之可胜。检查执行前置条件。
输入: {"state":"running","conditions":[{"name":"disk_ok","met":true},{"name":"db_ok","unknown":true}]}
输出: {"status":"unknown","reason":"unknown","blocking":["db_ok"]}`
	scheduleHelp = `schedule <json> — 善战者，求之于势，不责于人。计算并行执行计划。
输入: {"tasks":[{"id":"a","deps":["b"],"reads":["x"],"writes":["y"]},{"id":"b","deps":[],"reads":[],"writes":["x"]}],"max_concurrency":2}
输出: {"batches":[["b"],["a"]],"note":"topological order with resource conflict avoidance"}`
	prioritizeHelp = `prioritize <json> — 避实而击虚。在资源约束下确定优先处理的任务。
输入: {"tasks":[{"id":"a","value":10,"cost":2},{"id":"b","value":8,"cost":1}],"budget":3}
输出: {"selected":["a","b"],"total_cost":3,"note":"greedy approximation for bounded knapsack"}`
	conflictsHelp = `conflicts <json> — 军争之难者，以迂为直，以患为利。识别资源竞争。
输入: {"tasks":[{"id":"a","reads":["x"],"writes":["y"]},{"id":"b","reads":["x"],"writes":["y"]}]}
输出: {"conflicts":[{"type":"write-write","resource":"y","tasks":["a","b"]},{"type":"read-write","resource":"x","tasks":["b","a"]}],"conflicts":[]}`
	adaptHelp = `adapt <json> — 智者之虑，必杂于利害。环境变化后重新选择方案。
输入: {"current_plan":"A","alternatives":["B","C"],"constraints_changed":["latency"],"observations":{"latency":"high"}}
输出: {"action":"switch","plan":"B","reason":"constraints changed, switch to alternative"}`
	observeHelp = `observe <json> — 行军。观察环境，判断变化。
输入: {"metrics":[{"name":"cpu","values":[50,55,60]}],"baseline":{"cpu":50},"threshold":10}
输出: {"anomalies":[{"metric":"cpu","current":60,"baseline":50,"delta":10}],"status":"anomaly"}`
	topologyHelp = `topology <json> — 知彼知己，胜乃不殆；知天知地，胜乃可全。依赖拓扑分析。
输入: {"nodes":["a","b","c"],"edges":[{"from":"a","to":"b"},{"from":"b","to":"c"}]}
输出: {"topo_sort":["a","b","c"],"has_cycle":false,"connected":true,"root_nodes":["a"]}`
	recoverHelp = `recover <json> — 因地制宜，审势而动。根据处境选择恢复方式。
输入: {"failure_kind":"transient","attempts":1,"budget":3,"is_idempotent":true}
输出: {"action":"retry","wait_ms":4000,"reason":"transient failure, retry with backoff"}`
	impactHelp = `impact <json> — 非利不动，非得不用。分析变更影响范围。
输入: {"nodes":["a","b","c"],"edges":[{"from":"a","to":"b"},{"from":"b","to":"c"}],"changed":"a"}
输出: {"direct":["b"],"indirect":["c"],"path":["a"]}`
	investigateHelp = `investigate <json> — 先知者，不可取于鬼神。识别证据缺口和矛盾。
输入: {"question":"is deploy safe?","needed":["disk","memory"],"evidence":[{"name":"host1","related":"disk","value":"ok"}]}
输出: {"confident":false,"gaps":[{"question":"memory","evidence":[]}],"contradictions":[],"actions":["verify disk"]}`
)

// graph 是有向图（自包含实现，不依赖 strategy.Graph）。
type graph struct {
	nodes map[string]bool
	adj   map[string][]string
	indeg map[string]int
}

func newGraph() *graph {
	return &graph{nodes: make(map[string]bool), adj: make(map[string][]string), indeg: make(map[string]int)}
}

func (g *graph) addNode(node string) {
	g.nodes[node] = true
}

func (g *graph) addEdge(from, to string) {
	g.nodes[from] = true
	g.nodes[to] = true
	g.adj[from] = append(g.adj[from], to)
	g.indeg[to]++
}

func (g *graph) hasCycle() bool {
	queue := []string{}
	for _, node := range g.sortedNodes() {
		if g.indeg[node] == 0 {
			queue = append(queue, node)
		}
	}
	visited := 0
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		visited++
		for _, next := range g.adj[node] {
			g.indeg[next]--
			if g.indeg[next] == 0 {
				queue = append(queue, next)
			}
		}
	}
	return visited != len(g.nodes)
}

func (g *graph) sortedNodes() []string {
	nodes := make([]string, 0, len(g.nodes))
	for node := range g.nodes {
		nodes = append(nodes, node)
	}
	sort.Strings(nodes)
	return nodes
}

func (g *graph) topoSort() ([]string, error) {
	if g.hasCycle() {
		return nil, errors.New("topology: graph has cycle")
	}
	queue := []string{}
	for _, node := range g.sortedNodes() {
		if g.indeg[node] == 0 {
			queue = append(queue, node)
		}
	}
	var result []string
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		result = append(result, node)
		for _, next := range g.adj[node] {
			g.indeg[next]--
			if g.indeg[next] == 0 {
				queue = append(queue, next)
			}
		}
	}
	return result, nil
}

// connected 返回图是否弱连通（无向意义下一笔画可达）。
func (g *graph) connected() bool {
	if len(g.nodes) == 0 {
		return true
	}
	parent := map[string]string{}
	find := func(x string) string {
		for parent[x] != x {
			parent[x] = parent[parent[x]]
			x = parent[x]
		}
		return x
	}
	for node := range g.nodes {
		parent[node] = node
	}
	for from, nexts := range g.adj {
		for _, to := range nexts {
			r1, r2 := find(from), find(to)
			if r1 != r2 {
				parent[r1] = r2
			}
		}
	}
	roots := map[string]bool{}
	for node := range g.nodes {
		roots[find(node)] = true
	}
	return len(roots) == 1
}

// assessMetric 是 assess 度量。
type assessMetric struct {
	Name     string  `json:"name"`
	Weight   float64 `json:"weight"`
	Value    float64 `json:"value"`
	BaseLine float64 `json:"baseline"`
	Type     string  `json:"type"`
}

// assessOption 是 assess 方案。
type assessOption struct {
	Name    string         `json:"name"`
	Metrics []assessMetric `json:"metrics"`
}

// assessRequest 是 assess 请求。
type assessRequest struct {
	Options  []assessOption     `json:"options"`
	Baseline map[string]float64 `json:"baseline"`
}

// CLI 是命令行入口。
type CLI struct{}

// Command 是子命令。
type Command struct {
	Name        string
	Description string
	Help        string
	Run         func(input string) (string, error)
}

// NewCLI 创建 CLI。
func NewCLI() *CLI {
	return &CLI{}
}

// Commands 是所有子命令。
func (c *CLI) Commands() map[string]*Command {
	return map[string]*Command{
		"assess":      {Name: "assess", Description: "多算胜，少算不胜。加权评估候选方案。", Help: assessHelp, Run: c.assess},
		"budget":      {Name: "budget", Description: "兵贵胜，不贵久。管理有限资源。", Help: budgetHelp, Run: c.budget},
		"reuse":       {Name: "reuse", Description: "不战而屈人之兵，善之善者也。识别已有能力复用。", Help: reuseHelp, Run: c.reuse},
		"guard":       {Name: "guard", Description: "先为不可胜，以待敌之可胜。检查执行前置条件。", Help: guardHelp, Run: c.guard},
		"schedule":    {Name: "schedule", Description: "善战者，求之于势，不责于人。计算并行执行计划。", Help: scheduleHelp, Run: c.schedule},
		"prioritize":  {Name: "prioritize", Description: "避实而击虚。在资源约束下确定优先处理的任务。", Help: prioritizeHelp, Run: c.prioritize},
		"conflicts":   {Name: "conflicts", Description: "军争之难者，以迂为直，以患为利。识别资源竞争。", Help: conflictsHelp, Run: c.conflicts},
		"adapt":       {Name: "adapt", Description: "智者之虑，必杂于利害。环境变化后重新选择方案。", Help: adaptHelp, Run: c.adapt},
		"observe":     {Name: "observe", Description: "行军。观察环境，判断变化。", Help: observeHelp, Run: c.observe},
		"topology":    {Name: "topology", Description: "知彼知己，胜乃不殆；知天知地，胜乃可全。依赖拓扑分析。", Help: topologyHelp, Run: c.topology},
		"recover":     {Name: "recover", Description: "因地制宜，审势而动。根据处境选择恢复方式。", Help: recoverHelp, Run: c.recover},
		"impact":      {Name: "impact", Description: "非利不动，非得不用。分析变更影响范围。", Help: impactHelp, Run: c.impact},
		"investigate": {Name: "investigate", Description: "先知者，不可取于鬼神。识别证据缺口和矛盾。", Help: investigateHelp, Run: c.investigate},
	}
}

// List 列出所有子命令。
func (c *CLI) List() string {
	var names []string
	for name := range c.Commands() {
		names = append(names, name)
	}
	sort.Strings(names)
	lines := make([]string, 0, len(names))
	for _, name := range names {
		cmd := c.Commands()[name]
		lines = append(lines, fmt.Sprintf("  %s\t%s", name, cmd.Description))
	}
	return strings.Join(lines, "\n")
}

// Run 运行 CLI。
func (c *CLI) Run(argv []string) int {
	if len(argv) == 0 {
		c.printHelp()
		return 0
	}

	switch argv[0] {
	case "help":
		if len(argv) > 1 {
			cmd, ok := c.Commands()[argv[1]]
			if !ok {
				fmt.Fprintf(os.Stderr, "unknown command: %s\n", argv[1])
				return 2
			}
			fmt.Println(cmd.Help)
			return 0
		}
		c.printHelp()
		return 0
	case "list":
		fmt.Println(c.List())
		return 0
	case "assess", "budget", "reuse", "guard", "schedule", "prioritize",
		"conflicts", "adapt", "observe", "topology", "recover", "impact", "investigate":
		input, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read stdin: %v\n", err)
			return 1
		}
		output, err := c.Commands()[argv[0]].Run(string(input))
		if err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			return 1
		}
		fmt.Println(output)
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", argv[0])
		return 2
	}
}

func (c *CLI) printHelp() {
	fmt.Println("Art of War — 孙子兵法 AI Agent Skill")
	fmt.Println()
	fmt.Println(c.List())
	fmt.Println()
	fmt.Println("用法：")
	fmt.Println("  art-of-war <command>              运行子命令")
	fmt.Println("  art-of-war help <command>         查看命令帮助")
	fmt.Println("  art-of-war list                   列出所有子命令")
	fmt.Println("  art-of-war assess|budget|... <json>  通过 stdin 传入 JSON")
}

// jsonError 是 JSON 错误响应。
func jsonError(err error) (string, error) {
	return fmt.Sprintf(`{"error": %s}`, strconv.Quote(err.Error())), err
}

// parseJSON 解析 stdin JSON。
func parseJSON(input string, v interface{}) error {
	dec := json.NewDecoder(strings.NewReader(input))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

// marshalJSON 序列化为 JSON。
func marshalJSON(v interface{}) (string, error) {
	out, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// assess 实现 assess 命令。
func (c *CLI) assess(input string) (string, error) {
	var req assessRequest
	if err := parseJSON(input, &req); err != nil {
		return jsonError(err)
	}

	scores := make([]struct {
		name        string
		overall     float64
		worstMetric string
		metrics     []struct {
			name    string
			contrib float64
		}
	}, 0, len(req.Options))

	for _, opt := range req.Options {
		totalWeight := 0.0
		for _, m := range opt.Metrics {
			totalWeight += m.Weight
		}
		if totalWeight == 0 {
			return jsonError(errors.New("assess: total weight is zero"))
		}
		overall := 0.0
		worstMetric := ""
		worstVal := math.MaxFloat64
		var metricList []struct {
			name    string
			contrib float64
		}
		for _, m := range opt.Metrics {
			var norm float64
			switch m.Type {
			case "cost":
				if m.Value != 0 {
					norm = 1.0 / m.Value
				}
			default:
				norm = m.Value
			}
			if m.BaseLine != 0 {
				norm = norm / m.BaseLine
			}
			contrib := norm * m.Weight / totalWeight
			overall += contrib
			if contrib < worstVal {
				worstVal = contrib
				worstMetric = m.Name
			}
			metricList = append(metricList, struct {
				name    string
				contrib float64
			}{name: m.Name, contrib: contrib})
		}
		scores = append(scores, struct {
			name        string
			overall     float64
			worstMetric string
			metrics     []struct {
				name    string
				contrib float64
			}
		}{
			name:        opt.Name,
			overall:     overall,
			worstMetric: worstMetric,
			metrics:     metricList,
		})
	}

	if len(req.Options) == 0 {
		return jsonError(errors.New("assess: empty options"))
	}

	// 按 overall 降序。
	for i := 0; i < len(scores); i++ {
		for j := i + 1; j < len(scores); j++ {
			if scores[j].overall > scores[i].overall {
				scores[i], scores[j] = scores[j], scores[i]
			}
		}
	}

	// ranking 保持评分顺序，ranking[0] 即最优方案。
	ranking := make([]string, len(scores))
	scoresMap := make(map[string]map[string]interface{})
	for i, s := range scores {
		ranking[i] = s.name
		metricList := make([]map[string]interface{}, 0, len(s.metrics))
		for _, m := range s.metrics {
			metricList = append(metricList, map[string]interface{}{
				"name":         m.name,
				"contribution": m.contrib,
			})
		}
		scoresMap[s.name] = map[string]interface{}{
			"overall": s.overall,
			"metrics": metricList,
			"worst":   s.worstMetric,
		}
	}

	decision := "可避"
	if scores[0].overall >= 0.7 {
		decision = "可战"
	} else if scores[0].overall >= 0.4 {
		decision = "待观"
	}

	result := map[string]interface{}{
		"overall":      scores[0].overall,
		"worst_metric": scores[0].worstMetric,
		"ranking":      ranking,
		"scores":       scoresMap,
		"decision":     decision,
	}
	return marshalJSON(result)
}

// budgetRequest 是 budget 请求。
type budgetRequest struct {
	Resource string `json:"resource"`
	Total    int    `json:"total"`
	Used     int    `json:"used"`
	Planned  int    `json:"planned"`
}

// budget 实现 budget 命令。
func (c *CLI) budget(input string) (string, error) {
	var req budgetRequest
	if err := parseJSON(input, &req); err != nil {
		return jsonError(err)
	}
	remaining := req.Total - req.Used
	plannedTotal := req.Used + req.Planned
	shortfall := 0
	feasible := true
	if plannedTotal > req.Total {
		shortfall = plannedTotal - req.Total
		feasible = false
	}
	usagePct := 0.0
	if req.Total > 0 {
		usagePct = float64(req.Used) / float64(req.Total) * 100
	}
	result := map[string]interface{}{
		"resource":      req.Resource,
		"total":         req.Total,
		"used":          req.Used,
		"remaining":     remaining,
		"planned_total": plannedTotal,
		"shortfall":     shortfall,
		"feasible":      feasible,
		"usage_pct":     usagePct,
	}
	return marshalJSON(result)
}

// reuseRequest 是 reuse 请求。
type reuseRequest struct {
	Requirements    []string `json:"requirements"`
	Implementations []struct {
		Name         string   `json:"name"`
		Capabilities []string `json:"capabilities"`
	} `json:"implementations"`
}

// reuse 实现 reuse 命令。
func (c *CLI) reuse(input string) (string, error) {
	var req reuseRequest
	if err := parseJSON(input, &req); err != nil {
		return jsonError(err)
	}

	needed := make(map[string]bool)
	for _, r := range req.Requirements {
		needed[r] = true
	}
	covered := make(map[string]bool)
	var candidates []string
	// 贪心近似集合覆盖
	for len(needed) > 0 {
		var best struct {
			index int
			name  string
			cover int
		}
		for i, impl := range req.Implementations {
			if impl.Name == "" {
				continue
			}
			cover := 0
			for _, cap := range impl.Capabilities {
				if needed[cap] {
					cover++
				}
			}
			if cover > best.cover {
				best = struct {
					index int
					name  string
					cover int
				}{index: i, name: impl.Name, cover: cover}
			}
		}
		if best.cover == 0 {
			break
		}
		candidates = append(candidates, best.name)
		// 清零防止被重复选中，覆盖需求在清零前读取。
		impl := req.Implementations[best.index]
		req.Implementations[best.index].Name = ""
		req.Implementations[best.index].Capabilities = nil
		for _, cap := range impl.Capabilities {
			if needed[cap] {
				covered[cap] = true
				delete(needed, cap)
			}
		}
	}

	var missing []string
	for _, r := range req.Requirements {
		if !covered[r] {
			missing = append(missing, r)
		}
	}
	if missing == nil {
		missing = []string{}
	}
	if candidates == nil {
		candidates = []string{}
	}

	result := map[string]interface{}{
		"covered":    collectCovered(req.Requirements, covered),
		"missing":    missing,
		"candidates": candidates,
		"note":       "greedy approximate set cover",
	}
	return marshalJSON(result)
}

// collectCovered 返回已覆盖的需求。
func collectCovered(requirements []string, covered map[string]bool) []string {
	var result []string
	for _, r := range requirements {
		if covered[r] {
			result = append(result, r)
		}
	}
	sort.Strings(result)
	return result
}

// guardRequest 是 guard 请求。
type guardRequest struct {
	State      string `json:"state"`
	Conditions []struct {
		Name    string `json:"name"`
		Met     *bool  `json:"met"`
		Unknown *bool  `json:"unknown"`
	} `json:"conditions"`
}

// guard 实现 guard 命令。
func (c *CLI) guard(input string) (string, error) {
	var req guardRequest
	if err := parseJSON(input, &req); err != nil {
		return jsonError(err)
	}

	status := "ok"
	reason := "all conditions met"
	var blocking []string
	for _, cond := range req.Conditions {
		if cond.Unknown != nil && *cond.Unknown {
			status = "unknown"
			reason = "unknown condition: " + cond.Name
			blocking = append(blocking, cond.Name)
			continue
		}
		if cond.Met != nil && !*cond.Met {
			status = "blocked"
			reason = "condition not met: " + cond.Name
			blocking = append(blocking, cond.Name)
		}
	}

	if req.State != "running" {
		status = "blocked"
		reason = "state is not running"
		blocking = append(blocking, "state is not running")
	}

	result := map[string]interface{}{
		"status":   status,
		"reason":   reason,
		"blocking": blocking,
	}
	return marshalJSON(result)
}

// taskRequest 是任务请求体。
type taskRequest struct {
	ID     string   `json:"id"`
	Deps   []string `json:"deps"`
	Reads  []string `json:"reads"`
	Writes []string `json:"writes"`
}

// scheduleRequest 是 schedule 请求。
type scheduleRequest struct {
	Tasks          []taskRequest `json:"tasks"`
	MaxConcurrency int           `json:"max_concurrency"`
}

// schedule 实现 schedule 命令。
func (c *CLI) schedule(input string) (string, error) {
	var req scheduleRequest
	if err := parseJSON(input, &req); err != nil {
		return jsonError(err)
	}

	// 建图
	graph := newGraph()
	for _, t := range req.Tasks {
		graph.addNode(t.ID)
		for _, dep := range t.Deps {
			graph.addEdge(t.ID, dep)
		}
	}

	if req.MaxConcurrency <= 0 {
		return jsonError(errors.New("schedule: max_concurrency must be positive"))
	}

	// 拓扑排序
	order, err := graph.topoSort()
	if err != nil {
		return jsonError(err)
	}

	// 按依赖和资源配置批次。每个批次尽量放满 MaxConcurrency，
	// 冲突或达上限的任务进入下一批次，不丢失任何任务。
	var batches [][]string
	queue := []string(order)
	for len(queue) > 0 {
		var batch []string
		var deferred []string
		loaded := 0
		examined := 0
		for _, id := range queue {
			if loaded >= req.MaxConcurrency {
				break
			}
			examined++
			conflict := false
			for _, bid := range batch {
				if hasResourceConflict(bid, id, req.Tasks) {
					conflict = true
					break
				}
			}
			if conflict {
				deferred = append(deferred, id)
				continue
			}
			batch = append(batch, id)
			loaded++
		}
		batches = append(batches, batch)
		if examined < len(queue) {
			queue = append(deferred, queue[examined:]...)
		} else {
			queue = deferred
		}
	}

	result := map[string]interface{}{
		"batches": batches,
		"note":    "topological order with resource conflict avoidance",
	}
	return marshalJSON(result)
}

// hasResourceConflict 检查两个任务是否有资源冲突。
func hasResourceConflict(a, b string, tasks []taskRequest) bool {
	var ta, tb struct {
		reads  map[string]bool
		writes map[string]bool
	}
	ta.reads = make(map[string]bool)
	ta.writes = make(map[string]bool)
	tb.reads = make(map[string]bool)
	tb.writes = make(map[string]bool)
	for _, t := range tasks {
		if t.ID == a {
			for _, r := range t.Reads {
				ta.reads[r] = true
			}
			for _, w := range t.Writes {
				ta.writes[w] = true
			}
		}
		if t.ID == b {
			for _, r := range t.Reads {
				tb.reads[r] = true
			}
			for _, w := range t.Writes {
				tb.writes[w] = true
			}
		}
	}
	for w := range ta.writes {
		if tb.writes[w] {
			return true
		}
	}
	for r := range ta.reads {
		if tb.writes[r] {
			return true
		}
	}
	for r := range tb.reads {
		if ta.writes[r] {
			return true
		}
	}
	return false
}

// prioritizeRequest 是 prioritize 请求。
type prioritizeRequest struct {
	Tasks []struct {
		ID    string `json:"id"`
		Value int    `json:"value"`
		Cost  int    `json:"cost"`
	} `json:"tasks"`
	Budget int `json:"budget"`
}

// prioritize 实现 prioritize 命令。
func (c *CLI) prioritize(input string) (string, error) {
	var req prioritizeRequest
	if err := parseJSON(input, &req); err != nil {
		return jsonError(err)
	}

	// 按价值/成本比降序，免费任务（Cost==0）视为无限性价比，排在最前。
	for i := 0; i < len(req.Tasks); i++ {
		for j := i + 1; j < len(req.Tasks); j++ {
			costI, costJ := req.Tasks[i].Cost, req.Tasks[j].Cost
			ratioI, ratioJ := 0.0, 0.0
			if costI > 0 {
				ratioI = float64(req.Tasks[i].Value) / float64(costI)
			}
			if costJ > 0 {
				ratioJ = float64(req.Tasks[j].Value) / float64(costJ)
			}
			// 免费任务优先。
			if costJ == 0 || (costI > 0 && ratioJ > ratioI) {
				req.Tasks[i], req.Tasks[j] = req.Tasks[j], req.Tasks[i]
			}
		}
	}

	var selected []string
	totalCost := 0
	for _, t := range req.Tasks {
		if totalCost+t.Cost <= req.Budget {
			selected = append(selected, t.ID)
			totalCost += t.Cost
		}
	}
	if selected == nil {
		selected = []string{}
	}

	result := map[string]interface{}{
		"selected":   selected,
		"total_cost": totalCost,
		"note":       "greedy approximation for bounded knapsack",
	}
	return marshalJSON(result)
}

// conflictsRequest 是 conflicts 请求。
type conflictsRequest struct {
	Tasks []taskRequest `json:"tasks"`
}

// conflictEntry 是冲突条目。
type conflictEntry struct {
	Type     string   `json:"type"`
	Resource string   `json:"resource"`
	Tasks    []string `json:"tasks"`
}

// conflicts 实现 conflicts 命令。
func (c *CLI) conflicts(input string) (string, error) {
	var req conflictsRequest
	if err := parseJSON(input, &req); err != nil {
		return jsonError(err)
	}

	var conflicts []conflictEntry

	writeMap := map[string][]string{}
	for _, t := range req.Tasks {
		for _, w := range t.Writes {
			writeMap[w] = append(writeMap[w], t.ID)
		}
	}
	// 按键排序，保证输出顺序确定。
	var resources []string
	for resource := range writeMap {
		resources = append(resources, resource)
	}
	sort.Strings(resources)
	for _, resource := range resources {
		if len(writeMap[resource]) > 1 {
			conflicts = append(conflicts, conflictEntry{Type: "write-write", Resource: resource, Tasks: writeMap[resource]})
		}
	}

	readMap := map[string][]string{}
	for _, t := range req.Tasks {
		for _, r := range t.Reads {
			readMap[r] = append(readMap[r], t.ID)
		}
	}
	for _, resource := range resources {
		if readers, ok := readMap[resource]; ok {
			for _, w := range writeMap[resource] {
				for _, r := range readers {
					if w != r {
						conflicts = append(conflicts, conflictEntry{
							Type:     "read-write",
							Resource: resource,
							Tasks:    []string{w, r},
						})
					}
				}
			}
		}
	}

	if conflicts == nil {
		conflicts = []conflictEntry{}
	}

	result := map[string]interface{}{
		"conflicts": conflicts,
	}
	return marshalJSON(result)
}

// adaptRequest 是 adapt 请求。
type adaptRequest struct {
	CurrentPlan        string                 `json:"current_plan"`
	Alternatives       []string               `json:"alternatives"`
	ConstraintsChanged []string               `json:"constraints_changed"`
	Observations       map[string]interface{} `json:"observations"`
}

// adapt 实现 adapt 命令。
func (c *CLI) adapt(input string) (string, error) {
	var req adaptRequest
	if err := parseJSON(input, &req); err != nil {
		return jsonError(err)
	}

	action := "continue"
	plan := req.CurrentPlan
	reason := "constraints still satisfied"

	if len(req.ConstraintsChanged) > 0 {
		if len(req.Alternatives) > 0 {
			action = "switch"
			plan = req.Alternatives[0]
			reason = "constraints changed, switch to alternative"
		} else {
			action = "stop"
			plan = ""
			reason = "constraints changed, no alternative available"
		}
	}

	result := map[string]interface{}{
		"action": action,
		"plan":   plan,
		"reason": reason,
	}
	return marshalJSON(result)
}

// observeRequest 是 observe 请求。
type observeRequest struct {
	Metrics []struct {
		Name   string    `json:"name"`
		Values []float64 `json:"values"`
	} `json:"metrics"`
	Baseline  map[string]float64 `json:"baseline"`
	Threshold float64            `json:"threshold"`
}

// anomalyEntry 是异常条目。
type anomalyEntry struct {
	Metric   string  `json:"metric"`
	Current  float64 `json:"current"`
	Baseline float64 `json:"baseline"`
	Delta    float64 `json:"delta"`
}

// observe 实现 observe 命令。
func (c *CLI) observe(input string) (string, error) {
	var req observeRequest
	if err := parseJSON(input, &req); err != nil {
		return jsonError(err)
	}

	var anomalies []anomalyEntry

	for _, m := range req.Metrics {
		if len(m.Values) == 0 {
			continue
		}
		current := m.Values[len(m.Values)-1]
		baseline := 0.0
		if b, ok := req.Baseline[m.Name]; ok {
			baseline = b
		}
		delta := current - baseline
		if baseline == 0 {
			if current != 0 {
				anomalies = append(anomalies, anomalyEntry{
					Metric:   m.Name,
					Current:  current,
					Baseline: 0,
					Delta:    current,
				})
			}
		} else if math.Abs(delta/baseline) > req.Threshold/100 {
			anomalies = append(anomalies, anomalyEntry{
				Metric:   m.Name,
				Current:  current,
				Baseline: baseline,
				Delta:    delta,
			})
		}
	}

	status := "normal"
	if len(anomalies) > 0 {
		status = "anomaly"
	}
	if len(req.Metrics) == 0 {
		status = "unknown"
	}

	if anomalies == nil {
		anomalies = []anomalyEntry{}
	}

	result := map[string]interface{}{
		"anomalies": anomalies,
		"status":    status,
	}
	return marshalJSON(result)
}

// topologyRequest 是 topology 请求。
type topologyRequest struct {
	Nodes []string       `json:"nodes"`
	Edges []topologyEdge `json:"edges"`
}

// topologyEdge 是拓扑边。
type topologyEdge struct{ From, To string }

// topology 实现 topology 命令。
func (c *CLI) topology(input string) (string, error) {
	var req topologyRequest
	if err := parseJSON(input, &req); err != nil {
		return jsonError(err)
	}

	graph := newGraph()
	for _, node := range req.Nodes {
		graph.addNode(node)
	}
	for _, edge := range req.Edges {
		graph.addEdge(edge.From, edge.To)
	}

	hasCycle := graph.hasCycle()
	var topoSort []string
	if !hasCycle {
		sort, err := graph.topoSort()
		if err != nil {
			return jsonError(err)
		}
		topoSort = sort
	}
	if topoSort == nil {
		topoSort = []string{}
	}

	rootNodes := make([]string, 0)
	for _, node := range req.Nodes {
		if isRoot(node, req.Edges) {
			rootNodes = append(rootNodes, node)
		}
	}
	if rootNodes == nil {
		rootNodes = []string{}
	}

	result := map[string]interface{}{
		"topo_sort":  topoSort,
		"has_cycle":  hasCycle,
		"connected":  graph.connected(),
		"root_nodes": rootNodes,
	}
	return marshalJSON(result)
}

// isRoot 检查节点是否是根（没有入边）。
func isRoot(node string, edges []topologyEdge) bool {
	for _, edge := range edges {
		if edge.To == node {
			return false
		}
	}
	return true
}

// investigateEvidence 是调查证据。
type investigateEvidence struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// recoverRequest 是 recover 请求。
type recoverRequest struct {
	FailureKind  string `json:"failure_kind"`
	Attempts     int    `json:"attempts"`
	Budget       int    `json:"budget"`
	IsIdempotent bool   `json:"is_idempotent"`
}

// recover 实现 recover 命令。
func (c *CLI) recover(input string) (string, error) {
	var req recoverRequest
	if err := parseJSON(input, &req); err != nil {
		return jsonError(err)
	}

	action := "stop"
	waitMs := 0
	reason := ""

	switch req.FailureKind {
	case "transient":
		if req.Attempts >= 3 {
			action = "stop"
			reason = "max retries exhausted"
		} else if req.Budget <= 0 {
			action = "stop"
			waitMs = 0
			reason = "no budget remaining, cannot retry"
		} else {
			action = "retry"
			// 指数退避，受剩余预算限制，而非固定上限。
			backoff := math.Pow(2, float64(req.Attempts)) * 1000
			waitMs = int(math.Min(backoff, float64(req.Budget)*1000))
			reason = "transient failure, retry with backoff"
		}
	case "permanent":
		action = "switch"
		reason = "permanent failure, no retry"
	case "unknown":
		action = "check"
		waitMs = 0
		reason = "unknown result, verify state before retry"
	default:
		return jsonError(errors.New("recover: unknown failure kind"))
	}

	// 非幂等操作未知结果时，优先核对状态
	if req.FailureKind == "unknown" && !req.IsIdempotent {
		action = "check"
		reason = "non-idempotent operation, verify state first"
	}

	result := map[string]interface{}{
		"action":  action,
		"wait_ms": waitMs,
		"reason":  reason,
	}
	return marshalJSON(result)
}

// impactRequest 是 impact 请求。
type impactRequest struct {
	Nodes   []string                    `json:"nodes"`
	Edges   []struct{ From, To string } `json:"edges"`
	Changed string                      `json:"changed"`
}

// impact 实现 impact 命令。
func (c *CLI) impact(input string) (string, error) {
	var req impactRequest
	if err := parseJSON(input, &req); err != nil {
		return jsonError(err)
	}

	if req.Changed == "" {
		return jsonError(errors.New("impact: empty change"))
	}

	dependents := map[string][]string{}
	for _, edge := range req.Edges {
		dependents[edge.From] = append(dependents[edge.From], edge.To)
	}

	direct := dependents[req.Changed]
	seen := map[string]bool{}
	var indirect []string
	queue := []string{}
	for _, dep := range direct {
		seen[dep] = true
		queue = append(queue, dep)
	}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		for _, next := range dependents[node] {
			if !seen[next] {
				seen[next] = true
				indirect = append(indirect, next)
				queue = append(queue, next)
			}
		}
	}
	if indirect == nil {
		indirect = []string{}
	}

	// 排序保证稳定。
	sort.Strings(direct)
	sort.Strings(indirect)

	result := map[string]interface{}{
		"direct":   direct,
		"indirect": indirect,
		"path":     []string{req.Changed},
	}
	return marshalJSON(result)
}

// investigateRequest 是 investigate 请求。
type investigateRequest struct {
	Question string   `json:"question"`
	Needed   []string `json:"needed"`
	Evidence []struct {
		Name    string `json:"name"`
		Related string `json:"related"`
		Value   string `json:"value"`
	} `json:"evidence"`
}

// investigate 实现 investigate 命令。
func (c *CLI) investigate(input string) (string, error) {
	var req investigateRequest
	if err := parseJSON(input, &req); err != nil {
		return jsonError(err)
	}

	if req.Question == "" {
		return jsonError(errors.New("investigate: empty question"))
	}
	if len(req.Needed) == 0 {
		return jsonError(errors.New("investigate: empty requirement"))
	}

	// 按相关字段分组
	available := map[string][]investigateEvidence{}
	for _, e := range req.Evidence {
		available[e.Related] = append(available[e.Related], investigateEvidence{Name: e.Name, Value: e.Value})
	}

	var gaps []struct {
		Question string   `json:"question"`
		Evidence []string `json:"evidence"`
	}
	var contradictions []string
	var actions []string

	for _, reqName := range req.Needed {
		ev, ok := available[reqName]
		if !ok || len(ev) == 0 {
			gaps = append(gaps, struct {
				Question string   `json:"question"`
				Evidence []string `json:"evidence"`
			}{Question: reqName, Evidence: []string{}})
			continue
		}
		seen := map[string]bool{}
		first := true
		for _, e := range ev {
			if seen[e.Value] {
				continue
			}
			seen[e.Value] = true
			if first {
				first = false
				actions = append(actions, "verify "+reqName)
				continue
			}
			contradictions = append(contradictions, reqName)
		}
	}

	confident := len(gaps) == 0 && len(contradictions) == 0
	if gaps == nil {
		gaps = []struct {
			Question string   `json:"question"`
			Evidence []string `json:"evidence"`
		}{}
	}
	if contradictions == nil {
		contradictions = []string{}
	}
	if actions == nil {
		actions = []string{}
	}

	result := map[string]interface{}{
		"confident":      confident,
		"gaps":           gaps,
		"contradictions": contradictions,
		"actions":        actions,
	}
	return marshalJSON(result)
}

func main() {
	cli := NewCLI()
	os.Exit(cli.Run(os.Args[1:]))
}
