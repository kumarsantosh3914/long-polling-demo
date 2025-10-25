package handlers

import (
	"LongPolling/models"
	"LongPolling/queue"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// handler holds the message queue
type Handler struct {
	Queue *queue.MessageQueue
}

// creates a new handler with message
func NewHandler(q *queue.MessageQueue) *Handler {
	return &Handler{Queue: q}
}

// implements long polling endpoint
func (h *Handler) LongPollingHandler(w http.ResponseWriter, r *http.Request) {
	// Get last message ID from query parameter
	lastIDStr := r.URL.Query().Get("lastId")
	lastID := 0
	if lastIDStr != "" {
		fmt.Sscanf(lastIDStr, "%d", &lastID)
	}

	// Timeout for long polling (30 seconds)
	timeout := 30 * time.Second
	timeoutCh := time.After(timeout)

	// Check immediately if there are new message
	messages := h.Queue.GetMessagesSince(lastID)
	if len(messages) > 0 {
		h.respondWithMessages(w, messages)
		return
	}

	// No new messages, wait for notification or timeout
	select {
	case <-h.Queue.GetNotifyChannel():
		// New message arrived
		messages = h.Queue.GetMessagesSince(lastID)
		h.respondWithMessages(w, messages)
	case <-timeoutCh:
		// Timeout reached, return empty response
		h.respondWithMessages(w, []models.Message{})
	case <-r.Context().Done():
		// Client disconnected
		return
	}
}

// handler POST requests to send new messages
func (h *Handler) SendMessageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Content string `json:"content"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Content == "" {
		http.Error(w, "Content cannot be empty", http.StatusBadRequest)
		return
	}

	msg := h.Queue.AddMessage(req.Content)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(msg)
}

func (h *Handler) respondWithMessages(w http.ResponseWriter, messages []models.Message) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"messages": messages,
		"count":    len(messages),
	})
}
