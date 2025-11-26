package service

import (
	"net/http"
	"time"
)

// CheckLink проверяет доступность ссылки
func CheckLink(link string) string {
	url := link
	if len(link) > 0 && link[:4] != "http" {
		url = "http://" + link
	}

	client := &http.Client{
		Timeout: 5 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			// Не следуем редиректам
			return http.ErrUseLastResponse 
		},
	}

	resp, err := client.Head(url)
	if err != nil {
		resp, err = client.Get(url)
		if err != nil {
			return "not available"
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		return "available"
	}

	return "not available"
}
