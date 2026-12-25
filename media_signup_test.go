package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSignupCreatesAssetOnlyAfterCaptcha(t *testing.T) {
	tests := []struct {
		name       string
		ok         bool
		wantAssets int
	}{{"accepted", true, 1}, {"rejected", false, 0}}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			captcha := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var payload map[string]any
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Errorf("decode captcha request: %v", err)
				}
				if payload["widget_record_id"] != "test-widget" || payload["vendor"] != "hcaptcha" || payload["token"] != "token" {
					t.Errorf("invalid captcha payload: %v", payload)
				}
				json.NewEncoder(w).Encode(map[string]any{"ok": tc.ok, "data": map[string]string{"decision": "allow"}, "error": nil})
			}))
			defer captcha.Close()
			s := &Service{Captcha: CaptchaClient{Key: "test-key", WidgetRecordID: "test-widget", BaseURL: captcha.URL, HTTPClient: captcha.Client()}}
			_, _ = s.signup(Signup{Email: "creator@example.com", CaptchaToken: "token", IP: "127.0.0.1", AssetName: "trailer.mp4"})
			if got := len(s.assets); got != tc.wantAssets {
				t.Fatalf("assets=%d, want %d", got, tc.wantAssets)
			}
		})
	}
}
