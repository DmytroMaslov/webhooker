package handlers

import (
	"net/http"
	"net/http/pprof"
	"time"
	"webhooker/internal/services"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	timeLayout = time.RFC3339
)

type Handlers struct {
	stream *services.WebhookService
	order  *services.OrderService
}

func NewHandler(stream *services.WebhookService, order *services.OrderService) *Handlers {
	return &Handlers{
		stream: stream,
		order:  order,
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
	mux.Handle("/metrics", promhttp.Handler())
	return mux
}

// func SpanMiddleware(next http.Handler) http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
// 		uri := req.RequestURI
// 		var tracer = otel.Tracer("webhooker")
// 		ctx, span := tracer.Start(req.Context(), uri)
// 		defer span.End()
// 		next.ServeHTTP(w, req)
// 	})
// }
