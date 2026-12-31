package smtp

import (
	"fmt"
	"html"
	"strings"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/i18n"
	"github.com/dujiao-next/internal/shared/mailbrand"
)

type verifyCodeEmailLabels struct {
	badge        string
	cardTitle    string
	purposeLabel string
	expireLabel  string
	securityTip  string
	footerVisit  string
}

func resolveVerifyCodeEmailLabels(locale string) verifyCodeEmailLabels {
	switch locale {
	case i18n.LocaleTW:
		return verifyCodeEmailLabels{
			badge:        "驗證碼通知",
			cardTitle:    "一次性驗證碼",
			purposeLabel: "驗證用途",
			expireLabel:  "有效時間",
			securityTip:  "如非本人操作，請忽略此郵件，您的帳號安全不會受到任何影響。",
			footerVisit:  "前往站點",
		}
	case i18n.LocaleEN:
		return verifyCodeEmailLabels{
			badge:        "Verification Code",
			cardTitle:    "One-Time Verification Code",
			purposeLabel: "Purpose",
			expireLabel:  "Expires In",
			securityTip:  "If you did not request this code, you can safely ignore this email.",
			footerVisit:  "Visit site",
		}
	default:
		return verifyCodeEmailLabels{
			badge:        "验证码通知",
			cardTitle:    "一次性验证码",
			purposeLabel: "验证用途",
			expireLabel:  "有效时间",
			securityTip:  "如非本人操作，请忽略此邮件，您的账号安全不会受到任何影响。",
			footerVisit:  "访问站点",
		}
	}
}

func resolveVerifyCodePurposeLabel(purpose, locale string) string {
	purposeKey := strings.ToLower(strings.TrimSpace(purpose))
	switch locale {
	case i18n.LocaleTW:
		switch purposeKey {
		case constants.VerifyPurposeRegister:
			return "帳號註冊"
		case constants.VerifyPurposeReset:
			return "重置密碼"
		case constants.VerifyPurposeTelegramBind:
			return "綁定 Telegram"
		case constants.VerifyPurposeChangeEmailOld, constants.VerifyPurposeChangeEmailNew:
			return "更換信箱"
		default:
			return "信箱驗證"
		}
	case i18n.LocaleEN:
		switch purposeKey {
		case constants.VerifyPurposeRegister:
			return "Account registration"
		case constants.VerifyPurposeReset:
			return "Password reset"
		case constants.VerifyPurposeTelegramBind:
			return "Telegram binding"
		case constants.VerifyPurposeChangeEmailOld, constants.VerifyPurposeChangeEmailNew:
			return "Email change"
		default:
			return "Email verification"
		}
	default:
		switch purposeKey {
		case constants.VerifyPurposeRegister:
			return "账号注册"
		case constants.VerifyPurposeReset:
			return "重置密码"
		case constants.VerifyPurposeTelegramBind:
			return "绑定 Telegram"
		case constants.VerifyPurposeChangeEmailOld, constants.VerifyPurposeChangeEmailNew:
			return "更换邮箱"
		default:
			return "邮箱验证"
		}
	}
}

func buildVerifyCodeEmail(code, purpose, locale string, expireMinutes int, brand mailbrand.Brand) (subject, textBody, htmlBody string) {
	subject, textBody = buildVerifyCodeContent(code, purpose, locale, brand)
	normalized := normalizeLocale(locale)
	siteName := strings.TrimSpace(brand.SiteName)
	siteURL := sanitizeSiteURL(brand.SiteURL)
	siteLogo := sanitizeSiteAssetURL(brand.SiteLogo, siteURL)
	htmlBody = buildVerifyCodeHTMLCard(normalized, strings.TrimSpace(code), purpose, expireMinutes, siteName, siteURL, siteLogo)
	return subject, textBody, htmlBody
}

func buildVerifyCodeHTMLCard(
	locale string,
	code string,
	purpose string,
	expireMinutes int,
	siteName string,
	siteURL string,
	siteLogo string,
) string {
	labels := resolveVerifyCodeEmailLabels(locale)
	purposeLabel := resolveVerifyCodePurposeLabel(purpose, locale)

	langAttr := "zh-CN"
	switch locale {
	case i18n.LocaleTW:
		langAttr = "zh-TW"
	case i18n.LocaleEN:
		langAttr = "en"
	}

	headerBrand := siteName
	if headerBrand == "" {
		headerBrand = labels.badge
	}
	headerBrandHTML := html.EscapeString(headerBrand)
	if siteLogo != "" {
		headerBrandHTML = fmt.Sprintf(
			`<table role="presentation" cellpadding="0" cellspacing="0" border="0"><tr><td style="padding-right:10px;vertical-align:middle;"><img src="%s" alt="%s" height="32" style="display:block;height:32px;max-width:120px;width:auto;border-radius:6px;background-color:#ffffff;padding:2px;"></td><td style="font-size:18px;font-weight:600;color:#ffffff;line-height:1.4;vertical-align:middle;">%s</td></tr></table>`,
			html.EscapeString(siteLogo),
			html.EscapeString(headerBrand),
			html.EscapeString(headerBrand),
		)
	}

	var introHTML string
	var validityHint string
	var expireValue string
	escapedPurpose := html.EscapeString(purposeLabel)
	switch locale {
	case i18n.LocaleTW:
		introHTML = fmt.Sprintf(`您好，您正在進行 <strong style="color:#0f172a;">%s</strong>，請在頁面輸入下方驗證碼完成驗證。`, escapedPurpose)
		if expireMinutes > 0 {
			validityHint = fmt.Sprintf("該驗證碼將在 %d 分鐘內有效，請勿洩露給他人。", expireMinutes)
			expireValue = fmt.Sprintf("%d 分鐘", expireMinutes)
		} else {
			validityHint = "請勿將該驗證碼洩露給他人。"
		}
	case i18n.LocaleEN:
		introHTML = fmt.Sprintf(`Hello, please enter the verification code below to complete <strong style="color:#0f172a;">%s</strong>.`, escapedPurpose)
		if expireMinutes > 0 {
			validityHint = fmt.Sprintf("This code expires in %d minutes. Do not share it with anyone.", expireMinutes)
			expireValue = fmt.Sprintf("%d minutes", expireMinutes)
		} else {
			validityHint = "Do not share this code with anyone."
		}
	default:
		introHTML = fmt.Sprintf(`您好，您正在进行 <strong style="color:#0f172a;">%s</strong>，请在页面输入下方验证码完成验证。`, escapedPurpose)
		if expireMinutes > 0 {
			validityHint = fmt.Sprintf("该验证码将在 %d 分钟内有效，请勿泄露给他人。", expireMinutes)
			expireValue = fmt.Sprintf("%d 分钟", expireMinutes)
		} else {
			validityHint = "请勿将该验证码泄露给他人。"
		}
	}

	rows := make([]invoiceDetailRow, 0, 2)
	rows = append(rows, invoiceDetailRow{label: labels.purposeLabel, value: purposeLabel})
	if expireValue != "" {
		rows = append(rows, invoiceDetailRow{label: labels.expireLabel, value: expireValue, monospace: true})
	}

	var rowsHTML strings.Builder
	for i, row := range rows {
		borderBottom := "border-bottom:1px solid #e2e8f0;"
		if i == len(rows)-1 {
			borderBottom = ""
		}
		fontFamily := "font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,'PingFang SC','Microsoft YaHei',sans-serif;"
		if row.monospace {
			fontFamily = "font-family:'SFMono-Regular',Consolas,'Liberation Mono',Menlo,monospace;"
		}
		rowsHTML.WriteString(fmt.Sprintf(
			`<tr>
<td style="padding:10px 14px;%sfont-size:13px;color:#64748b;width:36%%;vertical-align:top;">%s</td>
<td style="padding:10px 14px;%sfont-size:13px;color:#0f172a;font-weight:500;word-break:break-all;%s">%s</td>
</tr>`,
			borderBottom,
			html.EscapeString(row.label),
			borderBottom,
			fontFamily,
			html.EscapeString(row.value),
		))
	}

	var footerContent string
	if siteName != "" && siteURL != "" {
		footerContent = fmt.Sprintf(
			`%s &middot; <a href="%s" style="color:#475569;text-decoration:underline;">%s</a>`,
			html.EscapeString(siteName),
			html.EscapeString(siteURL),
			html.EscapeString(siteURL),
		)
	} else if siteName != "" {
		footerContent = html.EscapeString(siteName)
	} else if siteURL != "" {
		footerContent = fmt.Sprintf(
			`<a href="%s" style="color:#475569;text-decoration:underline;">%s</a>`,
			html.EscapeString(siteURL),
			html.EscapeString(labels.footerVisit),
		)
	}

	var footerHTML string
	if footerContent != "" {
		footerHTML = fmt.Sprintf(
			`<tr>
<td style="padding:16px 28px;background-color:#f8fafc;border-top:1px solid #e2e8f0;font-size:12px;color:#64748b;text-align:center;">
%s
</td>
</tr>`,
			footerContent,
		)
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="%s">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width,initial-scale=1.0">
<title>%s</title>
</head>
<body style="margin:0;padding:0;background-color:#f1f5f9;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,'PingFang SC','Microsoft YaHei',sans-serif;color:#0f172a;">
<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="background-color:#f1f5f9;padding:24px 12px;">
<tr>
<td align="center">
<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="max-width:600px;background-color:#ffffff;border:1px solid #e2e8f0;border-radius:12px;overflow:hidden;">
<tr>
<td style="padding:20px 28px;background-color:#0f172a;color:#ffffff;">
<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0">
<tr>
<td style="font-size:18px;font-weight:600;color:#ffffff;line-height:1.4;">%s</td>
<td align="right" style="vertical-align:middle;">
<span style="display:inline-block;padding:4px 10px;background-color:#1e293b;border:1px solid #334155;border-radius:999px;font-size:12px;color:#e2e8f0;white-space:nowrap;">%s</span>
</td>
</tr>
</table>
</td>
</tr>
<tr>
<td style="padding:24px 28px;">
<p style="margin:0;font-size:14px;line-height:1.7;color:#334155;">%s</p>
<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="margin-top:20px;background-color:#f8fafc;border:1px solid #e2e8f0;border-radius:8px;overflow:hidden;">
<tr>
<td colspan="2" style="padding:10px 14px;background-color:#f1f5f9;border-bottom:1px solid #e2e8f0;font-size:12px;font-weight:600;color:#334155;letter-spacing:0.02em;">%s</td>
</tr>
<tr>
<td colspan="2" style="padding:24px 16px;background-color:#ffffff;border-bottom:1px solid #e2e8f0;text-align:center;">
<span style="display:inline-block;padding:12px 18px 12px 26px;background-color:#f8fafc;border:1px dashed #cbd5e1;border-radius:8px;font-family:'SFMono-Regular',Consolas,'Liberation Mono',Menlo,monospace;font-size:32px;font-weight:700;letter-spacing:0.28em;color:#0f172a;line-height:1.2;">%s</span>
<p style="margin:12px 0 0;font-size:12px;color:#64748b;">%s</p>
</td>
</tr>
%s
</table>
<p style="margin:18px 0 0;font-size:12px;line-height:1.65;color:#64748b;">%s</p>
</td>
</tr>
%s
</table>
</td>
</tr>
</table>
</body>
</html>`,
		langAttr,
		html.EscapeString(labels.badge),
		headerBrandHTML,
		html.EscapeString(labels.badge),
		introHTML,
		html.EscapeString(labels.cardTitle),
		html.EscapeString(code),
		html.EscapeString(validityHint),
		rowsHTML.String(),
		html.EscapeString(labels.securityTip),
		footerHTML,
	)
}
