package otel

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"go.opentelemetry.io/otel/trace"
)

var (
	tracer trace.Tracer
)

type Otel struct {
	TraceProvider *sdktrace.TracerProvider
	//MeterProvider *metric.MeterProvider
}

func NewOtel() (*Otel, error) {

	var Otel Otel

	res, err := resource.Merge(
		resource.Default(),
		resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName("WebhookService"),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("create resource: %w", err)
	}

	// init trace
	traceExporter, err := otlptracegrpc.New(context.TODO())
	if err != nil {
		return nil, fmt.Errorf("create trace exporter: %w", err)
	}

	Otel.TraceProvider = sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(traceExporter, sdktrace.WithBatchTimeout(time.Second)),
		sdktrace.WithResource(res))

	// try to use in global matter
	otel.SetTracerProvider(Otel.TraceProvider)

	tracer = otel.Tracer("webhooker")

	// init metric
	// metricExporter, err := stdoutmetric.New()
	// if err != nil {
	// 	return nil, fmt.Errorf("create metric exporter: %w", err)
	// }
	// Otel.MeterProvider = metric.NewMeterProvider(
	// 	metric.WithResource(res),
	// 	metric.WithReader(metric.NewPeriodicReader(metricExporter,
	// 		// Default is 1m. Set to 3s for demonstrative purposes.
	// 		metric.WithInterval(3*time.Second))),
	// )
	// otel.SetMeterProvider(Otel.MeterProvider)

	return &Otel, nil
}

func (o *Otel) GetTracer(name string) trace.Tracer {
	return o.TraceProvider.Tracer(name)
}

func (o *Otel) Shutdown(ctx context.Context) error {
	traceErr := o.TraceProvider.Shutdown(ctx)
	//metricErr := o.MeterProvider.Shutdown(ctx)
	return fmt.Errorf("traceErr: %w, metricErr: %w", traceErr, nil)
}

func StartSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	ctx, span := tracer.Start(ctx, name)
	return ctx, span
}
