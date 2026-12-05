package discord

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/dujiao-next/internal/modules/notification/contract"
)

func TestSenderSendsViaWebhookWithoutBotToken(t *testing.T) {
	var gotPath, gotAuth, gotUA, gotContent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotUA = r.Header.Get("User-Agent")
		var body struct {
			Content string `json:"content"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		gotContent = body.Content
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	sender := newSenderForTest(srv.Client(), srv.URL)
	webhookURL := srv.URL + "/api/webhooks/123456789012345678/demo-token"
	if err := sender.SendMessage(context.Background(), "", "  "+webhookURL+"  ", "  hello discord  "); err != nil {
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
	if gotContent != "hello discord" {
		t.Fatalf("unexpected content: %q", gotContent)
	}
}

func TestSenderSendsViaBotTokenToChannelAndTruncatesOver2000Runes(t *testing.T) {
	var gotPath, gotAuth, gotContent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		var body struct {
			Content string `json:"content"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		gotContent = body.Content
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"1"}`))
	}))
	defer srv.Close()

	sender := newSenderForTest(srv.Client(), srv.URL+"/api/v10")
	longMsg := strings.Repeat("警", 2105)
	if err := sender.SendMessage(context.Background(), " Bot my-token ", " 1234567890123456789 ", longMsg); err != nil {
		t.Fatalf("send bot message: %v", err)
	}
	if gotPath != "/api/v10/channels/1234567890123456789/messages" {
		t.Fatalf("unexpected bot API path: %q", gotPath)
	}
	if gotAuth != "Bot my-token" {
		t.Fatalf("unexpected Authorization header: %q", gotAuth)
	}
	if utf8.RuneCountInString(gotContent) != discordMaxContentRunes || !strings.HasSuffix(gotContent, "...") {
		t.Fatalf("expected truncated 2000-rune message, got runes=%d", utf8.RuneCountInString(gotContent))
	}
}

func TestSenderRejectsInvalidTargetAndPropagatesAPIError(t *testing.T) {
	prodSender := New()
	for _, tc := range []struct {
		name     string
		botToken string
		target   string
		message  string
	}{
		{"missing target", "tok", "", "msg"},
		{"missing message", "tok", "1234567890123456789", ""},
		{"channel without token", "", "1234567890123456789", "msg"},
		{"untrusted webhook host", "", "https://evil.example.com/api/webhooks/123/abc", "msg"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := prodSender.SendMessage(context.Background(), tc.botToken, tc.target, tc.message)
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
	err := testSender.SendMessage(context.Background(), "bad-token", "1234567890123456789", "hello")
	if !errors.Is(err, contract.ErrSendFailed) {
		t.Fatalf("expected ErrSendFailed, got %v", err)
	}
}
