package strategy

import (
	"errors"
	"time"
)

// Chapter 11 九地篇：故障恢复。
// 因地制宜，审势而动。根据错误类型选择合理恢复策略。

// FailureKind 是失败类型。
type FailureKind string

const (
	// Transient 瞬态失败，可重试。
	Transient FailureKind = "transient"
	// Permanent 永久失败，重试无意义。
	Permanent FailureKind = "permanent"
	// Unknown 未知失败，需先核对状态。
	Unknown FailureKind = "unknown"
)

// RecoveryOption 是恢复方案。
type RecoveryOption struct {
	Kind        FailureKind
	Action      string
	Description string
}

// RecoverResult 是恢复决策结果。
type RecoverResult struct {
	Action   string
	WaitTime time.Duration
	Retry    bool
	Stop     bool
	Reason   string
}

// Recover 根据失败类型、重试次数和预算选择恢复策略。
func Recover(kind FailureKind, attempts int, budget int) (*RecoverResult, error) {
	if budget < 0 {
		return nil, ErrNegativeBudget
	}
	if attempts < 0 {
		return nil, ErrNegativeAttempts
	}
	switch kind {
	case Permanent:
		return &RecoverResult{
			Action: "switch",
			Stop:   true,
			Reason: "permanent failure, no retry",
		}, nil
	case Transient:
		// 仅当尝试次数耗尽（attempts >= budget）时停止；预算未耗尽时重试。
		if attempts >= budget {
			return &RecoverResult{
				Action: "stop",
				Stop:   true,
				Reason: "max retries exhausted by budget",
			}, nil
		}
		return &RecoverResult{
			Action:   "retry",
			Retry:    true,
			WaitTime: Backoff(attempts),
			Reason:   "transient failure, retry",
		}, nil
	case Unknown:
		return &RecoverResult{
			Action:   "check",
			WaitTime: Backoff(0),
			Reason:   "unknown result, verify state before retry",
		}, nil
	default:
		return nil, ErrUnknownFailureKind
	}
}

// ErrNegativeBudget 预算为负数。
var ErrNegativeBudget = errors.New("strategy: negative budget")

// ErrNegativeAttempts 重试次数为负数。
var ErrNegativeAttempts = errors.New("strategy: negative attempts")

// ErrUnknownFailureKind 未知失败类型。
var ErrUnknownFailureKind = errors.New("strategy: unknown failure kind")

// IsRetryable 判断是否可重试。
func IsRetryable(kind FailureKind) bool {
	return kind == Transient
}

// RecoveryPlan 生成恢复计划。
func RecoveryPlan(kind FailureKind, attempts int, budget int) (*RecoverResult, error) {
	return Recover(kind, attempts, budget)
}
