package telemetry

import (
	"encoding/json"
	"testing"
)

func TestValidDeviceID(t *testing.T) {
	tests := []struct {
		name string
		id   string
		want bool
	}{
		{name: "simple", id: "device-01_ok", want: true},
		{name: "empty", id: "", want: false},
		{name: "too long", id: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", want: false},
		{name: "invalid char", id: "device.01", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ValidDeviceID(tt.id); got != tt.want {
				t.Fatalf("ValidDeviceID(%q) = %v, want %v", tt.id, got, tt.want)
			}
		})
	}
}

func TestPointUnmarshalRequiresNumericFields(t *testing.T) {
	var point Point
	err := json.Unmarshal([]byte(`{"ts":1,"lat":0,"lon":0,"ax":0,"ay":0}`), &point)
	if err == nil {
		t.Fatal("expected missing az to fail")
	}
}

func TestPointValidateAcceptsZeroCoordinatesAndAcceleration(t *testing.T) {
	var point Point
	err := json.Unmarshal([]byte(`{"ts":1,"lat":0,"lon":0,"battery":0,"ax":0,"ay":0,"az":0}`), &point)
	if err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if err := point.Validate(); err != nil {
		t.Fatalf("Validate failed: %v", err)
	}
}

func TestComputeAnomaly(t *testing.T) {
	points := make([]Point, 8)
	for i := range points {
		points[i] = Point{TS: int64(i + 1), AX: 0, AY: 0, AZ: 10}
	}
	points[7].AZ = 20

	result, err := ComputeAnomaly(points)
	if err != nil {
		t.Fatalf("ComputeAnomaly failed: %v", err)
	}
	if result.Samples != 8 {
		t.Fatalf("samples = %d, want 8", result.Samples)
	}
	if result.ZScore <= 0 {
		t.Fatalf("z_score = %f, want positive", result.ZScore)
	}
}
