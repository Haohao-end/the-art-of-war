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

// RecoverResult 是恢复决策结果。
type RecoverResult struct {
	Action   string
	WaitTime time.Duration
	Retry    bool
	Stop     bool
	Reason   string
}

// Backoff 计算重试退避时间。按尝试次数指数增长，饱和避免 time.Duration 溢出，
// 上限 128ms，不设固定业务阈值。
func Backoff(attempts int) time.Duration {
	if attempts < 0 {
		attempts = 0
	}
	d := time.Millisecond
	for i := 0; i < attempts; i++ {
		// 饱和：超过 128ms 后不再增长（2^7 ms = 128ms）。
		if d >= 128*time.Millisecond {
			return d
		}
		d *= 2
	}
	return d
}

// Recover 根据失败类型、重试次数和预算选择恢复策略。
// 与 CLI 共享同一套判断逻辑：明确失败 / 结果未知 / 重试预算耗尽 / 可安全重复 / 不可安全重复。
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
