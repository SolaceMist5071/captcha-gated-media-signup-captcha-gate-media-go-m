package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	key := os.Getenv("INFRAI_API_KEY")
	if key == "" {
		log.Fatal("INFRAI_API_KEY is required")
	}
	widgetRecordID := os.Getenv("INFRAI_CAPTCHA_WIDGET_RECORD_ID")
	if widgetRecordID == "" {
		log.Fatal("INFRAI_CAPTCHA_WIDGET_RECORD_ID is required")
	}
	service := &Service{Captcha: CaptchaClient{Key: key, WidgetRecordID: widgetRecordID, BaseURL: "https://api.infrai.cc/v1", HTTPClient: http.DefaultClient}}
	log.Println("media signup listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", service))
}
