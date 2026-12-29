package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// accessLogWebhook posts a minimal request summary to Discord. Delivery is
// deliberately asynchronous and best-effort: webhook failures never affect
// the application response.
func accessLogWebhook() gin.HandlerFunc {
	return func(c *gin.Context) {
		started := time.Now()
		c.Next()

		webhookURL := strings.TrimSpace(os.Getenv("DISCORD_WEBHOOK_URL"))
		if webhookURL == "" {
			return
		}

		// Do not include query strings, request bodies, credentials, or headers.
		payload := discordWebhookPayload{
			Content: "🐱 **Felino Auth access**\n" +
				"Method: `" + c.Request.Method + "`\n" +
				"Path: `" + c.Request.URL.Path + "`\n" +
				"Status: `" + http.StatusText(c.Writer.Status()) + " (" + itoa(c.Writer.Status()) + ")`\n" +
				"Duration: `" + time.Since(started).Round(time.Millisecond).String() + "`",
		}

		go deliverDiscordWebhook(webhookURL, payload)
	}
}

type discordWebhookPayload struct {
	Content string `json:"content"`
}

func deliverDiscordWebhook(webhookURL string, payload discordWebhookPayload) {
	body, err := json.Marshal(payload)
	if err != nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhookURL, bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
}

func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for value > 0 {
		i--
		buf[i] = byte('0' + value%10)
		value /= 10
	}
	return string(buf[i:])
}
