package strategy

import (
	"fmt"
)

// Chapter 4 军形篇：系统稳定性。
// 先为不可胜，以待敌之可胜。状态机必须保持不变量：
// 任何状态都允许恢复，但只有 Running 允许消费。

// State 是系统状态。
type State int

const (
	Idle State = iota
	Running
	Paused
	Failing
	Recovering
	Stopped
)

var stateNames = map[State]string{
	Idle:       "Idle",
	Running:    "Running",
	Paused:     "Paused",
	Failing:    "Failing",
	Recovering: "Recovering",
	Stopped:    "Stopped",
}

func (s State) String() string {
	if name, ok := stateNames[s]; ok {
		return name
	}
	return fmt.Sprintf("State(%d)", s)
}

// Machine 是有限状态机。
type Machine struct {
	state State
}

// NewMachine 创建初始状态为 Idle 的状态机。
func NewMachine() *Machine {
	return &Machine{state: Idle}
}

// State 返回当前状态。
func (m *Machine) State() State {
	return m.state
}

// IsIdle 返回是否处于空闲。
func (m *Machine) IsIdle() bool {
	return m.state == Idle
}

// IsRunning 返回是否处于运行。
func (m *Machine) IsRunning() bool {
	return m.state == Running
}

// IsFailed 返回是否处于失败。
func (m *Machine) IsFailed() bool {
	return m.state == Failing
}

// IsStopped 返回是否已停止。
func (m *Machine) IsStopped() bool {
	return m.state == Stopped
}

// ErrInvalidTransition 是非法状态转换。
type ErrInvalidTransition struct {
	From State
	To   State
}

func (e *ErrInvalidTransition) Error() string {
	return fmt.Sprintf("strategy: cannot transition from %s to %s", e.From, e.To)
}

// Transition 尝试状态转换。
func (m *Machine) Transition(to State) error {
	switch m.state {
	case Idle:
		switch to {
		case Running, Stopped:
			m.state = to
			return nil
		}
	case Running:
		switch to {
		case Paused, Failing, Stopped:
			m.state = to
			return nil
		}
	case Paused:
		switch to {
		case Running, Stopped:
			m.state = to
			return nil
		}
	case Failing:
		switch to {
		case Recovering, Stopped:
			m.state = to
			return nil
		}
	case Recovering:
		switch to {
		case Running, Failing, Stopped:
			m.state = to
			return nil
		}
	case Stopped:
		switch to {
		case Idle:
			m.state = to
			return nil
		}
	}
	return &ErrInvalidTransition{From: m.state, To: to}
}

// Start 开始运行。
func (m *Machine) Start() error {
	return m.Transition(Running)
}

// Pause 暂停运行。
func (m *Machine) Pause() error {
	return m.Transition(Paused)
}

// Resume 恢复运行。
func (m *Machine) Resume() error {
	return m.Transition(Running)
}

// Fail 标记系统失败。
func (m *Machine) Fail() error {
	return m.Transition(Failing)
}

// Recover 尝试恢复。
func (m *Machine) Recover() error {
	return m.Transition(Recovering)
}

// Stop 停止系统。
func (m *Machine) Stop() error {
	return m.Transition(Stopped)
}

// Reset 重置为空闲。
func (m *Machine) Reset() error {
	return m.Transition(Idle)
}

// Process 处理任务。只有 Running 状态允许处理。
func (m *Machine) Process() error {
	if !m.IsRunning() {
		return &ErrInvalidTransition{From: m.state, To: Running}
	}
	return nil
}

// Condition 是 Guard 的判据，可区分满足、失败、未知。
type Condition struct {
	Name    string
	Unknown bool
}

// Guard 检查执行前置条件。
func Guard(machine *Machine, conditions []Condition) (string, error) {
	if !machine.IsRunning() {
		return fmt.Sprintf("not running: %s", machine.State()), nil
	}
	for _, cond := range conditions {
		if cond.Unknown {
			return fmt.Sprintf("unknown: %s", cond.Name), nil
		}
	}
	return "ok", nil
}

// GuardStatus 返回 guard 状态：ok / blocked / unknown。
func GuardStatus(machine *Machine, conditions []Condition) string {
	if !machine.IsRunning() {
		return "blocked"
	}
	for _, cond := range conditions {
		if cond.Unknown {
			return "unknown"
		}
	}
	return "ok"
}
