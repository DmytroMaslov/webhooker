package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	_ "net/http/pprof"
	"time"
	"webhooker/internal/services/models"
)

type WebhookEvent struct {
	EventID     string `json:"event_id" validate:"required"`
	OrderID     string `json:"order_id" validate:"required"`
	UserID      string `json:"user_id" validate:"required"`
	OrderStatus string `json:"order_status" validate:"required"`
	UpdateAt    string `json:"updated_at" validate:"required,datetime=2006-01-02T15:04:05Z07:00"`
	CreateAt    string `json:"created_at" validate:"required,datetime=2006-01-02T15:04:05Z07:00"`
}

func (h *Handlers) ReceiveWebhook(w http.ResponseWriter, r *http.Request) {
	var webhookEvent WebhookEvent
	dec := json.NewDecoder(r.Body)
	err := dec.Decode(&webhookEvent)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	// validate webhookEvent
	if err := h.validator.Struct(webhookEvent); err != nil {
		log.Printf("validation error: %s, for %+v", err, webhookEvent)
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	event, err := webhookToEvent(&webhookEvent)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	err = h.stream.SaveEvent(event)
	if err != nil {
		if errors.Is(err, models.ErrAlreadyExist) {
			http.Error(w, "", http.StatusConflict)
			return
		}
		if errors.Is(err, models.ErrAfterFinal) {
			http.Error(w, "", http.StatusGone)
			return
		}
		log.Printf("failed to save event: %s", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func webhookToEvent(w *WebhookEvent) (*models.Event, error) {
	var (
		createAtTime time.Time
		updateAtTime time.Time
		err          error
	)
	if createAtTime, err = time.Parse(timeLayout, w.CreateAt); err != nil {
		return nil, err
	}
	if updateAtTime, err = time.Parse(timeLayout, w.UpdateAt); err != nil {
		return nil, err
	}

	return &models.Event{
		EventID:     w.EventID,
		OrderID:     w.OrderID,
		UserID:      w.UserID,
		OrderStatus: w.OrderStatus,
		CreateAt:    createAtTime,
		UpdateAt:    updateAtTime,
	}, nil
}
