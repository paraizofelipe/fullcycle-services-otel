package otel_test

import (
	"context"
	"net/http"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"

	telotel "github.com/paraizofelipe/fullcycle-services-otel/internal/otel"
)

func TestInjectExtractPropagation(t *testing.T) {
	exp := tracetest.NewInMemoryExporter()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exp))
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}))
	defer tp.Shutdown(context.Background())

	ctx, span := tp.Tracer("test").Start(context.Background(), "test-span")
	defer span.End()
	wantTraceID := span.SpanContext().TraceID()

	req, _ := http.NewRequest("POST", "/", nil)
	telotel.InjectHeaders(ctx, req)

	if req.Header.Get("traceparent") == "" {
		t.Fatal("expected traceparent header to be set after InjectHeaders")
	}

	extracted := telotel.ExtractContext(req)
	gotSpan := trace.SpanFromContext(extracted)
	gotTraceID := gotSpan.SpanContext().TraceID()

	if gotTraceID != wantTraceID {
		t.Errorf("ExtractContext: got trace ID %s, want %s", gotTraceID, wantTraceID)
	}
}
