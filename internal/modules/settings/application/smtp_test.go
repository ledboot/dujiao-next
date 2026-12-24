package settingsapp

import (
	"testing"

	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/constants"
	settingsmessaging "github.com/dujiao-next/internal/modules/settings/schema/messaging"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

type mockSettingRepo struct {
	store map[string]jsonmap.JSON
}

func newMockSettingRepo() *mockSettingRepo {
	return &mockSettingRepo{store: map[string]jsonmap.JSON{}}
}

func (m *mockSettingRepo) GetByKey(key string) (jsonmap.JSON, bool, error) {
	value, ok := m.store[key]
	if !ok {
		return nil, false, nil
	}
	return value, true, nil
}

func (m *mockSettingRepo) Upsert(key string, value jsonmap.JSON) (jsonmap.JSON, error) {
	m.store[key] = value
	return value, nil
}

func TestNormalizeSMTPSetting(t *testing.T) {
	setting := settingsmessaging.NormalizeSMTPSetting(settingsmessaging.SMTPSetting{})
	if setting.Port != 587 {
		t.Fatalf("expected default port 587, got %d", setting.Port)
	}
	if setting.VerifyCode.Length != 6 {
		t.Fatalf("expected default verify length 6, got %d", setting.VerifyCode.Length)
	}
	if setting.VerifyCode.ExpireMinutes != 10 {
		t.Fatalf("expected default expire minutes 10, got %d", setting.VerifyCode.ExpireMinutes)
	}
}

func TestValidateSMTPSetting(t *testing.T) {
	invalid := settingsmessaging.NormalizeSMTPSetting(settingsmessaging.SMTPSetting{
		Enabled: true,
		Host:    "smtp.example.com",
		From:    "notify@example.com",
		UseTLS:  true,
		UseSSL:  true,
	})
	if err := settingsmessaging.ValidateSMTPSetting(invalid); err == nil {
		t.Fatal("expected tls/ssl conflict validation error")
	}

	valid := settingsmessaging.NormalizeSMTPSetting(settingsmessaging.SMTPSetting{
		Enabled:  true,
		Host:     "smtp.example.com",
		Port:     587,
		From:     "notify@example.com",
		UseTLS:   true,
		UseSSL:   false,
		Password: "secret",
		VerifyCode: settingsmessaging.SMTPVerifyCodeSetting{
			ExpireMinutes:       10,
			SendIntervalSeconds: 60,
			MaxAttempts:         5,
			Length:              6,
		},
	})
	if err := settingsmessaging.ValidateSMTPSetting(valid); err != nil {
		t.Fatalf("expected valid smtp config, got error: %v", err)
	}
}

func TestPatchSMTPSettingKeepsPasswordWhenEmpty(t *testing.T) {
	repo := newMockSettingRepo()
	svc := NewService(repo)

	defaultCfg := config.EmailConfig{
		Enabled:  true,
		Host:     "smtp.default.com",
		Port:     587,
		Username: "default-user",
		Password: "default-secret",
		From:     "default@example.com",
		FromName: "Default",
		UseTLS:   true,
		UseSSL:   false,
		VerifyCode: config.VerifyCodeConfig{
			ExpireMinutes:       10,
			SendIntervalSeconds: 60,
			MaxAttempts:         5,
			Length:              6,
		},
	}

	updated, err := svc.PatchSMTPSetting(defaultCfg, settingsmessaging.SMTPSettingPatch{
		Host:     ptrString("smtp.custom.com"),
		Password: ptrString(""),
	})
	if err != nil {
		t.Fatalf("patch smtp setting failed: %v", err)
	}
	if updated.Password != "default-secret" {
		t.Fatalf("expected password keep default-secret, got %q", updated.Password)
	}

	saved, ok := repo.store[constants.SettingKeySMTPConfig]
	if !ok {
		t.Fatalf("smtp setting was not saved")
	}
	if saved["password"] != "default-secret" {
		t.Fatalf("expected saved password keep old value, got %v", saved["password"])
	}
}

func TestValidateSMTPSettingResend(t *testing.T) {
	invalidProvider := settingsmessaging.NormalizeSMTPSetting(settingsmessaging.SMTPSetting{
		Enabled:  true,
		Provider: "mailgun",
		From:     "notify@example.com",
	})
	if err := settingsmessaging.ValidateSMTPSetting(invalidProvider); err == nil {
		t.Fatal("expected invalid provider error")
	}

	missingAPIKey := settingsmessaging.NormalizeSMTPSetting(settingsmessaging.SMTPSetting{
		Enabled:  true,
		Provider: settingsmessaging.EmailProviderResend,
		From:     "notify@example.com",
	})
	if err := settingsmessaging.ValidateSMTPSetting(missingAPIKey); err == nil {
		t.Fatal("expected missing resend_api_key error")
	}

	invalidBaseURL := settingsmessaging.NormalizeSMTPSetting(settingsmessaging.SMTPSetting{
		Enabled:       true,
		Provider:      settingsmessaging.EmailProviderResend,
		From:          "notify@example.com",
		ResendAPIKey:  "re_test_key",
		ResendBaseURL: "ftp://invalid.example.com",
	})
	if err := settingsmessaging.ValidateSMTPSetting(invalidBaseURL); err == nil {
		t.Fatal("expected invalid resend_base_url error")
	}

	valid := settingsmessaging.NormalizeSMTPSetting(settingsmessaging.SMTPSetting{
		Enabled:      true,
		Provider:     settingsmessaging.EmailProviderResend,
		From:         "invoice@example.com",
		ResendAPIKey: "re_secret_123",
	})
	if valid.ResendBaseURL != settingsmessaging.DefaultResendBaseURL {
		t.Fatalf("expected default resend base url, got %q", valid.ResendBaseURL)
	}
	if err := settingsmessaging.ValidateSMTPSetting(valid); err != nil {
		t.Fatalf("expected valid resend config without smtp host, got: %v", err)
	}
}

func TestPatchSMTPSettingResendPreservesAPIKeyAndMasksAdmin(t *testing.T) {
	repo := newMockSettingRepo()
	svc := NewService(repo)

	updated, err := svc.PatchSMTPSetting(config.EmailConfig{}, settingsmessaging.SMTPSettingPatch{
		Enabled:      ptrBool(true),
		Provider:     ptrString("RESEND"),
		From:         ptrString("invoice@example.com"),
		ResendAPIKey: ptrString("re_live_secret_xyz"),
	})
	if err != nil {
		t.Fatalf("patch resend setting failed: %v", err)
	}
	if updated.Provider != settingsmessaging.EmailProviderResend {
		t.Fatalf("expected normalized provider resend, got %q", updated.Provider)
	}

	updatedAgain, err := svc.PatchSMTPSetting(config.EmailConfig{}, settingsmessaging.SMTPSettingPatch{
		FromName:     ptrString("My Store"),
		ResendAPIKey: ptrString(""),
	})
	if err != nil {
		t.Fatalf("second patch failed: %v", err)
	}
	if updatedAgain.ResendAPIKey != "re_live_secret_xyz" {
		t.Fatalf("expected empty patch to keep api key, got %q", updatedAgain.ResendAPIKey)
	}

	masked := settingsmessaging.MaskSMTPSettingForAdmin(updatedAgain)
	if masked["resend_api_key"] != "" {
		t.Fatalf("masked resend_api_key must be empty, got %v", masked["resend_api_key"])
	}
	if masked["has_resend_api_key"] != true {
		t.Fatalf("expected has_resend_api_key=true, got %v", masked["has_resend_api_key"])
	}
	if masked["provider"] != settingsmessaging.EmailProviderResend {
		t.Fatalf("expected masked provider resend, got %v", masked["provider"])
	}
}

func ptrString(value string) *string {
	return &value
}

func ptrBool(value bool) *bool {
	return &value
}
