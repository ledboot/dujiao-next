package discord

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/modules/notification/contract"
	settingsmessaging "github.com/dujiao-next/internal/modules/settings/schema/messaging"
)

const (
	discordAPIBaseURL      = "https://discord.com/api/v10"
	discordRequestTimeout  = 10 * time.Second
	discordMaxContentRunes = 2000
	discordUserAgent       = "DiscordBot (https://github.com/dujiao-next, 1.0)"

	discordBadgeSuccess = "🟢" // 绿：支付成功 / 充值成功 / 采购重试成功
	discordBadgeWarning = "🟡" // 黄：待人工交付 / 一般预警
	discordBadgeOrange  = "🟠" // 橙：商品或规格自动下架
	discordBadgeError   = "🔴" // 红：上游采购失败 / 严重异常
	discordBadgeDefault = "🔵" // 蓝：默认通知
)

var (
	discordListPrefixPattern = regexp.MustCompile(`^(?:[-*•]\s+|\d+[.)、]\s*)`)
	discordASCIIKeyPattern   = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9 &/_-]{0,27}$`)
	discordMentionPattern    = regexp.MustCompile(`(@everyone|@here|<@[!&]?\d+>)`)
)

type discordMessagePayload struct {
	Content string `json:"content"`
}

// Sender 通过 Discord 官方频道 Webhook 或 Bot API 发送 Markdown 引用样式的纯文本通知。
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

// SendMessage 向 Discord 频道 Webhook URL 或指定频道 ID 发送纯文本 Markdown 引用样式通知。
func (s *Sender) SendMessage(ctx context.Context, botToken, target string, message contract.DiscordMessage) error {
	if s == nil || s.httpClient == nil {
		return contract.ErrConfigInvalid
	}
	botToken = settingsmessaging.NormalizeDiscordBotToken(botToken)
	target = strings.TrimSpace(target)
	title := strings.TrimSpace(message.Title)
	body := strings.TrimSpace(message.Body)
	if target == "" || (title == "" && body == "") {
		return contract.ErrConfigInvalid
	}

	endpoint, authHeader, err := s.resolveEndpoint(botToken, target)
	if err != nil {
		return err
	}

	wirePayload := buildDiscordMarkdownPayload(message)
	payload, err := json.Marshal(wirePayload)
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

func buildDiscordMarkdownPayload(msg contract.DiscordMessage) discordMessagePayload {
	title := strings.TrimSpace(msg.Title)
	body := strings.TrimSpace(strings.ReplaceAll(msg.Body, "\r\n", "\n"))
	if title != "" && body == title {
		body = ""
	}

	mentions := make([]string, 0)
	seenMentions := make(map[string]struct{})
	for _, rawUserID := range msg.MentionUserIDs {
		userID := settingsmessaging.NormalizeDiscordMentionUserID(rawUserID)
		if !settingsmessaging.IsDiscordUserID(userID) {
			continue
		}
		mention := fmt.Sprintf("<@%s>", userID)
		if _, exists := seenMentions[mention]; exists {
			continue
		}
		seenMentions[mention] = struct{}{}
		mentions = append(mentions, mention)
	}
	bodyLines := make([]string, 0)

	if body != "" {
		for _, rawLine := range strings.Split(body, "\n") {
			trimmed := strings.TrimSpace(rawLine)
			if trimmed == "" {
				continue
			}
			if lineMentions, ok := extractStandaloneMentions(trimmed); ok {
				for _, m := range lineMentions {
					if _, exists := seenMentions[m]; exists {
						continue
					}
					seenMentions[m] = struct{}{}
					mentions = append(mentions, m)
				}
				continue
			}
			bodyLines = append(bodyLines, trimmed)
		}
	}

	cardLines := make([]string, 0, len(bodyLines)+2)
	if title != "" {
		cardLines = append(cardLines, formatMarkdownTitle(title, msg.EventType, msg.AlertLevel))
	}
	for _, line := range bodyLines {
		if key, sep, val, ok := splitFieldHeader(line); ok {
			if val != "" {
				cardLines = append(cardLines, fmt.Sprintf("**%s**%s%s", key, sep, val))
			} else {
				cardLines = append(cardLines, fmt.Sprintf("**%s**%s", key, strings.TrimRight(sep, " ")))
			}
			continue
		}
		cardLines = append(cardLines, line)
	}
	if footerText := resolveFooter(msg.EventType, msg.Locale); footerText != "" {
		cardLines = append(cardLines, "-# "+footerText)
	}
	if len(cardLines) == 0 {
		cardLines = append(cardLines, "-")
	}

	content := ">>> " + strings.Join(cardLines, "\n")
	if len(mentions) > 0 {
		content = strings.Join(mentions, " ") + "\n" + content
	}

	return discordMessagePayload{
		Content: truncateRunes(content, discordMaxContentRunes),
	}
}

func formatMarkdownTitle(title, eventType, alertLevel string) string {
	for _, prefix := range []string{
		discordBadgeSuccess, discordBadgeWarning, discordBadgeOrange, discordBadgeError, discordBadgeDefault,
		"✅", "⚠️", "❌",
	} {
		if strings.HasPrefix(title, prefix) {
			return "### " + title
		}
	}
	return fmt.Sprintf("### %s %s", resolveStatusBadge(eventType, alertLevel), title)
}

func splitFieldHeader(line string) (string, string, string, bool) {
	if discordListPrefixPattern.MatchString(line) {
		return "", "", "", false
	}
	if idx := strings.Index(line, "："); idx > 0 {
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+len("："):])
		keyRunes := utf8.RuneCountInString(key)
		if keyRunes >= 1 && keyRunes <= 24 && !strings.ContainsAny(key, "/\\*") {
			return key, "：", val, true
		}
	}
	if idx := strings.IndexByte(line, ':'); idx > 0 {
		key := strings.TrimSpace(line[:idx])
		rest := line[idx+1:]
		if (rest == "" || strings.HasPrefix(rest, " ")) && discordASCIIKeyPattern.MatchString(key) {
			return key, ": ", strings.TrimSpace(rest), true
		}
	}
	return "", "", "", false
}

func resolveStatusBadge(eventType, alertLevel string) string {
	switch strings.ToLower(strings.TrimSpace(eventType)) {
	case constants.NotificationEventOrderPaidSuccess,
		constants.NotificationEventWalletRechargeSuccess,
		constants.NotificationEventProcurementSucceeded:
		return discordBadgeSuccess
	case constants.NotificationEventManualFulfillmentPending:
		return discordBadgeWarning
	case constants.NotificationEventProductAutoDeactivated:
		return discordBadgeOrange
	case constants.NotificationEventProcurementFailed:
		return discordBadgeError
	case constants.NotificationEventExceptionAlert, constants.NotificationEventExceptionAlertCheck:
		if strings.EqualFold(strings.TrimSpace(alertLevel), "error") {
			return discordBadgeError
		}
		return discordBadgeWarning
	default:
		return discordBadgeDefault
	}
}

func resolveFooter(eventType, locale string) string {
	type label struct{ zhCN, zhTW, enUS string }
	labels := map[string]label{
		constants.NotificationEventWalletRechargeSuccess:    {"用户充值通知", "用戶儲值通知", "Wallet Recharge"},
		constants.NotificationEventOrderPaidSuccess:         {"订单支付成功", "訂單支付成功", "Order Paid"},
		constants.NotificationEventManualFulfillmentPending: {"待人工交付提醒", "待人工交付提醒", "Manual Fulfillment"},
		constants.NotificationEventProcurementFailed:        {"上游采购异常告警", "上游採購異常告警", "Procurement Alert"},
		constants.NotificationEventProcurementSucceeded:     {"上游采购重新下单成功", "上游採購重新下單成功", "Procurement Re-order Succeeded"},
		constants.NotificationEventProductAutoDeactivated:   {"商品自动下架告警", "商品自動下架告警", "Auto-Deactivated Alert"},
		constants.NotificationEventExceptionAlert:           {"系统异常巡检告警", "系統異常巡檢告警", "System Exception Alert"},
		constants.NotificationEventExceptionAlertCheck:      {"系统异常巡检告警", "系統異常巡檢告警", "System Exception Alert"},
	}
	matched, ok := labels[strings.ToLower(strings.TrimSpace(eventType))]
	if !ok {
		return ""
	}
	switch settingsmessaging.NormalizeNotificationLocale(locale) {
	case constants.LocaleZhTW:
		return matched.zhTW
	case constants.LocaleEnUS:
		return matched.enUS
	default:
		return matched.zhCN
	}
}

func extractStandaloneMentions(line string) ([]string, bool) {
	matches := discordMentionPattern.FindAllString(line, -1)
	if len(matches) == 0 {
		return nil, false
	}
	if strings.TrimSpace(discordMentionPattern.ReplaceAllString(line, "")) != "" {
		return nil, false
	}
	return matches, true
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
