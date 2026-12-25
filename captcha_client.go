package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type envelope struct {
	OK    bool            `json:"ok"`
	Data  json.RawMessage `json:"data"`
	Error *APIError       `json:"error"`
}

type CaptchaClient struct {
	Key            string
	WidgetRecordID string
	HTTPClient     *http.Client
	BaseURL        string
}

func (c CaptchaClient) Verify(token, ip string) error {
	payload := map[string]any{"widget_record_id": c.WidgetRecordID, "token": token, "vendor": "hcaptcha", "ip": ip, "action": "media_signup", "score_threshold": 0.5}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	for attempt := 0; attempt < 3; attempt++ {
		req, err := http.NewRequest(http.MethodPost, strings.TrimRight(c.BaseURL, "/")+"/captcha/verify", strings.NewReader(string(body)))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+c.Key)
		req.Header.Set("Content-Type", "application/json")
		res, err := c.HTTPClient.Do(req)
		if err != nil {
			return err
		}
		raw, readErr := io.ReadAll(res.Body)
		res.Body.Close()
		if readErr != nil {
			return readErr
		}
		var env envelope
		if err := json.Unmarshal(raw, &env); err != nil {
			return fmt.Errorf("decode captcha response: %w", err)
		}
		if env.OK {
			return nil
		}
		if res.StatusCode == http.StatusTooManyRequests && attempt < 2 {
			delay := time.Duration(1<<attempt) * 100 * time.Millisecond
			if value, parseErr := strconv.Atoi(res.Header.Get("Retry-After")); parseErr == nil && value > 0 {
				delay = time.Duration(value) * time.Second
			}
			time.Sleep(delay)
			continue
		}
		if env.Error != nil {
			return fmt.Errorf("captcha rejected: %s", env.Error.Code)
		}
		return fmt.Errorf("captcha rejected with status %d", res.StatusCode)
	}
	return fmt.Errorf("captcha verification exhausted")
}
