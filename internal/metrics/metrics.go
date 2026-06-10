package metrics

import (
	"fmt"
	"io"
	"sync/atomic"
)

type Metrics struct {
	requests uint64
	errors   uint64
	accepted uint64
}

func (m *Metrics) IncRequest() {
	atomic.AddUint64(&m.requests, 1)
}

func (m *Metrics) IncError() {
	atomic.AddUint64(&m.errors, 1)
}

func (m *Metrics) AddAccepted(n int) {
	atomic.AddUint64(&m.accepted, uint64(n))
}

func (m *Metrics) WritePrometheus(w io.Writer) {
	requests := atomic.LoadUint64(&m.requests)
	errors := atomic.LoadUint64(&m.errors)
	fmt.Fprintf(w, "# TYPE http_requests_total counter\nhttp_requests_total %d\n", requests)
	fmt.Fprintf(w, "# TYPE http_request_errors_total counter\nhttp_request_errors_total %d\n", errors)
	fmt.Fprintf(w, "# TYPE telemetry_points_accepted_total counter\ntelemetry_points_accepted_total %d\n", atomic.LoadUint64(&m.accepted))
}
