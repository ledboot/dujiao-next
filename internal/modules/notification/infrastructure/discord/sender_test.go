package discord

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/modules/notification/contract"
)

func TestSenderSendsStructuredEmbedCardViaWebhook(t *testing.T) {
	var gotPath, gotAuth, gotUA string
	var gotPayload discordMessagePayload
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotUA = r.Header.Get("User-Agent")
		if err := json.NewDecoder(r.Body).Decode(&gotPayload); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	sender := newSenderForTest(srv.Client(), srv.URL)
	fixedTime := time.Date(2026, 12, 6, 3, 40, 0, 0, time.UTC)
	sender.nowFunc = func() time.Time { return fixedTime }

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
		t.Fatalf("send webhook card: %v", err)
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
	if gotPayload.Content != "@here" {
		t.Fatalf("expected @here mention extracted to top-level content, got %q", gotPayload.Content)
	}
	if len(gotPayload.Embeds) != 1 {
		t.Fatalf("expected 1 embed card, got %d", len(gotPayload.Embeds))
	}
	embed := gotPayload.Embeds[0]
	if embed.Title != "上游采购下单失败告警" || embed.Color != discordColorError {
		t.Fatalf("unexpected embed title/color: %+v", embed)
	}
	if embed.Timestamp != "2026-12-06T03:40:00Z" || embed.Footer == nil || embed.Footer.Text != "上游采购异常告警" {
		t.Fatalf("unexpected embed footer/timestamp: %+v", embed)
	}
	if len(embed.Fields) != 5 {
		t.Fatalf("expected 5 parsed fields, got %d: %+v", len(embed.Fields), embed.Fields)
	}
	if !embed.Fields[0].Inline || embed.Fields[0].Name != "本地订单号" || embed.Fields[0].Value != "DJ202612050001" {
		t.Fatalf("unexpected first field: %+v", embed.Fields[0])
	}
	if embed.Fields[3].Inline || embed.Fields[3].Name != "商品明细" || embed.Fields[3].Value != "1. Claude Pro / 美区成品号 x1" {
		t.Fatalf("expected full-width items field with list line preserved, got %+v", embed.Fields[3])
	}
	if embed.Fields[4].Inline || embed.Fields[4].Name != "失败原因" {
		t.Fatalf("expected full-width reason field, got %+v", embed.Fields[4])
	}
}

func TestSenderSendsViaBotTokenAndEnforcesEmbedLimits(t *testing.T) {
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
		Body:      longParagraph,
	})
	if err != nil {
		t.Fatalf("send bot embed message: %v", err)
	}
	if gotPath != "/api/v10/channels/1234567890123456789/messages" {
		t.Fatalf("unexpected bot API path: %q", gotPath)
	}
	if gotAuth != "Bot my-token" {
		t.Fatalf("unexpected Authorization header: %q", gotAuth)
	}
	if len(gotPayload.Embeds) != 1 {
		t.Fatalf("expected 1 embed, got %d", len(gotPayload.Embeds))
	}
	embed := gotPayload.Embeds[0]
	if embed.Color != discordColorSuccess {
		t.Fatalf("expected success color, got %x", embed.Color)
	}
	if utf8.RuneCountInString(embed.Description) != discordMaxEmbedDescRunes || !strings.HasSuffix(embed.Description, "...") {
		t.Fatalf("expected description truncated to %d runes, got %d", discordMaxEmbedDescRunes, utf8.RuneCountInString(embed.Description))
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
