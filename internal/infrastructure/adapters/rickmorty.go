package adapters

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"sync"
	"time"

	"1337b04rd/internal/domain/ports"
)

type RickAndMortyAdapter struct {
	baseURL string
	rng     *rand.Rand
	// cache only the number of pages to minimize network calls
	pagesOnce sync.Once
	pages     int
	pagesErr  error
	client    *http.Client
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
	return &RickAndMortyAdapter{
		baseURL: "https://rickandmortyapi.com/api",
		rng:     rand.New(rand.NewSource(time.Now().UnixNano())),
		client:  &http.Client{Timeout: 8 * time.Second},
	}
}

func (r *RickAndMortyAdapter) GetRandomCharacter(ctx context.Context) (*ports.Character, error) {
	pages, err := r.getPageCount()
	if err != nil || pages <= 0 {
		return nil, fmt.Errorf("failed to get page count: %w", err)
	}
	page := r.rng.Intn(pages) + 1 // 1..pages
	chars, err := r.fetchPage(page)
	if err != nil || len(chars) == 0 {
		return nil, fmt.Errorf("failed to fetch page: %w", err)
	}
	idx := r.rng.Intn(len(chars))
	c := chars[idx]
	return &ports.Character{
		ID:    c.ID,
		Name:  c.Name,
		Image: c.Image,
	}, nil
}

func (r *RickAndMortyAdapter) getPageCount() (int, error) {
	r.pagesOnce.Do(func() {
		resp, err := r.client.Get(fmt.Sprintf("%s/character", r.baseURL))
		if err != nil {
			r.pagesErr = err
			return
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			r.pagesErr = err
			return
		}
		var apiResp APIResponse
		if err := json.Unmarshal(body, &apiResp); err != nil {
			r.pagesErr = err
			return
		}
		r.pages = apiResp.Info.Pages
	})
	return r.pages, r.pagesErr
}

func (r *RickAndMortyAdapter) fetchPage(page int) ([]Character, error) {
	resp, err := r.client.Get(fmt.Sprintf("%s/character?page=%d", r.baseURL, page))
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
	return apiResp.Results, nil
}
