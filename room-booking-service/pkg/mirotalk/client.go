package mirotalk

import (
	"encoding/json"
	"net/http"
	"time"
)

const (
	BaseURL = "https://mirotalk.up.railway.app/api/v1"
	APIKey  = "mirotalkp2p_default_secret"
)

type Client struct {
	httpClient *http.Client
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 5 * time.Second},
	}
}

type Meeting struct {
	Link string `json:"meeting"`
}

func (c *Client) CreateMeeting() (string, error) {
	req, _ := http.NewRequest("POST", BaseURL+"/meeting", nil)
	req.Header.Set("authorization", APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", ErrorClientApi
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", ErrorClientApi
	}
	result := Meeting{}
	json.NewDecoder(resp.Body).Decode(&result)
	return result.Link, nil
}
