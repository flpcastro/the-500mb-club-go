package telemetry

import (
	"encoding/json"
	"errors"
	"math"
)

var (
	ErrInvalidDeviceID = errors.New("invalid device id")
	ErrInvalidPoint    = errors.New("invalid telemetry point")
	ErrTooFewSamples   = errors.New("too few samples")
)

type Point struct {
	TS      int64    `json:"ts"`
	Lat     float64  `json:"lat"`
	Lon     float64  `json:"lon"`
	Battery *float64 `json:"battery,omitempty"`
	AX      float64  `json:"ax"`
	AY      float64  `json:"ay"`
	AZ      float64  `json:"az"`
}

func (p *Point) UnmarshalJSON(data []byte) error {
	var raw struct {
		TS      *int64   `json:"ts"`
		Lat     *float64 `json:"lat"`
		Lon     *float64 `json:"lon"`
		Battery *float64 `json:"battery"`
		AX      *float64 `json:"ax"`
		AY      *float64 `json:"ay"`
		AZ      *float64 `json:"az"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw.TS == nil || raw.Lat == nil || raw.Lon == nil || raw.AX == nil || raw.AY == nil || raw.AZ == nil {
		return ErrInvalidPoint
	}
	p.TS = *raw.TS
	p.Lat = *raw.Lat
	p.Lon = *raw.Lon
	p.Battery = raw.Battery
	p.AX = *raw.AX
	p.AY = *raw.AY
	p.AZ = *raw.AZ
	return nil
}

type BatchRequest struct {
	Points []Point `json:"points"`
}

type RangeResult struct {
	Points     []Point `json:"points"`
	NextCursor *string `json:"next_cursor"`
}

type AnomalyResult struct {
	ZScore    float64 `json:"z_score"`
	Samples   int     `json:"samples"`
	Anomalous bool    `json:"anomalous"`
	Mean      float64 `json:"mean"`
	StdDev    float64 `json:"stddev"`
}

func ValidDeviceID(id string) bool {
	if len(id) == 0 || len(id) > 64 {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if (c >= 'a' && c <= 'z') ||
			(c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') ||
			c == '_' || c == '-' {
			continue
		}
		return false
	}
	return true
}

func (p Point) Validate() error {
	if p.TS <= 0 {
		return ErrInvalidPoint
	}
	if !finiteIn(p.Lat, -90, 90) || !finiteIn(p.Lon, -180, 180) {
		return ErrInvalidPoint
	}
	if p.Battery != nil && !finiteIn(*p.Battery, 0, 1) {
		return ErrInvalidPoint
	}
	if !isFinite(p.AX) || !isFinite(p.AY) || !isFinite(p.AZ) {
		return ErrInvalidPoint
	}
	return nil
}

func ValidateBatch(points []Point) error {
	if len(points) == 0 || len(points) > 100 {
		return ErrInvalidPoint
	}
	for i := range points {
		if err := points[i].Validate(); err != nil {
			return err
		}
	}
	return nil
}

func ComputeAnomaly(points []Point) (AnomalyResult, error) {
	n := len(points)
	if n < 8 {
		return AnomalyResult{}, ErrTooFewSamples
	}
	var sum float64
	mags := make([]float64, n)
	for i, p := range points {
		mag := math.Sqrt(p.AX*p.AX + p.AY*p.AY + p.AZ*p.AZ)
		mags[i] = mag
		sum += mag
	}
	mean := sum / float64(n)
	var variance float64
	for _, mag := range mags {
		delta := mag - mean
		variance += delta * delta
	}
	stddev := math.Sqrt(variance / float64(n))
	var z float64
	if stddev > 0 {
		z = (mags[n-1] - mean) / stddev
	}
	return AnomalyResult{
		ZScore:    z,
		Samples:   n,
		Anomalous: z > 3,
		Mean:      mean,
		StdDev:    stddev,
	}, nil
}

func finiteIn(value, min, max float64) bool {
	return isFinite(value) && value >= min && value <= max
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
