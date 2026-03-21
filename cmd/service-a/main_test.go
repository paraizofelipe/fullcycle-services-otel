package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace/noop"
)

func TestMain(m *testing.M) {
	otel.SetTracerProvider(noop.NewTracerProvider())
	os.Exit(m.Run())
}

func TestHandlerA_ValidCEP(t *testing.T) {
	// Mock Service B
	svcB := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// NOTE: traceparent header is not checked here because the noop tracer
		// produces an invalid (zero) trace context, so InjectHeaders does not
		// emit a traceparent header. In production with a real SDK tracer, a
		// valid traceparent would always be present on forwarded requests.
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"city":"São Paulo","temp_C":25.0,"temp_F":77.0,"temp_K":298.15}`)
	}))
	defer svcB.Close()

	cfg := config{serviceBURL: svcB.URL, serviceName: "test", port: "8080"}
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{"cep":"01310100"}`))
	rec := httptest.NewRecorder()
	newHandler(cfg)(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d, want 200", rec.Code)
	}
	var body map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&body)
	if body["city"] != "São Paulo" {
		t.Errorf("city: got %v, want São Paulo", body["city"])
	}
}

func TestHandlerA_InvalidCEP(t *testing.T) {
	for _, cep := range []string{"123", "123456789", "abcdefgh", ""} {
		t.Run(cep, func(t *testing.T) {
			cfg := config{serviceBURL: "http://unused", serviceName: "test", port: "8080"}
			req := httptest.NewRequest("POST", "/", strings.NewReader(`{"cep":"`+cep+`"}`))
			rec := httptest.NewRecorder()
			newHandler(cfg)(rec, req)
			if rec.Code != http.StatusUnprocessableEntity {
				t.Errorf("status: got %d, want 422", rec.Code)
			}
			if !strings.Contains(rec.Body.String(), "invalid zipcode") {
				t.Errorf("body: got %q, want 'invalid zipcode'", rec.Body.String())
			}
		})
	}
}

func TestHandlerA_InvalidJSON(t *testing.T) {
	cfg := config{serviceBURL: "http://unused", serviceName: "test", port: "8080"}
	req := httptest.NewRequest("POST", "/", strings.NewReader(`not-json`))
	rec := httptest.NewRecorder()
	newHandler(cfg)(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status: got %d, want 422", rec.Code)
	}
}

func TestHandlerA_ProxiesServiceBResponse(t *testing.T) {
	// Verify Service A proxies non-200 responses from Service B unchanged
	svcB := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "can not find zipcode", http.StatusNotFound)
	}))
	defer svcB.Close()

	cfg := config{serviceBURL: svcB.URL, serviceName: "test", port: "8080"}
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{"cep":"99999999"}`))
	rec := httptest.NewRecorder()
	newHandler(cfg)(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status: got %d, want 404", rec.Code)
	}
}

func TestHandlerA_ServiceBUnreachable(t *testing.T) {
	cfg := config{serviceBURL: "http://localhost:19999", serviceName: "test", port: "8080"}
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{"cep":"01310100"}`))
	rec := httptest.NewRecorder()
	newHandler(cfg)(rec, req)
	if rec.Code != http.StatusBadGateway {
		t.Errorf("status: got %d, want 502", rec.Code)
	}
	body, _ := io.ReadAll(rec.Body)
	if !strings.Contains(string(body), "service unavailable") {
		t.Errorf("body: got %q, want 'service unavailable'", string(body))
	}
}
