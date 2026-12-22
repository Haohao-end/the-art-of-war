# The Art of War

Ancient wisdom for modern strategic decisions.

The Art of War is a general-purpose strategic decision Agent Skill based on Sun Tzu's classic text. It applies the thirteen chapters of strategic thought to decision-making, planning, resource allocation, competition, cooperation, uncertainty, risk management, and adaptation.

Applicable domains include but are not limited to:

- business and commerce
- strategic planning
- market competition
- resource allocation
- project management
- learning and education
- career development
- negotiation and cooperation
- travel planning
- scientific research
- software engineering
- daily personal decisions

These domains are examples only, not a functional whitelist. The same functions work across all domains without modification.

## Project Structure

```
.
├── main.go                 # CLI executable: stdin JSON -> stdout JSON
├── main_test.go            # end-to-end tests
├── go.mod                  # module github.com/Haohao-end/the-art-of-war
└── internal/strategy/      # thirteen strategic function libraries
    ├── assess.go           # Chapter 1: decision evaluation
    ├── budget.go           # Chapter 2: resource budgeting
    ├── reuse.go            # Chapter 3: capability reuse and coverage
    ├── guard.go            # Chapter 4: prerequisite checking
    ├── schedule.go         # Chapter 5: dependency-based scheduling
    ├── prioritize.go       # Chapter 6: resource-constrained prioritization
    ├── conflicts.go        # Chapter 7: resource conflict detection
    ├── adapt.go            # Chapter 8: dynamic strategy switching
    ├── observe.go          # Chapter 9: health monitoring and anomaly detection
    ├── topology.go         # Chapter 10: dependency graph analysis
    ├── recover.go          # Chapter 11: failure recovery strategy
    ├── impact.go           # Chapter 12: change impact analysis
    ├── investigate.go      # Chapter 13: evidence gap and contradiction analysis
    └── errors.go           # shared error definitions
```

## Positioning

This is a strategic decision skill, not a software development tool.

The thirteen chapters represent universal strategic principles. The functions are deterministic computation tools available when calculation, verification, or structured analysis improves the decision. The Agent (you) handles semantics, evidence collection, and decision-making.

## Quick Start

```bash
# Build
go build -o art-of-war .

# List all commands
./art-of-war list

# View command help
./art-of-war help assess

# Run with stdin JSON
echo '{"options":[{"name":"A","metrics":[{"name":"cost","weight":1,"value":10,"baseline":20,"type":"cost"}]}]}' | ./art-of-war assess
```

## Commands

| Command | Chapter | Problem |
|---------|---------|---------|
| `assess` | 始计篇 | Compare and rank candidate options with weighted scoring |
| `budget` | 作战篇 | Calculate resource budget, consumption, remaining, and shortfall |
| `reuse` | 谋攻篇 | Analyze existing resources, capabilities, and coverage |
| `guard` | 军形篇 | Check prerequisites, constraints, and risks before action |
| `schedule` | 兵势篇 | Coordinate tasks, dependencies, shared resources, and concurrency |
| `prioritize` | 虚实篇 | Determine resource allocation priority under constraints |
| `conflicts` | 军争篇 | Detect resource competition and conflicts |
| `adapt` | 九变篇 | Adjust strategy based on environmental changes and feedback |
| `observe` | 行军篇 | Identify trends and anomalies from real observations |
| `topology` | 地形篇 | Analyze dependency relationships and structure between entities |
| `recover` | 九地篇 | Choose continue, adjust, restore, verify, or stop |
| `impact` | 火攻篇 | Analyze direct and indirect impact of actions or changes |
| `investigate` | 用间篇 | Identify information gaps, evidence conflicts, and sources |

## Testing

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./...
go test -race ./...
go test -shuffle=on -count=5 ./...
```

## License

MIT License, see [LICENSE](LICENSE).
