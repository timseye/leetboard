package adapters

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"time"
)

type RickAndMortyAdapter struct {
	baseURL string
}

type Character struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Image string `json:"image"`
}

type APIResponse struct {
	Results []Character `json:"results"`
}

func NewRickAndMortyAdapter() *RickAndMortyAdapter {
	return &RickAndMortyAdapter{baseURL: "https://rickandmortyapi.com/api"}
}

func (r *RickAndMortyAdapter) GetRandomCharacter() (*Character, error) {
	resp, err := http.Get(r.baseURL + "/character")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, err
	}

	if len(apiResp.Results) == 0 {
		return nil, fmt.Errorf("no characters found")
	}

	rand.Seed(time.Now().UnixNano())
	randomIndex := rand.Intn(len(apiResp.Results))
	return &apiResp.Results[randomIndex], nil
}
