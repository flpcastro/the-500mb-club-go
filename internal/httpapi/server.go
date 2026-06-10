package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/flpcastro/the-500mb-club-go/internal/metrics"
	"github.com/flpcastro/the-500mb-club-go/internal/storage"
	"github.com/flpcastro/the-500mb-club-go/internal/telemetry"
)

type Server struct {
	instanceID string
	bodyLimit  int64
	store      storage.Store
	metrics    *metrics.Metrics
}

func New(instanceID string, bodyLimit int64, store storage.Store, metrics *metrics.Metrics) *Server {
	return &Server{
		instanceID: instanceID,
		bodyLimit:  bodyLimit,
		store:      store,
		metrics:    metrics,
	}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Instance-Id", s.instanceID)
	s.metrics.IncRequest()

	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/healthz":
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	case r.Method == http.MethodGet && r.URL.Path == "/readyz":
		s.handleReadyz(w, r)
	case r.Method == http.MethodGet && r.URL.Path == "/metrics":
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		s.metrics.WritePrometheus(w)
	case strings.HasPrefix(r.URL.Path, "/devices/"):
		s.handleDeviceRoute(w, r)
	default:
		s.writeError(w, http.StatusNotFound)
	}
}

func (s *Server) handleReadyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 150*time.Millisecond)
	defer cancel()
	if err := s.store.Ping(ctx); err != nil {
		s.writeError(w, http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *Server) handleDeviceRoute(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/devices/")
	id, suffix, ok := strings.Cut(rest, "/")
	if !ok || !telemetry.ValidDeviceID(id) {
		s.writeError(w, http.StatusBadRequest)
		return
	}

	switch {
	case suffix == "telemetry" && r.Method == http.MethodPost:
		s.handlePostTelemetry(w, r, id)
	case suffix == "telemetry" && r.Method == http.MethodGet:
		s.handleGetTelemetry(w, r, id)
	case suffix == "telemetry/batch" && r.Method == http.MethodPost:
		s.handlePostBatch(w, r, id)
	case suffix == "anomaly" && r.Method == http.MethodGet:
		s.handleAnomaly(w, r, id)
	default:
		s.writeError(w, http.StatusNotFound)
	}
}

func (s *Server) handlePostTelemetry(w http.ResponseWriter, r *http.Request, deviceID string) {
	var point telemetry.Point
	if err := s.decodeJSON(w, r, &point); err != nil {
		return
	}
	if err := point.Validate(); err != nil {
		s.writeError(w, http.StatusBadRequest)
		return
	}
	if err := s.store.Insert(r.Context(), deviceID, point); err != nil {
		s.writeError(w, http.StatusServiceUnavailable)
		return
	}
	s.metrics.AddAccepted(1)
	w.WriteHeader(http.StatusAccepted)
}

func (s *Server) handlePostBatch(w http.ResponseWriter, r *http.Request, deviceID string) {
	var batch telemetry.BatchRequest
	if err := s.decodeJSON(w, r, &batch); err != nil {
		return
	}
	if len(batch.Points) > 100 {
		s.writeError(w, http.StatusRequestEntityTooLarge)
		return
	}
	if err := telemetry.ValidateBatch(batch.Points); err != nil {
		s.writeError(w, http.StatusBadRequest)
		return
	}
	if err := s.store.InsertBatch(r.Context(), deviceID, batch.Points); err != nil {
		s.writeError(w, http.StatusServiceUnavailable)
		return
	}
	s.metrics.AddAccepted(len(batch.Points))
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(struct {
		Accepted int `json:"accepted"`
	}{Accepted: len(batch.Points)})
}

func (s *Server) handleGetTelemetry(w http.ResponseWriter, r *http.Request, deviceID string) {
	query := r.URL.Query()
	from, err := parseRequiredInt64(query.Get("from"))
	if err != nil {
		s.writeError(w, http.StatusBadRequest)
		return
	}
	to, err := parseRequiredInt64(query.Get("to"))
	if err != nil || from > to {
		s.writeError(w, http.StatusBadRequest)
		return
	}
	limit := 100
	if raw := query.Get("limit"); raw != "" {
		limit64, err := strconv.ParseInt(raw, 10, 32)
		if err != nil {
			s.writeError(w, http.StatusBadRequest)
			return
		}
		limit = int(limit64)
	}
	if limit < 1 || limit > 500 {
		s.writeError(w, http.StatusBadRequest)
		return
	}
	result, err := s.store.Range(r.Context(), deviceID, from, to, limit, query.Get("cursor"))
	if err != nil {
		s.writeError(w, http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}

func (s *Server) handleAnomaly(w http.ResponseWriter, r *http.Request, deviceID string) {
	points, err := s.store.Latest(r.Context(), deviceID, 256)
	if err != nil {
		s.writeError(w, http.StatusServiceUnavailable)
		return
	}
	result, err := telemetry.ComputeAnomaly(points)
	if errors.Is(err, telemetry.ErrTooFewSamples) {
		s.writeError(w, http.StatusNotFound)
		return
	}
	if err != nil {
		s.writeError(w, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}

func (s *Server) decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	if r.Body == nil {
		s.writeError(w, http.StatusBadRequest)
		return errors.New("empty body")
	}
	r.Body = http.MaxBytesReader(w, r.Body, s.bodyLimit)
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(dst); err != nil {
		if strings.Contains(err.Error(), "request body too large") {
			s.writeError(w, http.StatusRequestEntityTooLarge)
			return err
		}
		s.writeError(w, http.StatusBadRequest)
		return err
	}
	return nil
}

func (s *Server) writeError(w http.ResponseWriter, status int) {
	s.metrics.IncError()
	w.WriteHeader(status)
}

func parseRequiredInt64(raw string) (int64, error) {
	if raw == "" {
		return 0, errors.New("missing")
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, err
	}
	return value, nil
}
