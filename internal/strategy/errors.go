package strategy

import "errors"

var (
	ErrNoMetrics         = errors.New("strategy: no metrics provided")
	ErrNegativeWeight    = errors.New("strategy: negative weight")
	ErrZeroWeight        = errors.New("strategy: total weight is zero")
	ErrLengthMismatch    = errors.New("strategy: length mismatch")
	ErrEmptyRequirement  = errors.New("strategy: empty requirement")
	ErrUnknownMetricType = errors.New("strategy: unknown metric type")
)
