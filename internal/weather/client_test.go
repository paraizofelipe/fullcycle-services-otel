package weather_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace/noop"

	"github.com/paraizofelipe/fullcycle-services-otel/internal/weather"
)

func TestMain(m *testing.M) {
	otel.SetTracerProvider(noop.NewTracerProvider())
	os.Exit(m.Run())
}

func TestFetch_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, `{"current":{"temp_c":28.5}}`)
	}))
	defer srv.Close()

	orig := weather.BaseURL
	weather.BaseURL = srv.URL
	defer func() { weather.BaseURL = orig }()

	temp, err := weather.Fetch(context.Background(), "São Paulo", "test-key")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if temp.Celsius != 28.5 {
		t.Errorf("Celsius: got %f, want 28.5", temp.Celsius)
	}
	wantF := 28.5*1.8 + 32
	if temp.Fahrenheit != wantF {
		t.Errorf("Fahrenheit: got %f, want %f", temp.Fahrenheit, wantF)
	}
	wantK := 28.5 + 273.15
	if temp.Kelvin != wantK {
		t.Errorf("Kelvin: got %f, want %f", temp.Kelvin, wantK)
	}
}

func TestFetch_CityNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":{"code":1006,"message":"No matching location found."}}`, http.StatusBadRequest)
	}))
	defer srv.Close()

	orig := weather.BaseURL
	weather.BaseURL = srv.URL
	defer func() { weather.BaseURL = orig }()

	_, err := weather.Fetch(context.Background(), "InvalidCity", "test-key")
	if !errors.Is(err, weather.ErrCityNotFound) {
		t.Errorf("expected ErrCityNotFound, got %v", err)
	}
}

func TestFetch_HTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "server error", http.StatusInternalServerError)
	}))
	defer srv.Close()

	orig := weather.BaseURL
	weather.BaseURL = srv.URL
	defer func() { weather.BaseURL = orig }()

	_, err := weather.Fetch(context.Background(), "São Paulo", "test-key")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if errors.Is(err, weather.ErrCityNotFound) {
		t.Error("expected non-ErrCityNotFound error for HTTP 500")
	}
}
