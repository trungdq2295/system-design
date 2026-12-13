package httpapi

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/trungdq2295/realtime-service/internal/domain"
	"github.com/trungdq2295/realtime-service/internal/usecase"
)

const keepAliveInterval = 15 * time.Second

type Handler struct {
	hub        *usecase.Hub
	instanceID string
	log        *slog.Logger
}

func NewHandler(hub *usecase.Hub, instanceID string, log *slog.Logger) *Handler {
	return &Handler{hub: hub, instanceID: instanceID, log: log}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/videos/{videoId}/comments/stream", h.stream)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	return mux
}

func (h *Handler) stream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	// Browsers send Last-Event-ID on reconnect; the query param makes it easy to test with curl.
	lastID := r.Header.Get("Last-Event-ID")
	if lastID == "" {
		lastID = r.URL.Query().Get("lastEventId")
	}
	var lastSent int64
	if lastID != "" {
		id, err := strconv.ParseInt(lastID, 10, 64)
		if err != nil {
			http.Error(w, "Last-Event-ID must be an integer", http.StatusBadRequest)
			return
		}
		lastSent = id
	}

	videoID := r.PathValue("videoId")
	viewer, missed, err := h.hub.Join(r.Context(), videoID, lastSent)
	if err != nil {
		h.log.Error("join stream", "videoId", videoID, "err", err)
		http.Error(w, "cannot open stream", http.StatusServiceUnavailable)
		return
	}
	defer h.hub.Leave(viewer)

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	w.Header().Set("X-Instance-Id", h.instanceID)
	fmt.Fprintf(w, "event: connected\ndata: {\"instance\":%q}\n\n", h.instanceID)
	flusher.Flush()

	send := func(c domain.Comment) error {
		if c.ID <= lastSent {
			return nil
		}
		data, err := json.Marshal(c)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "id: %d\nevent: comment\ndata: %s\n\n", c.ID, data); err != nil {
			return err
		}
		lastSent = c.ID
		flusher.Flush()
		return nil
	}

	for _, c := range missed {
		if err := send(c); err != nil {
			return
		}
	}

	keepAlive := time.NewTicker(keepAliveInterval)
	defer keepAlive.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case c := <-viewer.Comments:
			if err := send(c); err != nil {
				return
			}
		case <-keepAlive.C:
			if _, err := fmt.Fprint(w, ": ping\n\n"); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}
