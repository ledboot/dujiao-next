package smtp

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/dujiao-next/internal/config"
	notificationcontract "github.com/dujiao-next/internal/modules/notification/contract"
	settingsmessaging "github.com/dujiao-next/internal/modules/settings/schema/messaging"
)

const resendMaxResponseBytes = 64 * 1024

type resendAttachment struct {
	Filename    string `json:"filename"`
	Content     string `json:"content"`
	ContentType string `json:"content_type,omitempty"`
}

type resendEmailRequest struct {
	From        string             `json:"from"`
	To          []string           `json:"to"`
	Subject     string             `json:"subject"`
	Text        string             `json:"text,omitempty"`
	HTML        string             `json:"html,omitempty"`
	ReplyTo     string             `json:"reply_to,omitempty"`
	Attachments []resendAttachment `json:"attachments,omitempty"`
}

type resendErrorResponse struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}

func buildResendFromAddress(from, name string) string {
	addr := strings.TrimSpace(from)
	display := strings.NewReplacer("\r", " ", "\n", " ", "<", "", ">", "", `"`, "").Replace(name)
	display = strings.TrimSpace(display)
	if display == "" {
		return addr
	}
	if strings.ContainsAny(display, ",;:") {
		return fmt.Sprintf(`"%s" <%s>`, display, addr)
	}
	return fmt.Sprintf("%s <%s>", display, addr)
}

func resolveResendEndpoint(rawBaseURL string) (string, error) {
	base := strings.TrimRight(strings.TrimSpace(rawBaseURL), "/")
	if base == "" {
		base = settingsmessaging.DefaultResendBaseURL
	}
	parsed, err := url.Parse(base)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || strings.TrimSpace(parsed.Host) == "" {
		return "", fmt.Errorf("%w: invalid resend base url", notificationcontract.ErrEmailNotConfigured)
	}
	return base + "/emails", nil
}

func (s *Service) sendViaResend(cfg config.EmailConfig, msg outgoingEmail) error {
	apiKey := strings.TrimSpace(cfg.ResendAPIKey)
	if apiKey == "" {
		return notificationcontract.ErrEmailNotConfigured
	}
	endpoint, err := resolveResendEndpoint(cfg.ResendBaseURL)
	if err != nil {
		return err
	}

	fromName := strings.TrimSpace(msg.Brand.FromName)
	if fromName == "" {
		fromName = cfg.FromName
	}

	payload := resendEmailRequest{
		From:    buildResendFromAddress(cfg.From, fromName),
		To:      []string{strings.TrimSpace(msg.To)},
		Subject: msg.Subject,
		Text:    msg.TextBody,
		HTML:    msg.HTMLBody,
		ReplyTo: normalizeReplyToHeader(msg.Brand.ReplyTo),
	}
	if len(msg.Attachments) > 0 {
		payload.Attachments = make([]resendAttachment, 0, len(msg.Attachments))
		for _, att := range msg.Attachments {
			if len(att.Content) == 0 {
				continue
			}
			contentType := strings.TrimSpace(att.ContentType)
			if idx := strings.Index(contentType, ";"); idx > 0 {
				contentType = strings.TrimSpace(contentType[:idx])
			}
			payload.Attachments = append(payload.Attachments, resendAttachment{
				Filename:    sanitizeMIMEFilename(att.Filename),
				Content:     base64.StdEncoding.EncodeToString(att.Content),
				ContentType: contentType,
			})
		}
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal resend payload: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return fmt.Errorf("create resend request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := s.getHTTPClient().Do(req)
	if err != nil {
		return fmt.Errorf("resend request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, resendMaxResponseBytes))
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	var apiErr resendErrorResponse
	errMsg := strings.TrimSpace(string(respBody))
	if json.Unmarshal(respBody, &apiErr) == nil && (apiErr.Message != "" || apiErr.Name != "") {
		if apiErr.Name != "" && apiErr.Message != "" {
			errMsg = fmt.Sprintf("%s: %s", apiErr.Name, apiErr.Message)
		} else if apiErr.Message != "" {
			errMsg = apiErr.Message
		} else {
			errMsg = apiErr.Name
		}
	}
	if apiKey != "" && strings.Contains(errMsg, apiKey) {
		errMsg = strings.ReplaceAll(errMsg, apiKey, "[REDACTED]")
	}
	if errMsg == "" {
		errMsg = resp.Status
	}
	return normalizeEmailSendError(fmt.Errorf("resend api error (%d): %s", resp.StatusCode, errMsg))
}
