package redis

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync/atomic"

	goredis "github.com/redis/go-redis/v9"

	"github.com/flpcastro/the-500mb-club-go/internal/telemetry"
)

const maxPointsPerDevice = 2048

type Store struct {
	client *goredis.Client
	seq    uint64
}

type Config struct {
	Addr     string
	Password string
	DB       int
	PoolSize int
}

func New(cfg Config) *Store {
	poolSize := cfg.PoolSize
	if poolSize <= 0 {
		poolSize = 16
	}
	return &Store{
		client: goredis.NewClient(&goredis.Options{
			Addr:     cfg.Addr,
			Password: cfg.Password,
			DB:       cfg.DB,
			PoolSize: poolSize,
		}),
	}
}

func (s *Store) Ping(ctx context.Context) error {
	return s.client.Ping(ctx).Err()
}

func (s *Store) Insert(ctx context.Context, deviceID string, point telemetry.Point) error {
	k := key(deviceID)
	member := s.encode(point)
	pipe := s.client.Pipeline()
	pipe.ZAdd(ctx, k, goredis.Z{
		Score:  float64(point.TS),
		Member: member,
	})
	trimOldest(pipe, ctx, k)
	_, err := pipe.Exec(ctx)
	return err
}

func (s *Store) InsertBatch(ctx context.Context, deviceID string, points []telemetry.Point) error {
	k := key(deviceID)
	members := make([]goredis.Z, len(points))
	for i := range points {
		members[i] = goredis.Z{
			Score:  float64(points[i].TS),
			Member: s.encode(points[i]),
		}
	}
	pipe := s.client.Pipeline()
	pipe.ZAdd(ctx, k, members...)
	trimOldest(pipe, ctx, k)
	_, err := pipe.Exec(ctx)
	return err
}

func (s *Store) Range(ctx context.Context, deviceID string, from, to int64, limit int, cursor string) (telemetry.RangeResult, error) {
	offset := int64(0)
	if cursor != "" {
		parsed, err := parseCursor(cursor)
		if err != nil {
			return telemetry.RangeResult{}, err
		}
		offset = parsed
	}

	raw, err := s.client.ZRangeByScore(ctx, key(deviceID), &goredis.ZRangeBy{
		Min:    strconv.FormatInt(from, 10),
		Max:    strconv.FormatInt(to, 10),
		Offset: offset,
		Count:  int64(limit + 1),
	}).Result()
	if err != nil {
		return telemetry.RangeResult{}, err
	}

	points := make([]telemetry.Point, 0, min(limit, len(raw)))
	for i, item := range raw {
		if i == limit {
			next := strconv.FormatInt(offset+int64(limit), 10)
			return telemetry.RangeResult{Points: points, NextCursor: &next}, nil
		}
		point, err := decode(item)
		if err != nil {
			continue
		}
		points = append(points, point)
	}
	return telemetry.RangeResult{Points: points, NextCursor: nil}, nil
}

func (s *Store) Latest(ctx context.Context, deviceID string, limit int) ([]telemetry.Point, error) {
	raw, err := s.client.ZRevRange(ctx, key(deviceID), 0, int64(limit-1)).Result()
	if err != nil {
		return nil, err
	}
	points := make([]telemetry.Point, 0, len(raw))
	for i := len(raw) - 1; i >= 0; i-- {
		point, err := decode(raw[i])
		if err != nil {
			continue
		}
		points = append(points, point)
	}
	return points, nil
}

func (s *Store) Close() error {
	return s.client.Close()
}

func (s *Store) encode(p telemetry.Point) string {
	seq := atomic.AddUint64(&s.seq, 1)
	battery := ""
	if p.Battery != nil {
		battery = strconv.FormatFloat(*p.Battery, 'g', -1, 64)
	}
	return strings.Join([]string{
		strconv.FormatInt(p.TS, 10),
		strconv.FormatFloat(p.Lat, 'g', -1, 64),
		strconv.FormatFloat(p.Lon, 'g', -1, 64),
		battery,
		strconv.FormatFloat(p.AX, 'g', -1, 64),
		strconv.FormatFloat(p.AY, 'g', -1, 64),
		strconv.FormatFloat(p.AZ, 'g', -1, 64),
		strconv.FormatUint(seq, 36),
	}, "|")
}

func decode(value string) (telemetry.Point, error) {
	parts := strings.Split(value, "|")
	if len(parts) != 8 {
		return telemetry.Point{}, errors.New("invalid stored point")
	}
	ts, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return telemetry.Point{}, err
	}
	lat, err := strconv.ParseFloat(parts[1], 64)
	if err != nil {
		return telemetry.Point{}, err
	}
	lon, err := strconv.ParseFloat(parts[2], 64)
	if err != nil {
		return telemetry.Point{}, err
	}
	var battery *float64
	if parts[3] != "" {
		value, err := strconv.ParseFloat(parts[3], 64)
		if err != nil {
			return telemetry.Point{}, err
		}
		battery = &value
	}
	ax, err := strconv.ParseFloat(parts[4], 64)
	if err != nil {
		return telemetry.Point{}, err
	}
	ay, err := strconv.ParseFloat(parts[5], 64)
	if err != nil {
		return telemetry.Point{}, err
	}
	az, err := strconv.ParseFloat(parts[6], 64)
	if err != nil {
		return telemetry.Point{}, err
	}
	return telemetry.Point{
		TS:      ts,
		Lat:     lat,
		Lon:     lon,
		Battery: battery,
		AX:      ax,
		AY:      ay,
		AZ:      az,
	}, nil
}

func key(deviceID string) string {
	return "tel:{" + deviceID + "}"
}

func trimOldest(pipe goredis.Pipeliner, ctx context.Context, key string) {
	pipe.ZRemRangeByRank(ctx, key, 0, -maxPointsPerDevice-1)
}

func parseCursor(cursor string) (int64, error) {
	offset, err := strconv.ParseInt(cursor, 10, 64)
	if err != nil || offset < 0 {
		return 0, errors.New("invalid cursor")
	}
	return offset, nil
}
