package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace/noop"

	"github.com/paraizofelipe/fullcycle-services-otel/internal/viacep"
	"github.com/paraizofelipe/fullcycle-services-otel/internal/weather"
)

func TestMain(m *testing.M) {
	otel.SetTracerProvider(noop.NewTracerProvider())
	os.Exit(m.Run())
}

func setupMockServers(t *testing.T, viacepBody, weatherBody string, viacepStatus, weatherStatus int) (*httptest.Server, *httptest.Server) {
	t.Helper()
	viaSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(viacepStatus)
		fmt.Fprintln(w, viacepBody)
	}))
	wSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(weatherStatus)
		fmt.Fprintln(w, weatherBody)
	}))

	origVia := viacep.BaseURL
	origW := weather.BaseURL
	viacep.BaseURL = viaSrv.URL
	weather.BaseURL = wSrv.URL

	t.Cleanup(func() {
		viaSrv.Close()
		wSrv.Close()
		viacep.BaseURL = origVia
		weather.BaseURL = origW
	})
	return viaSrv, wSrv
}

func TestHandlerB_Success(t *testing.T) {
	setupMockServers(t,
		`{"localidade":"São Paulo"}`, `{"current":{"temp_c":25.0}}`,
		http.StatusOK, http.StatusOK,
	)

	cfg := config{weatherAPIKey: "key", serviceName: "test", port: "8081"}
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{"cep":"01310100"}`))
	rec := httptest.NewRecorder()
	newHandler(cfg)(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d, want 200", rec.Code)
	}
	var body struct {
		City  string  `json:"city"`
		TempC float64 `json:"temp_C"`
		TempF float64 `json:"temp_F"`
		TempK float64 `json:"temp_K"`
	}
	json.NewDecoder(rec.Body).Decode(&body)
	if body.City != "São Paulo" {
		t.Errorf("city: got %q, want %q", body.City, "São Paulo")
	}
	if body.TempC != 25.0 {
		t.Errorf("temp_C: got %f, want 25.0", body.TempC)
	}
	if body.TempF != 25.0*1.8+32 {
		t.Errorf("temp_F: got %f, want %f", body.TempF, 25.0*1.8+32)
	}
	if body.TempK != 25.0+273.15 {
		t.Errorf("temp_K: got %f, want %f", body.TempK, 25.0+273.15)
	}
}

func TestHandlerB_InvalidCEP(t *testing.T) {
	for _, cep := range []string{"123", "123456789", "abcdefgh", ""} {
		t.Run(cep, func(t *testing.T) {
			cfg := config{weatherAPIKey: "key", serviceName: "test", port: "8081"}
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

func TestHandlerB_InvalidJSON(t *testing.T) {
	cfg := config{weatherAPIKey: "key", serviceName: "test", port: "8081"}
	req := httptest.NewRequest("POST", "/", strings.NewReader(`not-json`))
	rec := httptest.NewRecorder()
	newHandler(cfg)(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("status: got %d, want 422", rec.Code)
	}
}

func TestHandlerB_CEPNotFound(t *testing.T) {
	setupMockServers(t, `{"erro":true}`, "", http.StatusOK, http.StatusOK)

	cfg := config{weatherAPIKey: "key", serviceName: "test", port: "8081"}
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{"cep":"99999999"}`))
	rec := httptest.NewRecorder()
	newHandler(cfg)(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status: got %d, want 404", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "can not find zipcode") {
		t.Errorf("body: got %q, want 'can not find zipcode'", rec.Body.String())
	}
}
