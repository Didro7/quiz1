package services

import (
	"encoding/json"

	"github.com/go-resty/resty/v2"
)

type QuoteResponse struct {
	Message string `json:"message"`
}

func GetQuote() (string, error) {
	client := resty.New()

	resp, err := client.R().
		Get("http://localhost:8082/quote")

	if err != nil {
		return "", err
	}

	var data QuoteResponse
	json.Unmarshal(resp.Body(), &data)

	return data.Message, nil
}
