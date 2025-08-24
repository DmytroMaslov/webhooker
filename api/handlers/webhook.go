package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	_ "net/http/pprof"
	"time"
	"webhooker/internal/services/models"

	otelUtil "webhooker/internal/otel"

	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type WebhookEvent struct {
	EventID     string `json:"event_id"`
	OrderID     string `json:"order_id"`
	UserID      string `json:"user_id"`
	OrderStatus string `json:"order_status"`
	UpdateAt    string `json:"updated_at"`
	CreateAt    string `json:"created_at"`
}

func (h *Handlers) ReceiveWebhook(w http.ResponseWriter, r *http.Request) {
	ctx, span := otelUtil.StartSpan(context.TODO(), "receive-webhook")
	defer span.End()

	var webhookEvent WebhookEvent
	dec := json.NewDecoder(r.Body)
	err := dec.Decode(&webhookEvent)
	if err != nil {
		handleError(w, err, "bad request", http.StatusBadRequest, span)
		return
	}

	event, err := webhookToEvent(&webhookEvent)
	if err != nil {
		handleError(w, err, "bad request", http.StatusBadRequest, span)
		return
	}

	err = h.stream.SaveEvent(ctx, event)
	if err != nil {
		if errors.Is(err, models.ErrAlreadyExist) {
			logger.Warn("event already exist", "event_id:", event.EventID)
			handleError(w, err, "", http.StatusConflict, span)
			return
		}
		if errors.Is(err, models.ErrAfterFinal) {
			logger.Warn("event after final", "event_id:", event.EventID)
			handleError(w, err, "", http.StatusGone, span)
			return
		}
		logger.Error("failed to save event", "err:", err)
		handleError(w, err, "internal server error", http.StatusInternalServerError, span)
		return
	}
	logger.Debug("event saved", "event_id:", event.EventID)
	w.WriteHeader(http.StatusOK)
}

func handleError(w http.ResponseWriter, err error, errMsg string, code uint, span trace.Span) {
	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())

	http.Error(w, errMsg, int(code))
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
