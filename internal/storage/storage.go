package storage

import (
	"context"

	"github.com/flpcastro/the-500mb-club-go/internal/telemetry"
)

type Store interface {
	Ping(ctx context.Context) error
	Insert(ctx context.Context, deviceID string, point telemetry.Point) error
	InsertBatch(ctx context.Context, deviceID string, points []telemetry.Point) error
	Range(ctx context.Context, deviceID string, from, to int64, limit int, cursor string) (telemetry.RangeResult, error)
	Latest(ctx context.Context, deviceID string, limit int) ([]telemetry.Point, error)
	Close() error
}
