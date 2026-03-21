package viacep_test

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

	"github.com/paraizofelipe/fullcycle-services-otel/internal/viacep"
)

func TestMain(m *testing.M) {
	otel.SetTracerProvider(noop.NewTracerProvider())
	os.Exit(m.Run())
}

func TestLookup_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, `{"localidade":"São Paulo","uf":"SP"}`)
	}))
	defer srv.Close()

	orig := viacep.BaseURL
	viacep.BaseURL = srv.URL
	defer func() { viacep.BaseURL = orig }()

	addr, err := viacep.Lookup(context.Background(), "01310100")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if addr.City != "São Paulo" {
		t.Errorf("city: got %q, want %q", addr.City, "São Paulo")
	}
}

func TestLookup_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, `{"erro":true}`)
	}))
	defer srv.Close()

	orig := viacep.BaseURL
	viacep.BaseURL = srv.URL
	defer func() { viacep.BaseURL = orig }()

	_, err := viacep.Lookup(context.Background(), "99999999")
	if !errors.Is(err, viacep.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestLookup_HTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "internal error", http.StatusInternalServerError)
	}))
	defer srv.Close()

	orig := viacep.BaseURL
	viacep.BaseURL = srv.URL
	defer func() { viacep.BaseURL = orig }()

	_, err := viacep.Lookup(context.Background(), "01310100")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if errors.Is(err, viacep.ErrNotFound) {
		t.Error("expected non-ErrNotFound error for HTTP 500")
	}
}
