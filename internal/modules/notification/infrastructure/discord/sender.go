package discord

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dujiao-next/internal/modules/notification/contract"
	settingsmessaging "github.com/dujiao-next/internal/modules/settings/schema/messaging"
)

const (
	discordAPIBaseURL      = "https://discord.com/api/v10"
	discordRequestTimeout  = 10 * time.Second
	discordMaxContentRunes = 2000
	discordUserAgent       = "DiscordBot (https://github.com/dujiao-next, 1.0)"
)

// Sender 通过 Discord 官方频道 Webhook 或 Bot API 发送文本通知。
type Sender struct {
	httpClient             *http.Client
	apiBaseURL             string
	allowCustomWebhookHost bool
}

var _ contract.DiscordSender = (*Sender)(nil)

// New 创建 Discord 通知发送器。
func New() *Sender {
	return &Sender{
		httpClient: &http.Client{Timeout: discordRequestTimeout},
		apiBaseURL: discordAPIBaseURL,
	}
}

func newSenderForTest(client *http.Client, apiBaseURL string) *Sender {
	if client == nil {
		client = &http.Client{Timeout: discordRequestTimeout}
	}
	if strings.TrimSpace(apiBaseURL) == "" {
		apiBaseURL = discordAPIBaseURL
	}
	return &Sender{
		httpClient:             client,
		apiBaseURL:             strings.TrimRight(strings.TrimSpace(apiBaseURL), "/"),
		allowCustomWebhookHost: true,
	}
}

// SendMessage 向 Discord 频道 Webhook URL 或指定频道 ID 发送文本通知。
func (s *Sender) SendMessage(ctx context.Context, botToken, target, message string) error {
	if s == nil || s.httpClient == nil {
		return contract.ErrConfigInvalid
	}
	botToken = settingsmessaging.NormalizeDiscordBotToken(botToken)
	target = strings.TrimSpace(target)
	message = strings.TrimSpace(message)
	if target == "" || message == "" {
		return contract.ErrConfigInvalid
	}

	endpoint, authHeader, err := s.resolveEndpoint(botToken, target)
	if err != nil {
		return err
	}

	payload, err := json.Marshal(struct {
		Content string `json:"content"`
	}{
		Content: truncateRunes(message, discordMaxContentRunes),
	})
	if err != nil {
		return fmt.Errorf("%w: encode discord message: %v", contract.ErrSendFailed, err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("%w: build discord request: %v", contract.ErrSendFailed, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", discordUserAgent)
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("%w: discord request failed: %v", contract.ErrSendFailed, err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf(
			"%w: discord api status=%d body=%s",
			contract.ErrSendFailed,
			resp.StatusCode,
			strings.TrimSpace(string(respBody)),
		)
	}
	return nil
}

func (s *Sender) resolveEndpoint(botToken, target string) (string, string, error) {
	if settingsmessaging.IsDiscordWebhookURL(target) || (s.allowCustomWebhookHost && isWebhookPathURL(target)) {
		return target, "", nil
	}
	if settingsmessaging.IsDiscordChannelID(target) {
		if botToken == "" {
			return "", "", contract.ErrConfigInvalid
		}
		baseURL := strings.TrimRight(s.apiBaseURL, "/")
		if baseURL == "" {
			baseURL = discordAPIBaseURL
		}
		return fmt.Sprintf("%s/channels/%s/messages", baseURL, target), "Bot " + botToken, nil
	}
	return "", "", contract.ErrConfigInvalid
}

func isWebhookPathURL(raw string) bool {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return false
	}
	return strings.Contains(parsed.Path, "/api/webhooks/")
}

func truncateRunes(text string, limit int) string {
	if limit <= 0 || utf8.RuneCountInString(text) <= limit {
		return text
	}
	if limit <= 3 {
		return string([]rune(text)[:limit])
	}
	return string([]rune(text)[:limit-3]) + "..."
}
