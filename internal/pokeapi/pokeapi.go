package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const BaseURL = "https://pokeapi.co/api/v2"

// LocationAreaResult is a single location area in the list response.
type LocationAreaResult struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// LocationAreaResponse is the response from GET /location-area/.
type LocationAreaResponse struct {
	Count    int                  `json:"count"`
	Next     *string              `json:"next"`
	Previous *string              `json:"previous"`
	Results  []LocationAreaResult `json:"results"`
}

// FetchLocationAreas GETs the given URL (e.g. location-area list) and returns
// the list response. Use empty string for the first page.
func FetchLocationAreas(url string) (LocationAreaResponse, error) {
	var out LocationAreaResponse
	if url == "" {
		url = BaseURL + "/location-area/?limit=20"
	}
	resp, err := http.Get(url)
	if err != nil {
		return out, fmt.Errorf("request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return out, fmt.Errorf("status %d: %s", resp.StatusCode, body)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return out, fmt.Errorf("read body: %w", err)
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return out, fmt.Errorf("decode json: %w", err)
	}
	return out, nil
}
