package webhookreceiver

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
	logUtil "webhooker/internal/logger"
	otelUtil "webhooker/internal/otel"
	receiverService "webhooker/internal/services/webhook_receiver"

	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

const (
	timeLayout = time.RFC3339
)

var (
	logger = logUtil.LoggerWithPrefix("WebhookReceiverAPIHandler")
)

type WebhookReceiverAPIHandler interface {
	GetHandlers() *http.ServeMux
}

type WebhookReceiverAPIHandlerImpl struct {
	receiverService receiverService.WebhookReceiver
}

func NewWebhookReceiverAPIHandler(rs receiverService.WebhookReceiver) *WebhookReceiverAPIHandlerImpl {
	return &WebhookReceiverAPIHandlerImpl{
		receiverService: rs,
	}
}

func (h *WebhookReceiverAPIHandlerImpl) GetHandlers() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /webhooks/payments/orders", h.ReceiveWebhook)

	return mux
}

type WebhookEvent struct {
	EventID     string `json:"event_id"`
	OrderID     string `json:"order_id"`
	UserID      string `json:"user_id"`
	OrderStatus string `json:"order_status"`
	UpdateAt    string `json:"updated_at"`
	CreateAt    string `json:"created_at"`
}

func (h *WebhookReceiverAPIHandlerImpl) ReceiveWebhook(w http.ResponseWriter, r *http.Request) {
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

	err = h.receiverService.ReceiveEvent(ctx, event)
	if err != nil {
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

func webhookToEvent(w *WebhookEvent) (receiverService.Event, error) {
	var (
		createAtTime time.Time
		updateAtTime time.Time
		err          error
	)
	if createAtTime, err = time.Parse(timeLayout, w.CreateAt); err != nil {
		return receiverService.Event{}, err
	}
	if updateAtTime, err = time.Parse(timeLayout, w.UpdateAt); err != nil {
		return receiverService.Event{}, err
	}

	return receiverService.Event{
		EventID:     w.EventID,
		OrderID:     w.OrderID,
		UserID:      w.UserID,
		OrderStatus: w.OrderStatus,
		CreateAt:    createAtTime,
		UpdateAt:    updateAtTime,
	}, nil
}
