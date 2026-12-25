package main

import (
	"encoding/json"
	"net/http"
	"sync"
)

type Signup struct {
	Email        string `json:"email"`
	CaptchaToken string `json:"captcha_token"`
	IP           string `json:"ip"`
	AssetName    string `json:"asset_name"`
}

type MediaAsset struct{ ID, Name, Creator string }
type Service struct {
	Captcha CaptchaClient
	mu      sync.Mutex
	assets  []MediaAsset
}

func (s *Service) signup(input Signup) (MediaAsset, error) {
	if err := s.Captcha.Verify(input.CaptchaToken, input.IP); err != nil {
		return MediaAsset{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	asset := MediaAsset{ID: "asset-" + input.Email, Name: input.AssetName, Creator: input.Email}
	s.assets = append(s.assets, asset)
	return asset, nil
}

func (s *Service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || r.URL.Path != "/signup" {
		http.NotFound(w, r)
		return
	}
	var input Signup
	if json.NewDecoder(r.Body).Decode(&input) != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	asset, err := s.signup(input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"asset": asset, "job": "processing-" + asset.ID, "delivery": "creator-inbox"})
}
