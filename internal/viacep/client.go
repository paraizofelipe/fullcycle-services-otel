package viacep

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

// BaseURL is the ViaCEP API base URL. Override in tests.
var BaseURL = "https://viacep.com.br"

// ErrNotFound is returned when the CEP is not found in ViaCEP.
var ErrNotFound = errors.New("zipcode not found")

// Address contains only the city field from the ViaCEP response.
// All other fields (logradouro, bairro, uf, etc.) are intentionally ignored.
type Address struct {
	City string
}

type viaCEPResponse struct {
	City string `json:"localidade"`
	Erro any    `json:"erro"`
}

// Lookup queries the ViaCEP API for the given CEP.
// Creates a manual span "busca-cep".
// Returns ErrNotFound if the CEP does not exist.
func Lookup(ctx context.Context, cep string) (*Address, error) {
	tracer := otel.Tracer("viacep")
	ctx, span := tracer.Start(ctx, "busca-cep")
	defer span.End()

	span.SetAttributes(attribute.String("cep", cep))

	url := fmt.Sprintf("%s/ws/%s/json/", BaseURL, cep)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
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

	if resp.StatusCode != http.StatusOK {
		err := fmt.Errorf("viacep: unexpected status %d", resp.StatusCode)
		span.RecordError(err)
		return nil, err
	}

	var data viaCEPResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		span.RecordError(err)
		return nil, err
	}

	if data.Erro != nil {
		span.SetAttributes(attribute.Bool("not_found", true))
		return nil, ErrNotFound
	}

	span.SetAttributes(attribute.String("city", data.City))
	return &Address{City: data.City}, nil
}
