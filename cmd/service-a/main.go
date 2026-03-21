package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"go.opentelemetry.io/otel"

	telotel "github.com/paraizofelipe/fullcycle-services-otel/internal/otel"
)

type config struct {
	serviceBURL  string
	otelEndpoint string
	serviceName  string
	port         string
}

type cepRequest struct {
	CEP string `json:"cep"`
}

func isValidCEP(cep string) bool {
	if len(cep) != 8 {
		return false
	}
	for _, c := range cep {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func newHandler(cfg config) http.HandlerFunc {
	tracer := otel.Tracer(cfg.serviceName)
	client := &http.Client{Timeout: 10 * time.Second}
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, span := tracer.Start(r.Context(), "service-a: request")
		defer span.End()

		var req cepRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || !isValidCEP(req.CEP) {
			http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
			return
		}

		body, _ := json.Marshal(req)
		outReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, cfg.serviceBURL, bytes.NewReader(body))
		outReq.Header.Set("Content-Type", "application/json")
		telotel.InjectHeaders(ctx, outReq)

		resp, err := client.Do(outReq)
		if err != nil {
			http.Error(w, "service unavailable", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	ctx := context.Background()

	cfg := config{
		serviceBURL:  getEnv("SERVICE_B_URL", "http://service-b:8081"),
		otelEndpoint: getEnv("OTEL_EXPORTER_OTLP_ENDPOINT", "otel-collector:4317"),
		serviceName:  getEnv("SERVICE_NAME", "service-a"),
		port:         getEnv("PORT", "8080"),
	}

	shutdown, err := telotel.SetupTracer(ctx, cfg.serviceName, cfg.otelEndpoint)
	if err != nil {
		log.Fatalf("failed to setup tracer: %v", err)
	}
	defer shutdown(ctx)

	http.HandleFunc("/", newHandler(cfg))
	log.Printf("service-a listening on :%s", cfg.port)
	log.Fatal(http.ListenAndServe(":"+cfg.port, nil))
}
