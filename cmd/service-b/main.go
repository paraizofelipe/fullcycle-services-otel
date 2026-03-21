package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"

	"go.opentelemetry.io/otel"

	"github.com/paraizofelipe/fullcycle-services-otel/internal/viacep"
	"github.com/paraizofelipe/fullcycle-services-otel/internal/weather"
	telotel "github.com/paraizofelipe/fullcycle-services-otel/internal/otel"
)

type config struct {
	weatherAPIKey string
	otelEndpoint  string
	serviceName   string
	port          string
}

type cepRequest struct {
	CEP string `json:"cep"`
}

type temperatureResponse struct {
	City  string  `json:"city"`
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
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
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := telotel.ExtractContext(r)
		ctx, span := tracer.Start(ctx, "service-b: request")
		defer span.End()

		var req cepRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || !isValidCEP(req.CEP) {
			http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
			return
		}

		addr, err := viacep.Lookup(ctx, req.CEP)
		if err != nil {
			if errors.Is(err, viacep.ErrNotFound) {
				http.Error(w, "can not find zipcode", http.StatusNotFound)
				return
			}
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		temp, err := weather.Fetch(ctx, addr.City, cfg.weatherAPIKey)
		if err != nil {
			if errors.Is(err, weather.ErrCityNotFound) {
				http.Error(w, "can not find zipcode", http.StatusNotFound)
				return
			}
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(temperatureResponse{
			City:  addr.City,
			TempC: temp.Celsius,
			TempF: temp.Fahrenheit,
			TempK: temp.Kelvin,
		})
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

	apiKey := os.Getenv("WEATHER_API_KEY")
	if apiKey == "" {
		log.Fatal("WEATHER_API_KEY environment variable is required")
	}

	cfg := config{
		weatherAPIKey: apiKey,
		otelEndpoint:  getEnv("OTEL_EXPORTER_OTLP_ENDPOINT", "otel-collector:4317"),
		serviceName:   getEnv("SERVICE_NAME", "service-b"),
		port:          getEnv("PORT", "8081"),
	}

	shutdown, err := telotel.SetupTracer(ctx, cfg.serviceName, cfg.otelEndpoint)
	if err != nil {
		log.Fatalf("failed to setup tracer: %v", err)
	}
	defer shutdown(ctx)

	http.HandleFunc("/", newHandler(cfg))
	log.Printf("service-b listening on :%s", cfg.port)
	log.Fatal(http.ListenAndServe(":"+cfg.port, nil))
}
