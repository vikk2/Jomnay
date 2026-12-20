package rate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"jomnay-api/pkg/utils"
)

// RateProvider fetches the current rate from an external source.
type RateProvider interface {
	KHRPerUSD(ctx context.Context) (*cachedRate, error)
}

type erAPIProvider struct {
	client *http.Client
	url    string
}

func NewERAPIProvider() *erAPIProvider {
	return &erAPIProvider{
		client: &http.Client{Timeout: 5 * time.Second},
		url:    utils.GetEnv("RATE_API_URL", "https://open.er-api.com/v6/latest/USD"),
	}
}

// erAPIResponse is only the part of the provider's JSON we need.
type erAPIResponse struct {
	Result             string             `json:"result"`
	TimeLastUpdateUnix int64              `json:"time_last_update_unix"`
	Rates              map[string]float64 `json:"rates"`
}

func (p *erAPIProvider) KHRPerUSD(ctx context.Context) (*cachedRate, error) {
	log.Println("rate: fetching from provider")

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("rate api: unexpected status %d", resp.StatusCode)
	}

	var body erAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, err
	}

	khr, ok := body.Rates["KHR"]
	if body.Result != "success" || !ok || khr <= 0 {
		return nil, errors.New("rate api: KHR rate missing")
	}

	return &cachedRate{
		KHRPerUSD: khr,
		UpdatedAt: time.Unix(body.TimeLastUpdateUnix, 0).UTC(),
	}, nil
}
