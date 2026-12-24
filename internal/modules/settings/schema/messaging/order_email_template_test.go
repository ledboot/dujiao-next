package settingsmessaging

import "testing"

func TestOrderEmailTemplateSettingDoesNotExposeCanceledScene(t *testing.T) {
	encoded := EncodeOrderEmailTemplateSetting(DefaultOrderEmailTemplateSetting())
	templates, ok := encoded["templates"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected encoded templates map, got %T", encoded["templates"])
	}
	if _, exists := templates["canceled"]; exists {
		t.Fatalf("canceled email scene must not be exposed")
	}

	// 旧版本保存的 canceled 字段应被安全忽略，并在下一次序列化时自然清除。
	templates["canceled"] = map[string]interface{}{
		"zh-CN": map[string]interface{}{"subject": "legacy", "body": "legacy"},
	}
	roundTrip := EncodeOrderEmailTemplateSetting(DecodeOrderEmailTemplateSetting(encoded, DefaultOrderEmailTemplateSetting()))
	roundTripTemplates, ok := roundTrip["templates"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected round-trip templates map, got %T", roundTrip["templates"])
	}
	if _, exists := roundTripTemplates["canceled"]; exists {
		t.Fatalf("legacy canceled email scene must be discarded")
	}
}

func TestOrderEmailTemplateSettingInvoiceSentDefaultDecodeAndPatch(t *testing.T) {
	defaults := DefaultOrderEmailTemplateSetting()
	if err := ValidateOrderEmailTemplateSetting(defaults); err != nil {
		t.Fatalf("default order email template should be valid: %v", err)
	}
	if defaults.Templates.InvoiceSent.ZHCN.Subject == "" || defaults.Templates.InvoiceSent.ZHTW.Body == "" || defaults.Templates.InvoiceSent.ENUS.Body == "" {
		t.Fatalf("expected invoice_sent defaults for all locales: %+v", defaults.Templates.InvoiceSent)
	}

	// 旧配置缺少 invoice_sent 时应回退默认值而不丢失。
	encoded := EncodeOrderEmailTemplateSetting(defaults)
	delete(encoded["templates"].(map[string]interface{}), "invoice_sent")
	decoded := DecodeOrderEmailTemplateSetting(encoded, defaults)
	if decoded.Templates.InvoiceSent.ZHCN.Subject != defaults.Templates.InvoiceSent.ZHCN.Subject {
		t.Fatalf("expected invoice_sent fallback from defaults, got %q", decoded.Templates.InvoiceSent.ZHCN.Subject)
	}

	customSubject := "您的电子发票 {{order_no}}"
	patched, err := ApplyOrderEmailTemplateSettingPatch(decoded, OrderEmailTemplateSettingPatch{
		Templates: &OrderEmailTemplatesPatch{
			InvoiceSent: &OrderEmailSceneTemplatePatch{
				ZHCN: &OrderEmailLocalizedTemplatePatch{Subject: &customSubject},
			},
		},
	})
	if err != nil {
		t.Fatalf("patch invoice_sent failed: %v", err)
	}
	if patched.Templates.InvoiceSent.ZHCN.Subject != customSubject {
		t.Fatalf("expected patched subject %q, got %q", customSubject, patched.Templates.InvoiceSent.ZHCN.Subject)
	}
	if patched.Templates.InvoiceSent.ENUS.Subject != defaults.Templates.InvoiceSent.ENUS.Subject {
		t.Fatalf("expected untouched en-US subject preserved, got %q", patched.Templates.InvoiceSent.ENUS.Subject)
	}
}
