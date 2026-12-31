package smtp

import (
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/mail"
	"strings"
	"testing"

	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/i18n"
	settingsmessaging "github.com/dujiao-next/internal/modules/settings/schema/messaging"
	"github.com/dujiao-next/internal/shared/mailbrand"
)

func TestSendVerifyCodeViaResendIncludesHTMLCardAndTextFallback(t *testing.T) {
	var gotReq resendEmailRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}
		if err := json.Unmarshal(body, &gotReq); err != nil {
			t.Errorf("unmarshal request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"email_verify_123"}`))
	}))
	defer server.Close()

	svc := New(&config.EmailConfig{
		Enabled:       true,
		Provider:      settingsmessaging.EmailProviderResend,
		From:          "noreply@example.com",
		FromName:      "云柚AI",
		ResendAPIKey:  "re_test_secret_key",
		ResendBaseURL: server.URL,
		VerifyCode: config.VerifyCodeConfig{
			ExpireMinutes: 10,
		},
	})

	err := svc.SendVerifyCode("buyer@example.com", "482916", constants.VerifyPurposeRegister, i18n.LocaleZH, mailbrand.Brand{
		SiteName: "云柚AI",
		SiteURL:  "https://shop.99999911.xyz",
		SiteLogo: "/uploads/site/logo.png",
		FromName: "云柚AI",
		ReplyTo:  "support@example.com",
	})
	if err != nil {
		t.Fatalf("SendVerifyCode via resend failed: %v", err)
	}
	if !strings.Contains(gotReq.Subject, "云柚AI") || !strings.Contains(gotReq.Subject, "注册验证码") {
		t.Fatalf("unexpected subject: %q", gotReq.Subject)
	}
	if !strings.Contains(gotReq.Text, "482916") || !strings.Contains(gotReq.Text, "云柚AI") {
		t.Fatalf("text fallback missing expected content: %s", gotReq.Text)
	}
	for _, want := range []string{
		"482916",
		"一次性验证码",
		"账号注册",
		"10 分钟",
		`<img src="https://shop.99999911.xyz/uploads/site/logo.png"`,
		"https://shop.99999911.xyz",
	} {
		if !strings.Contains(gotReq.HTML, want) {
			t.Fatalf("html missing %q: %s", want, gotReq.HTML)
		}
	}
}

func TestBuildVerifyCodeEmailEscapesHTMLAndSupportsLocalesAndPurposes(t *testing.T) {
	tests := []struct {
		name        string
		locale      string
		purpose     string
		wantPurpose string
		wantBadge   string
		wantExpire  string
	}{
		{
			name:        "zh_tw_reset",
			locale:      i18n.LocaleTW,
			purpose:     constants.VerifyPurposeReset,
			wantPurpose: "重置密碼",
			wantBadge:   "驗證碼通知",
			wantExpire:  "15 分鐘",
		},
		{
			name:        "en_us_telegram_bind",
			locale:      i18n.LocaleEN,
			purpose:     constants.VerifyPurposeTelegramBind,
			wantPurpose: "Telegram binding",
			wantBadge:   "Verification Code",
			wantExpire:  "15 minutes",
		},
		{
			name:        "zh_cn_change_email",
			locale:      i18n.LocaleZH,
			purpose:     constants.VerifyPurposeChangeEmailOld,
			wantPurpose: "更换邮箱",
			wantBadge:   "验证码通知",
			wantExpire:  "15 分钟",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, textBody, htmlBody := buildVerifyCodeEmail("654321", tc.purpose, tc.locale, 15, mailbrand.Brand{
				SiteName: "Demo Shop",
				SiteURL:  "https://demo.example.com",
			})
			if !strings.Contains(textBody, "654321") {
				t.Fatalf("text fallback missing code: %s", textBody)
			}
			for _, want := range []string{"654321", tc.wantPurpose, tc.wantBadge, tc.wantExpire} {
				if !strings.Contains(htmlBody, want) {
					t.Fatalf("html missing %q: %s", want, htmlBody)
				}
			}
		})
	}

	_, _, safeHTML := buildVerifyCodeEmail("12<34>", constants.VerifyPurposeRegister, i18n.LocaleEN, 10, mailbrand.Brand{
		SiteName: "Store <script>alert(1)</script>",
		SiteURL:  "javascript:alert(1)",
		SiteLogo: "data:image/svg+xml,<svg onload=alert(1)>",
	})
	if strings.Contains(safeHTML, "<script>") || strings.Contains(safeHTML, "javascript:alert(1)") || strings.Contains(safeHTML, "data:image/svg+xml") || strings.Contains(safeHTML, "<img ") {
		t.Fatalf("html failed to escape or sanitize unsafe values: %s", safeHTML)
	}
	if !strings.Contains(safeHTML, "12&lt;34&gt;") || !strings.Contains(safeHTML, "Store &lt;script&gt;alert(1)&lt;/script&gt;") {
		t.Fatalf("html missing escaped values: %s", safeHTML)
	}
}

func TestBuildRichEmailMessageForVerifyCodeUsesMultipartAlternative(t *testing.T) {
	raw := buildRichEmailMessage(
		buildFromAddress("noreply@example.com", "云柚AI"),
		"buyer@example.com",
		"云柚AI - 注册验证码",
		"您的验证码是：482916",
		"<html><body><p>482916</p></body></html>",
		nil,
		"support@example.com",
	)
	parsed, err := mail.ReadMessage(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("parse raw MIME message: %v", err)
	}
	mediaType, params, err := mime.ParseMediaType(parsed.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/alternative" {
		t.Fatalf("expected multipart/alternative, got %q err=%v", mediaType, err)
	}
	mr := multipart.NewReader(parsed.Body, params["boundary"])
	altText, err := mr.NextPart()
	if err != nil || !strings.HasPrefix(altText.Header.Get("Content-Type"), "text/plain") {
		t.Fatalf("expected text/plain part, err=%v type=%q", err, altText.Header.Get("Content-Type"))
	}
	altHTML, err := mr.NextPart()
	if err != nil || !strings.HasPrefix(altHTML.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("expected text/html part, err=%v type=%q", err, altHTML.Header.Get("Content-Type"))
	}
}
