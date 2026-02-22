package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"go-pokedex/internal/pokecache"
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

type Pokemon struct {
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	Stats          []struct {
		Stat     struct {
			Name string `json:"name"`
		} `json:"stat"`
		BaseStat int `json:"base_stat"`
	} `json:"stats"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}

// LocationAreaDetailResponse is the response from GET /location-area/{name_or_id}/.
type LocationAreaDetailResponse struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

// FetchLocationAreas GETs the given URL (e.g. location-area list) and returns
// the list response. Use empty string for the first page. If cache is non-nil,
// responses are read from and written to the cache keyed by URL.
func FetchLocationAreas(cache *pokecache.Cache, url string) (LocationAreaResponse, error) {
	var out LocationAreaResponse
	if url == "" {
		url = BaseURL + "/location-area/?limit=20"
	}
	var body []byte
	if cache != nil {
		if b, ok := cache.Get(url); ok {
			if err := json.Unmarshal(b, &out); err != nil {
				return out, fmt.Errorf("decode cached json: %w", err)
			}
			return out, nil
		}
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
	body, err = io.ReadAll(resp.Body)
	if err != nil {
		return out, fmt.Errorf("read body: %w", err)
	}
	if cache != nil {
		cache.Add(url, body)
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return out, fmt.Errorf("decode json: %w", err)
	}
	return out, nil
}

// FetchLocationAreaDetail GETs the location-area by name or id and returns
// the detail response (including pokemon_encounters). Uses cache when non-nil.
func FetchLocationAreaDetail(cache *pokecache.Cache, areaName string) (LocationAreaDetailResponse, error) {
	var out LocationAreaDetailResponse
	url := BaseURL + "/location-area/" + areaName
	var body []byte
	if cache != nil {
		if b, ok := cache.Get(url); ok {
			if err := json.Unmarshal(b, &out); err != nil {
				return out, fmt.Errorf("decode cached json: %w", err)
			}
			return out, nil
		}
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
	body, err = io.ReadAll(resp.Body)
	if err != nil {
		return out, fmt.Errorf("read body: %w", err)
	}
	if cache != nil {
		cache.Add(url, body)
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return out, fmt.Errorf("decode json: %w", err)
	}
	return out, nil
}

func CatchPokemon(cache *pokecache.Cache, pokemon string) (Pokemon, error) {
	var out Pokemon
	url := BaseURL + "/pokemon/" + pokemon
	var body []byte
	if cache != nil {
		if b, ok := cache.Get(url); ok {
			if err := json.Unmarshal(b, &out); err != nil {
				return out, fmt.Errorf("decode cached json: %w", err)
			}
			return out, nil
		}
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
	body, err = io.ReadAll(resp.Body)
	if err != nil {
		return out, fmt.Errorf("read body: %w", err)
	}
	if cache != nil {
		cache.Add(url, body)
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return out, fmt.Errorf("decode json: %w", err)
	}
	return out, nil
}
