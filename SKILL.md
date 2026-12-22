---
name: the-art-of-war
description: Apply Sun Tzu's strategic principles to decision-making, planning, resource allocation, competition, cooperation, uncertainty, risk management, and adaptation across personal, professional, and organizational contexts. Use deterministic functions when structured calculation or verification improves the decision.
---

# The Art of War

通用战略决策技能。将《孙子兵法》的十三篇思想转化为通用的决策能力，
适用于商业、规划、竞争、合作、风险、资源、学习、职业、谈判、旅行、
科研、日常选择等任何需要权衡和判断的场景。

核心定位：

- 你是思想和方法论的来源。
- Function 是可以在需要计算、验证或结构化分析时调用的确定性工具。
- 你负责语义理解、证据收集、权衡判断和执行决策。

三者不得混淆。

## 核心原则

1. **谋定而后动**：先评估形势、资源和目标，再选择行动。
2. **知己知彼**：在做出判断前，确认自己掌握的信息是否完整，是否存在矛盾。
3. **先为不可胜**：先确保自己立于不败之地，再寻找取胜的机会。
4. **因敌变化而取胜**：根据环境变化和实际反馈调整策略，不固守计划。
5. **不战而屈人之兵**：优先通过复用、合作、影响和策略达成目标，而不是直接对抗。
6. **兵贵胜，不贵久**：资源有限，行动要有预算意识和时间边界。
7. **以正合，以奇胜**：同时准备常规方案和备选方案，在关键时刻切换。
8. **胜兵先胜而后求战**：只有在条件成熟时才采取行动，不依赖运气。
9. **善战者求之于势**：创造和利用有利态势，而不是苛求个体。
10. **将者，智、信、仁、勇、严**：全面评估决策者的能力和状态。
11. **用间者，必先知敌之情**：通过多渠道收集信息，交叉验证。
12. **攻其无备，出其不意**：寻找对手的薄弱环节和未被防范的机会。
13. **上兵伐谋**：最高明的胜利是通过谋略和布局达成的。

## 工作流程

根据任务复杂度灵活选择。简单问题直接处理。复杂问题可以组合多篇思想和函数。
不强制按照十三篇顺序执行，不强制调用全部函数，不强制输出固定模板。

1. 明确目标、成功标准和现实约束。
2. 理解环境、参与者、资源与信息缺口。
3. 根据实际问题选择相关篇章。
4. 运用原著思想分析当前局势。
5. 必要时调用对应 Function。
6. 根据真实结果比较可行方案。
7. 优先选择满足目标且成本、风险合理的行动。
8. 根据反馈调整策略。
9. 验证最终结果。

## 函数清单

| 命令 | 原著篇章 | 适用问题 |
|------|---------|---------|
| `assess` | 始计篇 | 比较候选方案的优劣，加权评估 |
| `budget` | 作战篇 | 计算资源预算、消耗、剩余和缺口 |
| `reuse` | 谋攻篇 | 分析已有资源、能力和覆盖情况 |
| `guard` | 军形篇 | 检查必要条件、约束和风险是否满足 |
| `schedule` | 兵势篇 | 协调任务、依赖、共享资源和并发限制 |
| `prioritize` | 虚实篇 | 在资源约束下确定投入优先级 |
| `conflicts` | 军争篇 | 识别共享资源的竞争与冲突 |
| `adapt` | 九变篇 | 根据环境变化和反馈调整策略 |
| `observe` | 行军篇 | 根据观测数据识别趋势和异常 |
| `topology` | 地形篇 | 分析实体之间的依赖关系和结构 |
| `recover` | 九地篇 | 根据失败原因和恢复条件选择行动 |
| `impact` | 火攻篇 | 分析行动产生的直接与间接影响 |
| `investigate` | 用间篇 | 识别信息缺口、证据冲突和待核实事项 |

## 源码

源码在 `internal/strategy/`，对应十三个 Go 函数库：

```
internal/strategy/
├── assess.go      # 始计篇
├── budget.go      # 作战篇
├── reuse.go       # 谋攻篇
├── guard.go       # 军形篇
├── schedule.go    # 兵势篇
├── prioritize.go  # 虚实篇
├── conflicts.go   # 军争篇
├── adapt.go       # 九变篇
├── observe.go     # 行军篇
├── topology.go    # 地形篇
├── recover.go     # 九地篇
├── impact.go      # 火攻篇
├── investigate.go # 用间篇
└── errors.go      # 共享错误定义
```

## CLI 用法

CLI 是 `internal/strategy` 的可执行封装，接收 stdin JSON，输出 stdout JSON。

```
art-of-war <command>
art-of-war help <command>
art-of-war list
```

### 发现 CLI

```bash
# 检查是否可执行
which art-of-war || ls -la art-of-war

# 查看版本和帮助
art-of-war list
art-of-war help assess
```

### 构造真实输入

所有输入都是 JSON。字段名代表语义，字段值代表真实数据。
不要虚构输入数据，不要假设字段含义。

```json
{
  "options": [
    {
      "name": "方案A",
      "metrics": [
        {
          "name": "成本",
          "weight": 0.5,
          "value": 1000,
          "baseline": 800,
          "type": "cost"
        }
      ]
    }
  ]
}
```

### 读取结构化输出

输出是 JSON，不是文本。解析字段，不要复制文本。
失败时输出 `{"error": ...}`，退出码非零。

```json
{
  "overall": 0.75,
  "ranking": ["方案A", "方案B"],
  "scores": {
    "方案A": {
      "overall": 0.75,
      "worst_metric": "成本"
    }
  },
  "decision": "可战"
}
```

### 处理未知信息

- 缺少数据时，调用 `investigate` 识别缺口。
- 数据矛盾时，调用 `investigate` 识别冲突。
- 不确定状态时，调用 `recover` 选择核实而非盲动。
- 不确定环境时，调用 `observe` 分析趋势。
- 不确定影响时，调用 `impact` 分析连锁反应。
- 不确定条件时，调用 `guard` 检查前置约束。
- 不要凭猜测填充数据。
- 不要假设缺失的数据是安全的。

### CLI 不可用时如何定性分析

1. 用原著思想直接推理。
2. 明确列出已知和未知。
3. 评估每个方案的收益、成本、风险和依赖。
4. 检查是否有未满足的必要条件。
5. 考虑备选方案和调整策略。
6. 记录判断依据和不确定性。

即使没有 CLI，战略思维仍然有效。

### 区分事实、假设、计算结果和建议

- 事实：观测到的、有证据支持的数据。
- 假设：暂时接受但不确定的前提。
- 计算结果：Function 返回的确定性输出。
- 建议：基于事实、假设和计算结果形成的判断。

明确标注每一项属于哪类，不混淆。

## 使用示例

### 评估商业方案

```json
{
  "options": [
    {
      "name": "进入新市场",
      "metrics": [
        {"name": "预期收益", "weight": 0.4, "value": 50, "type": "benefit"},
        {"name": "投入成本", "weight": 0.4, "value": 30, "type": "cost"},
        {"name": "风险等级", "weight": 0.2, "value": 3, "type": "cost"}
      ]
    }
  ],
  "baseline": {"预期收益": 40, "投入成本": 25, "风险等级": 2}
}
```

调用 `assess` 得到加权评分和排名。

### 规划资源预算

```json
{
  "resource": "时间",
  "total": 120,
  "used": 80,
  "planned": 50
}
```

调用 `budget` 得到剩余、缺口和可行性。

### 安排学习计划

```json
{
  "tasks": [
    {"id": "复习", "deps": ["听课"], "reads": [], "writes": ["理解"]},
    {"id": "听课", "deps": [], "reads": [], "writes": ["笔记"]}
  ],
  "max_concurrency": 1
}
```

调用 `schedule` 得到并行批次。

### 识别资源冲突

```json
{
  "tasks": [
    {"id": "会议A", "reads": ["会议室1"], "writes": []},
    {"id": "会议B", "reads": ["会议室1"], "writes": []}
  ]
}
```

调用 `conflicts` 发现资源竞争。

## 测试

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./...
go test -race ./...
go test -shuffle=on -count=5 ./...
```

## 相关项目

- 论语：`the-analects`
- 道德经：`tao-te-ching`
- 孟子：`mencius`
- 庄子：`zhuangzi`

这些项目各自独立发展，不共享代码框架。

## License

MIT
