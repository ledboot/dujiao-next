package settingsmessaging

import (
	"errors"
	"reflect"
	"testing"

	settingsvalue "github.com/dujiao-next/internal/modules/settings/schema/value"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

func TestNotificationCenterDiscordPatchKeepsTokenAndNormalizesRecipients(t *testing.T) {
	current := NotificationCenterDefaultSetting()
	current.Channels.Discord.BotToken = "saved-bot-token"
	enabled := true
	emptyToken := "   "
	recipients := []string{
		"  https://discord.com/api/webhooks/123456789012345678/abcDEF_123-xyz  ",
		"https://discord.com/api/webhooks/123456789012345678/abcDEF_123-xyz",
		" 1234567890123456789 ",
	}
	mentionUserIDs := []string{
		" <@123456789012345678> ",
		"123456789012345678",
		"<@!987654321098765432>, 987654321098765432",
	}

	next, err := ApplyNotificationCenterSettingPatch(current, NotificationCenterSettingPatch{
		Channels: &NotificationChannelsPatch{
			Discord: &DiscordNotificationChannelPatch{
				Enabled:        &enabled,
				BotToken:       &emptyToken,
				Recipients:     &recipients,
				MentionUserIDs: &mentionUserIDs,
			},
		},
	})
	if err != nil {
		t.Fatalf("apply discord patch: %v", err)
	}
	if next.Channels.Discord.BotToken != "saved-bot-token" {
		t.Fatalf("empty patch must preserve bot token, got %q", next.Channels.Discord.BotToken)
	}
	wantRecipients := []string{
		"https://discord.com/api/webhooks/123456789012345678/abcDEF_123-xyz",
		"1234567890123456789",
	}
	if !reflect.DeepEqual(next.Channels.Discord.Recipients, wantRecipients) {
		t.Fatalf("unexpected discord recipients: %#v", next.Channels.Discord.Recipients)
	}
	wantMentions := []string{"123456789012345678", "987654321098765432"}
	if !reflect.DeepEqual(next.Channels.Discord.MentionUserIDs, wantMentions) {
		t.Fatalf("unexpected discord mention_user_ids: %#v", next.Channels.Discord.MentionUserIDs)
	}
}

func TestNotificationCenterDiscordMaskPersistenceAndRedaction(t *testing.T) {
	setting := NotificationCenterDefaultSetting()
	setting.Channels.Discord = DiscordNotificationChannelSetting{
		Enabled:        true,
		BotToken:       "Bot secret-discord-token",
		Recipients:     []string{"https://discordapp.com/api/webhooks/987654321098765432/secretTokenValue"},
		MentionUserIDs: []string{"123456789012345678"},
	}

	encoded := jsonmap.JSON(NotificationCenterSettingToMap(setting))
	decoded := DecodeNotificationCenterSetting(encoded, NotificationCenterDefaultSetting())
	if decoded.Channels.Discord.BotToken != "secret-discord-token" {
		t.Fatalf("persisted bot token was not normalized/decoded: %q", decoded.Channels.Discord.BotToken)
	}
	if !reflect.DeepEqual(decoded.Channels.Discord.MentionUserIDs, []string{"123456789012345678"}) {
		t.Fatalf("persisted mention_user_ids mismatch: %#v", decoded.Channels.Discord.MentionUserIDs)
	}
	if !decoded.Scenes.ProcurementFailed || !decoded.Scenes.ProductAutoDeactivated {
		t.Fatalf("expected operational scenes enabled by default: %+v", decoded.Scenes)
	}

	masked := MaskNotificationCenterSettingForAdmin(setting)
	channels := settingsvalue.ToStringAnyMap(masked["channels"])
	discord := settingsvalue.ToStringAnyMap(channels["discord"])
	if discord["bot_token"] != "" {
		t.Fatalf("admin response leaked discord bot token: %#v", discord["bot_token"])
	}
	if discord["has_bot_token"] != true {
		t.Fatalf("admin response must expose has_bot_token: %#v", discord["has_bot_token"])
	}
	if !reflect.DeepEqual(discord["mention_user_ids"], []string{"123456789012345678"}) {
		t.Fatalf("admin response must expose mention_user_ids: %#v", discord["mention_user_ids"])
	}

	redacted := RedactDiscordRecipient("https://discord.com/api/v10/webhooks/123456789012345678/super-secret-token")
	if redacted != "https://discord.com/api/webhooks/123456789012345678/***" {
		t.Fatalf("unexpected redacted webhook recipient: %q", redacted)
	}
	if got := RedactDiscordRecipient("1234567890123456789"); got != "1234567890123456789" {
		t.Fatalf("channel ID should stay intact, got %q", got)
	}
}

func TestValidateNotificationCenterDiscordConfiguration(t *testing.T) {
	validWebhook := NotificationCenterDefaultSetting()
	validWebhook.Channels.Discord = DiscordNotificationChannelSetting{
		Enabled:    true,
		Recipients: []string{"https://discord.com/api/webhooks/123456789012345678/token_abc-123"},
	}
	if err := ValidateNotificationCenterSetting(validWebhook); err != nil {
		t.Fatalf("expected valid webhook configuration without bot token, got %v", err)
	}

	validBot := NotificationCenterDefaultSetting()
	validBot.Channels.Discord = DiscordNotificationChannelSetting{
		Enabled:    true,
		BotToken:   "discord-bot-token",
		Recipients: []string{"1234567890123456789"},
	}
	if err := ValidateNotificationCenterSetting(validBot); err != nil {
		t.Fatalf("expected valid bot channel configuration, got %v", err)
	}

	invalidCases := []struct {
		name    string
		setting DiscordNotificationChannelSetting
	}{
		{
			name:    "enabled without recipients",
			setting: DiscordNotificationChannelSetting{Enabled: true},
		},
		{
			name: "channel id without bot token",
			setting: DiscordNotificationChannelSetting{
				Enabled:    true,
				Recipients: []string{"1234567890123456789"},
			},
		},
		{
			name: "non-discord webhook host rejected for SSRF safety",
			setting: DiscordNotificationChannelSetting{
				Enabled:    true,
				Recipients: []string{"https://127.0.0.1/api/webhooks/123456/token"},
			},
		},
		{
			name: "http scheme rejected",
			setting: DiscordNotificationChannelSetting{
				Enabled:    true,
				Recipients: []string{"http://discord.com/api/webhooks/123456/token"},
			},
		},
		{
			name: "invalid mention user id rejected",
			setting: DiscordNotificationChannelSetting{
				Enabled:        true,
				Recipients:     []string{"https://discord.com/api/webhooks/123456789012345678/token_abc-123"},
				MentionUserIDs: []string{"not-a-user-id"},
			},
		},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := NotificationCenterDefaultSetting()
			cfg.Channels.Discord = tc.setting
			if err := ValidateNotificationCenterSetting(cfg); !errors.Is(err, ErrNotificationConfigInvalid) {
				t.Fatalf("expected invalid config error, got %v", err)
			}
		})
	}
}

func TestInventoryAlertSwitchesDefaultTrueAndSupportPatch(t *testing.T) {
	def := NotificationCenterDefaultSetting()
	if !def.LowStockAlertEnabled || !def.OutOfStockAlertEnabled {
		t.Fatalf("expected inventory alert switches default true, got low=%v out=%v", def.LowStockAlertEnabled, def.OutOfStockAlertEnabled)
	}

	// Legacy raw map without switch keys should decode to true.
	decodedLegacy := DecodeNotificationCenterSetting(jsonmap.JSON{"default_locale": "zh-CN"}, def)
	if !decodedLegacy.LowStockAlertEnabled || !decodedLegacy.OutOfStockAlertEnabled {
		t.Fatalf("expected legacy decode to keep switches true, got low=%v out=%v", decodedLegacy.LowStockAlertEnabled, decodedLegacy.OutOfStockAlertEnabled)
	}

	disable := false
	patched, err := ApplyNotificationCenterSettingPatch(def, NotificationCenterSettingPatch{
		LowStockAlertEnabled:   &disable,
		OutOfStockAlertEnabled: &disable,
	})
	if err != nil {
		t.Fatalf("ApplyNotificationCenterSettingPatch failed: %v", err)
	}
	if patched.LowStockAlertEnabled || patched.OutOfStockAlertEnabled {
		t.Fatalf("expected switches false after patch, got low=%v out=%v", patched.LowStockAlertEnabled, patched.OutOfStockAlertEnabled)
	}

	roundTrip := DecodeNotificationCenterSetting(jsonmap.JSON(NotificationCenterSettingToMap(patched)), def)
	if roundTrip.LowStockAlertEnabled || roundTrip.OutOfStockAlertEnabled {
		t.Fatalf("expected roundTrip switches false, got low=%v out=%v", roundTrip.LowStockAlertEnabled, roundTrip.OutOfStockAlertEnabled)
	}
}
