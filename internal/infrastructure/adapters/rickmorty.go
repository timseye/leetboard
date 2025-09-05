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
	Info struct {
		Pages int `json:"pages"`
	} `json:"info"`
	Results []Character `json:"results"`
}

func NewRickAndMortyAdapter() *RickAndMortyAdapter {
	return &RickAndMortyAdapter{baseURL: "https://rickandmortyapi.com/api"}
}

func (r *RickAndMortyAdapter) GetRandomCharacter() (*Character, error) {
	allCharacters, err := r.getAllCharacters()
	if err != nil {
		return nil, err
	}
	if len(allCharacters) == 0 {
		return nil, fmt.Errorf("no characters found")
	}
	rand.Seed(time.Now().UnixNano())
	randomIndex := rand.Intn(len(allCharacters))
	return &allCharacters[randomIndex], nil
}

func (r *RickAndMortyAdapter) getAllCharacters() ([]Character, error) {
	var allCharacters []Character
	page := 1
	for {
		resp, err := http.Get(fmt.Sprintf("%s/character?page=%d", r.baseURL, page))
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

		allCharacters = append(allCharacters, apiResp.Results...)

		if page >= apiResp.Info.Pages {
			break
		}
		page++
	}
	return allCharacters, nil
}
