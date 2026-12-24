package smtp

import (
	"bytes"
	"encoding/base64"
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
	"github.com/dujiao-next/internal/i18n"
	notificationcontract "github.com/dujiao-next/internal/modules/notification/contract"
	settingsmessaging "github.com/dujiao-next/internal/modules/settings/schema/messaging"
	"github.com/dujiao-next/internal/shared/mailbrand"
	"github.com/dujiao-next/internal/shared/money"
	"github.com/shopspring/decimal"
)

func TestSendInvoiceEmailViaResend(t *testing.T) {
	pdfBytes := []byte("%PDF-1.4 mock invoice bytes for 重庆大学")
	var gotAuth string
	var gotPath string
	var gotReq resendEmailRequest

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotPath = r.URL.Path
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}
		if err := json.Unmarshal(body, &gotReq); err != nil {
			t.Errorf("unmarshal request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"email_123"}`))
	}))
	defer server.Close()

	svc := New(&config.EmailConfig{
		Enabled:       true,
		Provider:      settingsmessaging.EmailProviderResend,
		From:          "invoice@example.com",
		FromName:      "示例商城",
		ResendAPIKey:  "re_test_secret_key",
		ResendBaseURL: server.URL,
	})

	err := svc.SendInvoiceEmail("bill@cqu.edu.cn", notificationcontract.InvoiceEmailInput{
		OrderNo:      "DJ20261224001",
		InvoiceType:  "general",
		InvoiceTitle: "重庆大学",
		InvoiceTaxNo: "12100000400002697C",
		InvoiceEmail: "bill@cqu.edu.cn",
		OrderAmount:  money.FromDecimal(decimal.RequireFromString("135.19")),
		TaxAmount:    money.FromDecimal(decimal.RequireFromString("1.34")),
		Currency:     "CNY",
		Remark:       "报销专用",
		SiteName:     "云柚AI",
		SiteURL:      "https://shop.99999911.xyz/",
		SiteLogo:     "/uploads/site/logo.png",
		MailBrand: mailbrand.Brand{
			SiteName: "白标分站",
			SiteURL:  "https://reseller.example.com",
			FromName: "白标分站",
			ReplyTo:  "support@reseller.example.com",
		},
		Attachment: notificationcontract.EmailAttachment{
			Filename:    "重庆大学_20261224163840.pdf",
			ContentType: "application/pdf",
			Content:     pdfBytes,
		},
	}, i18n.LocaleZH, nil)
	if err != nil {
		t.Fatalf("SendInvoiceEmail via resend failed: %v", err)
	}
	if gotPath != "/emails" {
		t.Fatalf("unexpected resend path: %q", gotPath)
	}
	if gotAuth != "Bearer re_test_secret_key" {
		t.Fatalf("unexpected Authorization header: %q", gotAuth)
	}
	if gotReq.From != "白标分站 <invoice@example.com>" {
		t.Fatalf("unexpected from: %q", gotReq.From)
	}
	if gotReq.ReplyTo != "support@reseller.example.com" {
		t.Fatalf("unexpected reply_to: %q", gotReq.ReplyTo)
	}
	if len(gotReq.To) != 1 || gotReq.To[0] != "bill@cqu.edu.cn" {
		t.Fatalf("unexpected to: %+v", gotReq.To)
	}
	if !strings.Contains(gotReq.Subject, "DJ20261224001") {
		t.Fatalf("subject missing order no: %q", gotReq.Subject)
	}
	if !strings.Contains(gotReq.HTML, "您好，订单 DJ20261224001 的电子发票已开具，请查收附件。") {
		t.Fatalf("html missing expected simplified copy: %s", gotReq.HTML)
	}
	if strings.Contains(gotReq.HTML, "#eff6ff") || strings.Contains(gotReq.HTML, "请查收本邮件附件以获取完整电子发票文件") || strings.Contains(gotReq.HTML, "电子发票附件") || strings.Contains(gotReq.HTML, "重庆大学_20261224163840.pdf") {
		t.Fatalf("html should not contain blue attachment box or repeated filename: %s", gotReq.HTML)
	}
	if !strings.Contains(gotReq.HTML, "重庆大学") || !strings.Contains(gotReq.HTML, "12100000400002697C") || !strings.Contains(gotReq.HTML, "报销专用") {
		t.Fatalf("html missing expected invoice details: %s", gotReq.HTML)
	}
	if !strings.Contains(gotReq.HTML, `<img src="https://shop.99999911.xyz/uploads/site/logo.png"`) {
		t.Fatalf("html missing resolved site logo img tag: %s", gotReq.HTML)
	}
	if strings.Contains(gotReq.HTML, "开票税额") || strings.Contains(gotReq.HTML, "1.34 CNY") {
		t.Fatalf("html should not contain invoice tax/fee row by default: %s", gotReq.HTML)
	}
	if !strings.Contains(gotReq.Text, "12100000400002697C") || !strings.Contains(gotReq.Text, "135.19 CNY") || !strings.Contains(gotReq.Text, "报销专用") {
		t.Fatalf("text fallback missing expected invoice details: %s", gotReq.Text)
	}
	if strings.Contains(gotReq.Text, "开票税额") || strings.Contains(gotReq.Text, "1.34 CNY") {
		t.Fatalf("text fallback should not contain invoice tax/fee row by default: %s", gotReq.Text)
	}
	if len(gotReq.Attachments) != 1 {
		t.Fatalf("expected 1 attachment, got %d", len(gotReq.Attachments))
	}
	att := gotReq.Attachments[0]
	if att.Filename != "重庆大学_20261224163840.pdf" || att.ContentType != "application/pdf" {
		t.Fatalf("unexpected attachment meta: %+v", att)
	}
	decoded, err := base64.StdEncoding.DecodeString(att.Content)
	if err != nil || !bytes.Equal(decoded, pdfBytes) {
		t.Fatalf("attachment content mismatch: err=%v got=%q", err, string(decoded))
	}
}

func TestSendViaResendErrorDoesNotLeakAPIKey(t *testing.T) {
	secret := "re_super_secret_should_not_leak"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"name":"validation_error","message":"bad key ` + secret + `"}`))
	}))
	defer server.Close()

	svc := New(&config.EmailConfig{
		Enabled:       true,
		Provider:      settingsmessaging.EmailProviderResend,
		From:          "noreply@example.com",
		ResendAPIKey:  secret,
		ResendBaseURL: server.URL,
	})
	err := svc.SendCustomEmail("user@example.com", "Test", "Hello")
	if err == nil {
		t.Fatal("expected error on 422 response")
	}
	if strings.Contains(err.Error(), secret) {
		t.Fatalf("error leaked api key: %v", err)
	}
	if !strings.Contains(err.Error(), "validation_error") {
		t.Fatalf("expected resend error details in message, got: %v", err)
	}
}

func TestBuildRichEmailMessageMultipartAlternativeAndPDF(t *testing.T) {
	pdfBytes := []byte("%PDF-1.4 binary content 0123456789abcdefghijklmnopqrstuvwxyz")
	raw := buildRichEmailMessage(
		buildFromAddress("invoice@example.com", "商城"),
		"buyer@example.com",
		"电子发票 - DJ001",
		"纯文本正文",
		"<html><body><p>HTML正文</p></body></html>",
		[]notificationcontract.EmailAttachment{
			{
				Filename:    "重庆大学_20261224163840.pdf",
				ContentType: "application/pdf",
				Content:     pdfBytes,
			},
		},
		"reply@example.com",
	)

	parsed, err := mail.ReadMessage(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("parse raw MIME message: %v", err)
	}
	mediaType, params, err := mime.ParseMediaType(parsed.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/mixed" {
		t.Fatalf("expected multipart/mixed, got %q err=%v", mediaType, err)
	}

	mr := multipart.NewReader(parsed.Body, params["boundary"])
	// 第 1 部分应为 multipart/alternative
	part1, err := mr.NextPart()
	if err != nil {
		t.Fatalf("read first part: %v", err)
	}
	p1Type, p1Params, err := mime.ParseMediaType(part1.Header.Get("Content-Type"))
	if err != nil || p1Type != "multipart/alternative" {
		t.Fatalf("expected multipart/alternative, got %q err=%v", p1Type, err)
	}
	altReader := multipart.NewReader(part1, p1Params["boundary"])
	altText, err := altReader.NextPart()
	if err != nil || !strings.HasPrefix(altText.Header.Get("Content-Type"), "text/plain") {
		t.Fatalf("expected text/plain alt part, err=%v type=%q", err, altText.Header.Get("Content-Type"))
	}
	altHTML, err := altReader.NextPart()
	if err != nil || !strings.HasPrefix(altHTML.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("expected text/html alt part, err=%v type=%q", err, altHTML.Header.Get("Content-Type"))
	}

	// 第 2 部分应为 PDF 附件且文件名可由 RFC 2047 解码还原。
	part2, err := mr.NextPart()
	if err != nil {
		t.Fatalf("read attachment part: %v", err)
	}
	if part2.Header.Get("Content-Type") != "application/pdf" {
		t.Fatalf("expected application/pdf attachment, got %q", part2.Header.Get("Content-Type"))
	}
	_, dispParams, err := mime.ParseMediaType(part2.Header.Get("Content-Disposition"))
	if err != nil {
		t.Fatalf("parse Content-Disposition: %v", err)
	}
	dec := new(mime.WordDecoder)
	decodedFilename, err := dec.DecodeHeader(dispParams["filename"])
	if err != nil {
		t.Fatalf("decode attachment filename: %v", err)
	}
	if decodedFilename != "重庆大学_20261224163840.pdf" {
		t.Fatalf("decoded filename = %q, want 重庆大学_20261224163840.pdf", decodedFilename)
	}
	rawBase64, _ := io.ReadAll(part2)
	decodedPDF, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(string(rawBase64), "\r\n", ""))
	if err != nil || !bytes.Equal(decodedPDF, pdfBytes) {
		t.Fatalf("decoded attachment mismatch: err=%v got=%q", err, string(decodedPDF))
	}
}

func TestBuildInvoiceEmailContentEscapesHTMLAndSupportsLocales(t *testing.T) {
	tmpl := settingsmessaging.DefaultOrderEmailTemplateSetting()
	tmpl.Templates.InvoiceSent.ENUS.Body = "Hello <script>alert(1)</script> order {{order_no}}"

	subject, textBody, htmlBody := buildInvoiceEmailContent(notificationcontract.InvoiceEmailInput{
		OrderNo:      "DJ-XSS-1",
		InvoiceType:  "special",
		InvoiceTitle: `Acme <b>"Corp"</b>`,
		InvoiceTaxNo: "TAX<999>",
		OrderAmount:  money.FromDecimal(decimal.RequireFromString("50.00")),
		TaxAmount:    money.FromDecimal(decimal.RequireFromString("2.50")),
		Currency:     "usd",
		Remark:       "note <img src=x onerror=alert(1)>",
		SiteName:     "Store <One>",
		SiteURL:      "javascript:alert(1)",
		SiteLogo:     "data:image/svg+xml,<svg onload=alert(1)>",
		Attachment: notificationcontract.EmailAttachment{
			Filename: "invoice_<1>.pdf",
			Content:  []byte("data"),
		},
	}, i18n.LocaleEN, tmpl)

	if !strings.Contains(subject, "DJ-XSS-1") {
		t.Fatalf("en subject missing order no: %q", subject)
	}
	if strings.Contains(htmlBody, "<script>") || strings.Contains(htmlBody, "<img src=x") || strings.Contains(htmlBody, "javascript:alert(1)") || strings.Contains(htmlBody, "data:image/svg+xml") || strings.Contains(htmlBody, "<img ") {
		t.Fatalf("html failed to escape or sanitize unsafe values: %s", htmlBody)
	}
	if !strings.Contains(htmlBody, "Special VAT Invoice") || !strings.Contains(htmlBody, "&lt;script&gt;") || !strings.Contains(htmlBody, "50.00 USD") {
		t.Fatalf("html missing expected escaped content: %s", htmlBody)
	}
	if !strings.Contains(textBody, "Special VAT Invoice") || !strings.Contains(textBody, "TAX<999>") {
		t.Fatalf("text fallback missing details: %s", textBody)
	}
}
