package weather

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

// BaseURL is the WeatherAPI base URL. Override in tests.
var BaseURL = "http://api.weatherapi.com"

// ErrCityNotFound is returned when WeatherAPI cannot find the city.
var ErrCityNotFound = errors.New("city not found")

// Temperature holds the current temperature in three scales.
type Temperature struct {
	Celsius    float64
	Fahrenheit float64
	Kelvin     float64
}

type weatherAPIResponse struct {
	Current struct {
		TempC float64 `json:"temp_c"`
	} `json:"current"`
}

// Fetch queries the WeatherAPI for the given city.
// Creates a manual span "busca-temperatura".
// Returns ErrCityNotFound if WeatherAPI returns 400 or 404.
func Fetch(ctx context.Context, city, apiKey string) (*Temperature, error) {
	tracer := otel.Tracer("weather")
	ctx, span := tracer.Start(ctx, "busca-temperatura")
	defer span.End()

	span.SetAttributes(attribute.String("city", city))

	endpoint := fmt.Sprintf("%s/v1/current.json?key=%s&q=%s&aqi=no", BaseURL, apiKey, url.QueryEscape(city))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		span.RecordError(err)
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		span.RecordError(err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusNotFound {
		span.RecordError(ErrCityNotFound)
		return nil, ErrCityNotFound
	}

	if resp.StatusCode != http.StatusOK {
		err := fmt.Errorf("weather: unexpected status %d", resp.StatusCode)
		span.RecordError(err)
		return nil, err
	}

	var data weatherAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		span.RecordError(err)
		return nil, err
	}

	c := data.Current.TempC
	t := &Temperature{
		Celsius:    c,
		Fahrenheit: c*1.8 + 32,
		Kelvin:     c + 273.15,
	}

	span.SetAttributes(
		attribute.Float64("temp_c", t.Celsius),
		attribute.Float64("temp_f", t.Fahrenheit),
		attribute.Float64("temp_k", t.Kelvin),
	)

	return t, nil
}
