package handlers

import (
	"net/http"
	"net/http/pprof"
	"time"
	"webhooker/internal/services"

	"github.com/go-playground/validator/v10"
)

const (
	timeLayout = time.RFC3339
)

type Handlers struct {
	stream    *services.WebhookService
	order     *services.OrderService
	validator *validator.Validate
}

func NewHandler(stream *services.WebhookService, order *services.OrderService) *Handlers {
	return &Handlers{
		stream:    stream,
		order:     order,
		validator: validator.New(),
	}
}

func (h *Handlers) GetHandlers() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /webhooks/payments/orders", h.ReceiveWebhook)
	mux.HandleFunc("GET /orders", h.GetOrders)
	mux.HandleFunc("GET /orders/{order_id}/events", h.StreamEvents)

	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	return mux
}
