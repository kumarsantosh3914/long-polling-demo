package client

import (
	"LongPolling/models"
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// client simulates a long polling
type Client struct {
	ID      int
	BaseURL string
	LastID  int
}

// creates a new client instance
func NewClient(id int, baseURL string) *Client {
	return &Client{
		ID:      id,
		BaseURL: baseURL,
		LastID:  0,
	}
}

// begins the long polling loop
func (c *Client) StartPolling(iteratoins int) {
	fmt.Printf("[Client %d] Starting long polling...\n", c.ID)

	for i := 0; i < iteratoins; i++ {
		url := fmt.Sprintf("%s/poll?lastId=%d", c.BaseURL, c.LastID)

		fmt.Printf("[Client %d] Polling (lastID=%d)...\n", c.ID, c.LastID)

		resp, err := http.Get(url)
		if err != nil {
			log.Printf("[Client %d] Error: %v\n", c.ID, err)
			time.Sleep(2 * time.Second)
			continue
		}

		var result struct {
			Messages []models.Message `json:"messages"`
			Count    int              `json:"count"`
		}

		json.NewDecoder(resp.Body).Decode(&result)
		resp.Body.Close()

		if result.Count > 0 {
			fmt.Printf("[Client %d] Received %d message(s):\n", c.ID, result.Count)
			for _, msg := range result.Messages {
				fmt.Printf("  - [ID:%d] %s (at %s)\n", msg.ID, msg.Content, msg.Timestamp.Format("15:04:05"))
				c.LastID = msg.ID // Update last seen ID
			}
		} else {
			fmt.Printf("[Client %d] No new messages (timeout)\n", c.ID)
		}
	}

	fmt.Printf("[Client %d] Finished polling\n", c.ID)
}

func SendMessage(baseURL, content string) error {
	payload := map[string]string{"content": content}
	jsonData, _ := json.Marshal(payload)

	resp, err := http.Post(baseURL+"/send", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to send message: status %d", resp.StatusCode)
	}

	return nil
}
