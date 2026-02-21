package awesomeapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

const EndpointUSDBRL = "https://economia.awesomeapi.com.br/json/last/USD-BRL"

type Client struct {
	http *http.Client
}

func New(httpClient *http.Client) *Client {
	return &Client{http: httpClient}
}

type Quote struct {
	Bid string `json:"bid"`
}

type apiResponse struct {
	USDBRL Quote `json:"USDBRL"`
}

func (c *Client) FetchUSDBRL(ctx context.Context) (Quote, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, EndpointUSDBRL, nil)
	if err != nil {
		return Quote{}, err
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return Quote{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Quote{}, fmt.Errorf("awesomeapi status %d", resp.StatusCode)
	}

	var data apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return Quote{}, err
	}
	return data.USDBRL, nil
}
