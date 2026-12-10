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
	discordAPIBaseURL          = "https://discord.com/api/v10"
	discordRequestTimeout      = 10 * time.Second
	discordMaxContentRunes     = 2000
	discordMaxEmbedTitleRunes  = 256
	discordMaxEmbedDescRunes   = 4096
	discordMaxEmbedFields      = 25
	discordMaxFieldNameRunes   = 256
	discordMaxFieldValueRunes  = 1024
	discordMaxEmbedTotalRunes  = 5800
	discordMaxInlineValueRunes = 36
	discordUserAgent           = "DiscordBot (https://github.com/dujiao-next, 1.0)"

	discordColorSuccess = 0x10B981 // 绿：支付成功 / 充值成功
	discordColorWarning = 0xF59E0B // 黄：待人工交付 / 一般预警
	discordColorOrange  = 0xF97316 // 橙：商品或规格自动下架
	discordColorError   = 0xEF4444 // 红：上游采购失败 / 严重异常
	discordColorDefault = 0x5865F2 // 蓝紫：默认通知
)

var (
	discordListPrefixPattern = regexp.MustCompile(`^(?:[-*•]\s+|\d+[.)、]\s*)`)
	discordASCIIKeyPattern   = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9 &/_-]{0,27}$`)
	discordMentionPattern    = regexp.MustCompile(`(@everyone|@here|<@[!&]?\d+>)`)
)

type discordEmbedFooter struct {
	Text string `json:"text"`
}

type discordEmbedField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline,omitempty"`
}

type discordEmbed struct {
	Title       string              `json:"title,omitempty"`
	Description string              `json:"description,omitempty"`
	Color       int                 `json:"color"`
	Fields      []discordEmbedField `json:"fields,omitempty"`
	Footer      *discordEmbedFooter `json:"footer,omitempty"`
	Timestamp   string              `json:"timestamp,omitempty"`
}

type discordMessagePayload struct {
	Content string         `json:"content,omitempty"`
	Embeds  []discordEmbed `json:"embeds"`
}

// Sender 通过 Discord 官方频道 Webhook 或 Bot API 发送 Embed 消息卡片通知。
type Sender struct {
	httpClient             *http.Client
	apiBaseURL             string
	allowCustomWebhookHost bool
	nowFunc                func() time.Time
}

var _ contract.DiscordSender = (*Sender)(nil)

// New 创建 Discord 通知发送器。
func New() *Sender {
	return &Sender{
		httpClient: &http.Client{Timeout: discordRequestTimeout},
		apiBaseURL: discordAPIBaseURL,
		nowFunc:    time.Now,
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
		nowFunc:                time.Now,
	}
}

// SendMessage 向 Discord 频道 Webhook URL 或指定频道 ID 发送 Embed 消息卡片。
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

	now := time.Now()
	if s.nowFunc != nil {
		now = s.nowFunc()
	}
	wirePayload := buildDiscordCardPayload(message, now)
	payload, err := json.Marshal(wirePayload)
	if err != nil {
		return fmt.Errorf("%w: encode discord embed message: %v", contract.ErrSendFailed, err)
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

func buildDiscordCardPayload(msg contract.DiscordMessage, now time.Time) discordMessagePayload {
	title := strings.TrimSpace(msg.Title)
	body := strings.TrimSpace(strings.ReplaceAll(msg.Body, "\r\n", "\n"))
	if title != "" && body == title {
		body = ""
	}

	mentions := extractMentions(title + "\n" + body)
	desc, fields := parseBodyIntoEmbedParts(body)
	if title == "" && desc == "" && len(fields) == 0 {
		desc = "-"
	}

	embed := discordEmbed{
		Title:       truncateRunes(title, discordMaxEmbedTitleRunes),
		Description: truncateRunes(desc, discordMaxEmbedDescRunes),
		Color:       resolveEmbedColor(msg.EventType, msg.AlertLevel),
		Fields:      fields,
		Timestamp:   now.UTC().Format(time.RFC3339),
	}
	if footerText := resolveEmbedFooter(msg.EventType, msg.Locale); footerText != "" {
		embed.Footer = &discordEmbedFooter{Text: truncateRunes(footerText, 128)}
	}
	enforceEmbedTotalLimit(&embed)

	return discordMessagePayload{
		Content: truncateRunes(mentions, discordMaxContentRunes),
		Embeds:  []discordEmbed{embed},
	}
}

type parsedBodySection struct {
	name  string
	lines []string
}

func parseBodyIntoEmbedParts(body string) (string, []discordEmbedField) {
	if strings.TrimSpace(body) == "" {
		return "", nil
	}
	rawLines := strings.Split(body, "\n")
	preamble := make([]string, 0)
	sections := make([]parsedBodySection, 0)

	for _, rawLine := range rawLines {
		trimmed := strings.TrimSpace(rawLine)
		if trimmed == "" {
			continue
		}
		if key, val, ok := splitFieldHeader(trimmed); ok {
			sec := parsedBodySection{name: key}
			if val != "" {
				sec.lines = append(sec.lines, val)
			}
			sections = append(sections, sec)
			continue
		}
		if len(sections) == 0 {
			preamble = append(preamble, trimmed)
		} else {
			last := &sections[len(sections)-1]
			last.lines = append(last.lines, trimmed)
		}
	}

	if len(sections) == 0 {
		return strings.Join(preamble, "\n"), nil
	}

	fields := make([]discordEmbedField, 0, len(sections))
	for _, sec := range sections {
		val := strings.TrimSpace(strings.Join(sec.lines, "\n"))
		if val == "" {
			continue
		}
		if len(fields) >= discordMaxEmbedFields {
			last := &fields[len(fields)-1]
			combined := last.Value + "\n" + sec.name + ": " + val
			last.Value = truncateRunes(combined, discordMaxFieldValueRunes)
			last.Inline = false
			continue
		}
		inline := len(sec.lines) == 1 &&
			utf8.RuneCountInString(val) <= discordMaxInlineValueRunes &&
			!isFullWidthFieldName(sec.name)
		fields = append(fields, discordEmbedField{
			Name:   truncateRunes(sec.name, discordMaxFieldNameRunes),
			Value:  truncateRunes(val, discordMaxFieldValueRunes),
			Inline: inline,
		})
	}

	desc := strings.TrimSpace(strings.Join(preamble, "\n"))
	if len(fields) == 0 && desc == "" {
		return body, nil
	}
	return desc, fields
}

func splitFieldHeader(line string) (string, string, bool) {
	if discordListPrefixPattern.MatchString(line) {
		return "", "", false
	}
	if idx := strings.Index(line, "："); idx > 0 {
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+len("："):])
		keyRunes := utf8.RuneCountInString(key)
		if keyRunes >= 1 && keyRunes <= 24 && !strings.ContainsAny(key, "/\\") {
			return key, val, true
		}
	}
	if idx := strings.IndexByte(line, ':'); idx > 0 {
		key := strings.TrimSpace(line[:idx])
		rest := line[idx+1:]
		if (rest == "" || strings.HasPrefix(rest, " ")) && discordASCIIKeyPattern.MatchString(key) {
			return key, strings.TrimSpace(rest), true
		}
	}
	return "", "", false
}

func isFullWidthFieldName(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	for _, kw := range []string{
		"明细", "明細", "详情", "詳情", "摘要", "原因", "待处理商品", "待處理商品",
		"details", "reason", "summary", "items",
	} {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

func resolveEmbedColor(eventType, alertLevel string) int {
	switch strings.ToLower(strings.TrimSpace(eventType)) {
	case constants.NotificationEventOrderPaidSuccess,
		constants.NotificationEventWalletRechargeSuccess,
		constants.NotificationEventProcurementSucceeded:
		return discordColorSuccess
	case constants.NotificationEventManualFulfillmentPending:
		return discordColorWarning
	case constants.NotificationEventProductAutoDeactivated:
		return discordColorOrange
	case constants.NotificationEventProcurementFailed:
		return discordColorError
	case constants.NotificationEventExceptionAlert, constants.NotificationEventExceptionAlertCheck:
		if strings.EqualFold(strings.TrimSpace(alertLevel), "error") {
			return discordColorError
		}
		return discordColorWarning
	default:
		return discordColorDefault
	}
}

func resolveEmbedFooter(eventType, locale string) string {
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

func extractMentions(text string) string {
	matches := discordMentionPattern.FindAllString(text, -1)
	if len(matches) == 0 {
		return ""
	}
	seen := make(map[string]struct{}, len(matches))
	unique := make([]string, 0, len(matches))
	for _, m := range matches {
		if _, ok := seen[m]; ok {
			continue
		}
		seen[m] = struct{}{}
		unique = append(unique, m)
	}
	return strings.Join(unique, " ")
}

func enforceEmbedTotalLimit(embed *discordEmbed) {
	if embed == nil {
		return
	}
	total := utf8.RuneCountInString(embed.Title) + utf8.RuneCountInString(embed.Description)
	if embed.Footer != nil {
		total += utf8.RuneCountInString(embed.Footer.Text)
	}
	kept := make([]discordEmbedField, 0, len(embed.Fields))
	for _, f := range embed.Fields {
		fieldLen := utf8.RuneCountInString(f.Name) + utf8.RuneCountInString(f.Value)
		if total+fieldLen <= discordMaxEmbedTotalRunes {
			kept = append(kept, f)
			total += fieldLen
			continue
		}
		remaining := discordMaxEmbedTotalRunes - total - utf8.RuneCountInString(f.Name)
		if remaining > 16 {
			f.Value = truncateRunes(f.Value, remaining)
			kept = append(kept, f)
		}
		break
	}
	embed.Fields = kept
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
