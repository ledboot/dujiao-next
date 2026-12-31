package discord

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/modules/notification/contract"
)

func TestSenderSendsMarkdownQuoteViaWebhook(t *testing.T) {
	var gotPath, gotAuth, gotUA string
	var rawBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotUA = r.Header.Get("User-Agent")
		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read request body: %v", err)
		}
		if err := json.Unmarshal(data, &rawBody); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	sender := newSenderForTest(srv.Client(), srv.URL)
	webhookURL := srv.URL + "/api/webhooks/123456789012345678/demo-token"
	err := sender.SendMessage(context.Background(), "", "  "+webhookURL+"  ", contract.DiscordMessage{
		EventType: constants.NotificationEventProcurementFailed,
		Locale:    constants.LocaleZhCN,
		Title:     "上游采购下单失败告警",
		Body: strings.Join([]string{
			"@here",
			"本地订单号：DJ202612050001",
			"采购单ID：#18",
			"上游连接：主力上游货源站",
			"商品明细：",
			"1. Claude Pro / 美区成品号 x1",
			"失败原因：上游账户余额不足 (insufficient_balance)",
		}, "\n"),
	})
	if err != nil {
		t.Fatalf("send webhook message: %v", err)
	}
	if gotPath != "/api/webhooks/123456789012345678/demo-token" {
		t.Fatalf("unexpected webhook path: %q", gotPath)
	}
	if gotAuth != "" {
		t.Fatalf("webhook request must not send Authorization header, got %q", gotAuth)
	}
	if !strings.HasPrefix(gotUA, "DiscordBot") {
		t.Fatalf("unexpected user agent: %q", gotUA)
	}
	if _, hasEmbeds := rawBody["embeds"]; hasEmbeds {
		t.Fatalf("expected plain markdown message without embeds, got embeds=%#v", rawBody["embeds"])
	}
	content, _ := rawBody["content"].(string)
	want := strings.Join([]string{
		"@here",
		">>> ### 🔴 上游采购下单失败告警",
		"**本地订单号**：DJ202612050001",
		"**采购单ID**：#18",
		"**上游连接**：主力上游货源站",
		"**商品明细**：",
		"1. Claude Pro / 美区成品号 x1",
		"**失败原因**：上游账户余额不足 (insufficient_balance)",
		"-# 上游采购异常告警",
	}, "\n")
	if content != want {
		t.Fatalf("unexpected markdown content:\ngot:\n%s\n\nwant:\n%s", content, want)
	}
}

func TestSenderSendsViaBotTokenAndEnforcesContentLimit(t *testing.T) {
	var gotPath, gotAuth string
	var gotPayload discordMessagePayload
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&gotPayload)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"1"}`))
	}))
	defer srv.Close()

	sender := newSenderForTest(srv.Client(), srv.URL+"/api/v10")
	longParagraph := strings.Repeat("警", 4500)
	err := sender.SendMessage(context.Background(), " Bot my-token ", " 1234567890123456789 ", contract.DiscordMessage{
		EventType: constants.NotificationEventOrderPaidSuccess,
		Locale:    constants.LocaleEnUS,
		Title:     "Order Payment Succeeded",
		Body:      "Order No: DJ202612100001\n" + longParagraph,
	})
	if err != nil {
		t.Fatalf("send bot message: %v", err)
	}
	if gotPath != "/api/v10/channels/1234567890123456789/messages" {
		t.Fatalf("unexpected bot API path: %q", gotPath)
	}
	if gotAuth != "Bot my-token" {
		t.Fatalf("unexpected Authorization header: %q", gotAuth)
	}
	if !strings.HasPrefix(gotPayload.Content, ">>> ### 🟢 Order Payment Succeeded\n**Order No**: DJ202612100001\n") {
		t.Fatalf("unexpected content prefix: %q", gotPayload.Content[:min(120, len(gotPayload.Content))])
	}
	if utf8.RuneCountInString(gotPayload.Content) != discordMaxContentRunes || !strings.HasSuffix(gotPayload.Content, "...") {
		t.Fatalf("expected content truncated to %d runes, got %d", discordMaxContentRunes, utf8.RuneCountInString(gotPayload.Content))
	}
}

func TestSenderFormatsProcurementSucceededMarkdownQuote(t *testing.T) {
	payload := buildDiscordMarkdownPayload(contract.DiscordMessage{
		EventType: constants.NotificationEventProcurementSucceeded,
		Locale:    constants.LocaleZhCN,
		Title:     "上游采购重新下单成功通知",
		Body:      "本地订单号：DJ20261210-01\n采购单ID：#57\n上游采购订单号：UP20261210001",
	})
	want := strings.Join([]string{
		">>> ### 🟢 上游采购重新下单成功通知",
		"**本地订单号**：DJ20261210-01",
		"**采购单ID**：#57",
		"**上游采购订单号**：UP20261210001",
		"-# 上游采购重新下单成功",
	}, "\n")
	if payload.Content != want {
		t.Fatalf("unexpected procurement_succeeded payload:\ngot:\n%s\n\nwant:\n%s", payload.Content, want)
	}
}

func TestSenderBoldsInvoiceFieldsInOrderPaidMarkdownQuote(t *testing.T) {
	payload := buildDiscordMarkdownPayload(contract.DiscordMessage{
		EventType: constants.NotificationEventOrderPaidSuccess,
		Locale:    constants.LocaleZhCN,
		Title:     "订单支付成功通知",
		Body: strings.Join([]string{
			"订单号：DJ20261223214543026108",
			"订单金额：135.19 CNY",
			"开票类型：普票（3%）",
			"开票抬头：重庆大学",
			"开票税号：12100000400002697C",
			"发票邮箱：17636239185@163.com",
			"开票税额：3.94 CNY",
		}, "\n"),
	})
	want := strings.Join([]string{
		">>> ### 🟢 订单支付成功通知",
		"**订单号**：DJ20261223214543026108",
		"**订单金额**：135.19 CNY",
		"**开票类型**：普票（3%）",
		"**开票抬头**：重庆大学",
		"**开票税号**：12100000400002697C",
		"**发票邮箱**：17636239185@163.com",
		"**开票税额**：3.94 CNY",
		"-# 订单支付成功",
	}, "\n")
	if payload.Content != want {
		t.Fatalf("unexpected order_paid invoice payload:\ngot:\n%s\n\nwant:\n%s", payload.Content, want)
	}
}

func TestSenderBoldsUserIDFirstLineInOrderPaidMarkdownQuote(t *testing.T) {
	zhPayload := buildDiscordMarkdownPayload(contract.DiscordMessage{
		EventType: constants.NotificationEventOrderPaidSuccess,
		Locale:    constants.LocaleZhCN,
		Title:     "订单支付成功通知",
		Body:      "用户ID：14\n购买人：liminglin2602 <liminglin2602@163.com>\n订单号：DJ20261228084437012464\n优惠券抵扣：是（-10.00 CNY）",
	})
	wantZH := strings.Join([]string{
		">>> ### 🟢 订单支付成功通知",
		"**用户ID**：14",
		"**购买人**：liminglin2602 <liminglin2602@163.com>",
		"**订单号**：DJ20261228084437012464",
		"**优惠券抵扣**：是（-10.00 CNY）",
		"-# 订单支付成功",
	}, "\n")
	if zhPayload.Content != wantZH {
		t.Fatalf("unexpected zh-CN user_id payload:\ngot:\n%s\n\nwant:\n%s", zhPayload.Content, wantZH)
	}

	enPayload := buildDiscordMarkdownPayload(contract.DiscordMessage{
		EventType: constants.NotificationEventOrderPaidSuccess,
		Locale:    constants.LocaleEnUS,
		Title:     "Order Payment Succeeded",
		Body:      "User ID: 14\nCustomer: Alex Zhang <zhangsan@example.com>\nCoupon Discount: Yes (-10.00 CNY)",
	})
	wantEN := strings.Join([]string{
		">>> ### 🟢 Order Payment Succeeded",
		"**User ID**: 14",
		"**Customer**: Alex Zhang <zhangsan@example.com>",
		"**Coupon Discount**: Yes (-10.00 CNY)",
		"-# Order Paid",
	}, "\n")
	if enPayload.Content != wantEN {
		t.Fatalf("unexpected en-US user_id payload:\ngot:\n%s\n\nwant:\n%s", enPayload.Content, wantEN)
	}
}

func TestSenderRejectsInvalidTargetAndPropagatesAPIError(t *testing.T) {
	prodSender := New()
	for _, tc := range []struct {
		name     string
		botToken string
		target   string
		msg      contract.DiscordMessage
	}{
		{"missing target", "tok", "", contract.DiscordMessage{Title: "t", Body: "b"}},
		{"missing title and body", "tok", "1234567890123456789", contract.DiscordMessage{}},
		{"channel without token", "", "1234567890123456789", contract.DiscordMessage{Title: "t"}},
		{"untrusted webhook host", "", "https://evil.example.com/api/webhooks/123/abc", contract.DiscordMessage{Title: "t"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := prodSender.SendMessage(context.Background(), tc.botToken, tc.target, tc.msg)
			if !errors.Is(err, contract.ErrConfigInvalid) {
				t.Fatalf("expected ErrConfigInvalid, got %v", err)
			}
		})
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"message":"401: Unauthorized"}`))
	}))
	defer srv.Close()

	testSender := newSenderForTest(srv.Client(), srv.URL)
	err := testSender.SendMessage(context.Background(), "bad-token", "1234567890123456789", contract.DiscordMessage{Title: "hello"})
	if !errors.Is(err, contract.ErrSendFailed) {
		t.Fatalf("expected ErrSendFailed, got %v", err)
	}
}

func TestSenderPrependsConfiguredMentionUserIDsAboveQuote(t *testing.T) {
	payload := buildDiscordMarkdownPayload(contract.DiscordMessage{
		EventType:      constants.NotificationEventOrderPaidSuccess,
		Locale:         constants.LocaleZhCN,
		Title:          "订单支付成功通知",
		Body:           "@here\n<@123456789012345678>\n订单号：DJ202612310001",
		MentionUserIDs: []string{"<@123456789012345678>", "123456789012345678", "987654321098765432", "invalid"},
	})
	want := strings.Join([]string{
		"<@123456789012345678> <@987654321098765432> @here",
		">>> ### 🟢 订单支付成功通知",
		"**订单号**：DJ202612310001",
		"-# 订单支付成功",
	}, "\n")
	if payload.Content != want {
		t.Fatalf("unexpected mention payload:\ngot:\n%s\n\nwant:\n%s", payload.Content, want)
	}
}
