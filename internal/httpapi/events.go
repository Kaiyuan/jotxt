package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type sseClient struct {
	ch       chan []byte
	clientID string
}

type eventHub struct {
	mu      sync.RWMutex
	clients map[string]map[*sseClient]struct{}
}

func newEventHub() *eventHub {
	return &eventHub{clients: map[string]map[*sseClient]struct{}{}}
}

func (h *eventHub) subscribe(userID, clientID string) *sseClient {
	c := &sseClient{ch: make(chan []byte, 16), clientID: clientID}
	h.mu.Lock()
	if h.clients[userID] == nil {
		h.clients[userID] = map[*sseClient]struct{}{}
	}
	h.clients[userID][c] = struct{}{}
	h.mu.Unlock()
	return c
}

func (h *eventHub) unsubscribe(userID string, c *sseClient) {
	h.mu.Lock()
	if set := h.clients[userID]; set != nil {
		delete(set, c)
		if len(set) == 0 {
			delete(h.clients, userID)
		}
	}
	h.mu.Unlock()
	close(c.ch)
}

func (h *eventHub) broadcast(userID, origin string, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients[userID] {
		if origin != "" && c.clientID == origin {
			continue
		}
		select {
		case c.ch <- data:
		default:
			// A slow browser is allowed to miss an event; it will refresh on the next one.
		}
	}
}

func (a *API) events(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	identity := identityFrom(r)
	sessionToken := ""
	if identity != nil {
		sessionToken = identity.SessionToken
	}
	clientID := r.URL.Query().Get("clientId")
	client := a.hub.subscribe(u.ID, clientID)
	defer a.hub.unsubscribe(u.ID, client)

	flusher, ok := w.(http.Flusher)
	if !ok {
		a.fail(w, http.StatusInternalServerError, "Streaming is not supported")
		return
	}
	controller := http.NewResponseController(w)
	_ = controller.SetWriteDeadline(time.Time{})
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-store")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprint(w, "event: ready\ndata: {}\n\n")
	flusher.Flush()

	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()
	beats := 0
	for {
		select {
		case data, ok := <-client.ch:
			if !ok {
				return
			}
			if _, err := fmt.Fprintf(w, "event: update\ndata: %s\n\n", data); err != nil {
				return
			}
			flusher.Flush()
		case <-ticker.C:
			beats++
			if sessionToken != "" && beats%3 == 0 {
				if _, err := a.Store.UserBySession(sessionToken); err != nil {
					return
				}
			}
			if _, err := fmt.Fprint(w, ": keepalive\n\n"); err != nil {
				return
			}
			flusher.Flush()
		case <-r.Context().Done():
			return
		}
	}
}

func originClientID(r *http.Request) string {
	id := r.Header.Get("X-Client-ID")
	if len(id) > 80 {
		id = id[:80]
	}
	return id
}

func (a *API) notify(r *http.Request, userID string, payload map[string]any) {
	if a.hub == nil {
		return
	}
	if _, ok := payload["clientId"]; !ok {
		payload["clientId"] = originClientID(r)
	}
	a.hub.broadcast(userID, originClientID(r), payload)
}
