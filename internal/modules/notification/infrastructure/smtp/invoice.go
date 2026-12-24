package smtp

import (
	"fmt"
	"html"
	"net/url"
	"strings"

	"github.com/dujiao-next/internal/i18n"
	notificationcontract "github.com/dujiao-next/internal/modules/notification/contract"
	settingsmessaging "github.com/dujiao-next/internal/modules/settings/schema/messaging"
)

// SendInvoiceEmail 发送带附件的电子发票邮件（HTML 卡片 + 纯文本回退）。
func (s *Service) SendInvoiceEmail(
	toEmail string,
	input notificationcontract.InvoiceEmailInput,
	locale string,
	tmplSetting *settingsmessaging.OrderEmailTemplateSetting,
) error {
	effectiveTmpl := settingsmessaging.DefaultOrderEmailTemplateSetting()
	if tmplSetting != nil {
		effectiveTmpl = *tmplSetting
	}
	subject, textBody, htmlBody := buildInvoiceEmailContent(input, locale, effectiveTmpl)

	var attachments []notificationcontract.EmailAttachment
	if len(input.Attachment.Content) > 0 {
		attachments = append(attachments, input.Attachment)
	}
	return s.sendEmail(outgoingEmail{
		To:          toEmail,
		Subject:     subject,
		TextBody:    textBody,
		HTMLBody:    htmlBody,
		Attachments: attachments,
		Brand:       input.MailBrand,
	})
}

type invoiceEmailLabels struct {
	badge          string
	summaryTitle   string
	orderNo        string
	invoiceType    string
	invoiceTitle   string
	taxNo          string
	orderAmount    string
	remark         string
	attachmentHead string
	footerVisit    string
}

func resolveInvoiceEmailLabels(locale string) invoiceEmailLabels {
	switch locale {
	case i18n.LocaleTW:
		return invoiceEmailLabels{
			badge:          "電子發票通知",
			summaryTitle:   "訂單與開票資訊",
			orderNo:        "訂單編號",
			invoiceType:    "發票類型",
			invoiceTitle:   "發票抬頭",
			taxNo:          "統一編號 / 稅號",
			orderAmount:    "訂單實付金額",
			remark:         "備註",
			attachmentHead: "電子發票附件",
			footerVisit:    "前往站點",
		}
	case i18n.LocaleEN:
		return invoiceEmailLabels{
			badge:          "Electronic Invoice",
			summaryTitle:   "Order & Invoice Details",
			orderNo:        "Order No",
			invoiceType:    "Invoice Type",
			invoiceTitle:   "Invoice Title",
			taxNo:          "Tax ID",
			orderAmount:    "Amount Paid",
			remark:         "Remark",
			attachmentHead: "Invoice Attachment",
			footerVisit:    "Visit site",
		}
	default:
		return invoiceEmailLabels{
			badge:          "电子发票通知",
			summaryTitle:   "订单与开票信息",
			orderNo:        "订单编号",
			invoiceType:    "发票类型",
			invoiceTitle:   "开票抬头",
			taxNo:          "纳税人识别号",
			orderAmount:    "订单实付金额",
			remark:         "备注",
			attachmentHead: "电子发票附件",
			footerVisit:    "访问站点",
		}
	}
}

func resolveInvoiceTypeLabel(invoiceType, locale string) string {
	switch strings.ToLower(strings.TrimSpace(invoiceType)) {
	case "special":
		switch locale {
		case i18n.LocaleTW:
			return "增值稅專用發票"
		case i18n.LocaleEN:
			return "Special VAT Invoice"
		default:
			return "增值税专用发票"
		}
	case "general":
		switch locale {
		case i18n.LocaleTW:
			return "電子普通發票"
		case i18n.LocaleEN:
			return "General Electronic Invoice"
		default:
			return "电子普通发票"
		}
	default:
		switch locale {
		case i18n.LocaleTW:
			return "電子發票"
		case i18n.LocaleEN:
			return "Electronic Invoice"
		default:
			return "电子发票"
		}
	}
}

func sanitizeSiteURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || strings.TrimSpace(parsed.Host) == "" {
		return ""
	}
	return trimmed
}

func sanitizeSiteAssetURL(rawAsset, siteURL string) string {
	trimmed := strings.TrimSpace(rawAsset)
	if trimmed == "" || strings.HasPrefix(trimmed, "//") {
		return ""
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return ""
	}
	if parsed.Scheme != "" {
		if (parsed.Scheme != "http" && parsed.Scheme != "https") || strings.TrimSpace(parsed.Host) == "" {
			return ""
		}
		return trimmed
	}
	if !strings.HasPrefix(trimmed, "/") {
		return ""
	}
	baseRaw := strings.TrimRight(sanitizeSiteURL(siteURL), "/")
	if baseRaw == "" {
		return ""
	}
	base, err := url.Parse(baseRaw)
	if err != nil {
		return ""
	}
	return base.ResolveReference(parsed).String()
}

func formatAmountWithCurrency(amount, currency string) string {
	amount = strings.TrimSpace(amount)
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if currency == "" {
		return amount
	}
	return amount + " " + currency
}

type invoiceDetailRow struct {
	label     string
	value     string
	monospace bool
}

func buildInvoiceEmailContent(
	input notificationcontract.InvoiceEmailInput,
	locale string,
	tmplSetting settingsmessaging.OrderEmailTemplateSetting,
) (subject, textBody, htmlBody string) {
	normalized := normalizeLocale(locale)
	labels := resolveInvoiceEmailLabels(normalized)
	defaults := settingsmessaging.DefaultOrderEmailTemplateSetting()

	sceneTmpl := tmplSetting.Templates.InvoiceSent
	localeTmpl := settingsmessaging.ResolveOrderEmailLocaleTemplate(sceneTmpl, normalized)
	defaultLocaleTmpl := settingsmessaging.ResolveOrderEmailLocaleTemplate(defaults.Templates.InvoiceSent, normalized)
	if strings.TrimSpace(localeTmpl.Subject) == "" {
		localeTmpl.Subject = defaultLocaleTmpl.Subject
	}
	if strings.TrimSpace(localeTmpl.Body) == "" {
		localeTmpl.Body = defaultLocaleTmpl.Body
	}

	invoiceTypeLabel := resolveInvoiceTypeLabel(input.InvoiceType, normalized)
	currency := strings.ToUpper(strings.TrimSpace(input.Currency))
	attachmentName := sanitizeMIMEFilename(input.Attachment.Filename)
	if len(input.Attachment.Content) == 0 && strings.TrimSpace(input.Attachment.Filename) == "" {
		attachmentName = ""
	}
	siteName := strings.TrimSpace(input.SiteName)
	siteURL := sanitizeSiteURL(input.SiteURL)
	rawLogo := strings.TrimSpace(input.SiteLogo)
	if rawLogo == "" {
		rawLogo = strings.TrimSpace(input.MailBrand.SiteLogo)
	}
	siteLogo := sanitizeSiteAssetURL(rawLogo, siteURL)
	remark := strings.TrimSpace(input.Remark)
	invoiceTitle := strings.TrimSpace(input.InvoiceTitle)
	invoiceTaxNo := strings.TrimSpace(input.InvoiceTaxNo)
	invoiceEmail := strings.TrimSpace(input.InvoiceEmail)

	variables := map[string]interface{}{
		"order_no":        strings.TrimSpace(input.OrderNo),
		"invoice_type":    invoiceTypeLabel,
		"invoice_title":   invoiceTitle,
		"invoice_tax_no":  invoiceTaxNo,
		"invoice_email":   invoiceEmail,
		"amount":          input.OrderAmount.String(),
		"tax_amount":      input.TaxAmount.String(),
		"currency":        currency,
		"attachment_name": attachmentName,
		"remark":          remark,
		"site_name":       siteName,
		"site_url":        siteURL,
	}

	subject = renderTemplate(localeTmpl.Subject, variables)
	if subject == "" {
		subject = renderTemplate(defaultLocaleTmpl.Subject, variables)
	}
	renderedBody := renderTemplate(localeTmpl.Body, variables)
	if renderedBody == "" {
		renderedBody = renderTemplate(defaultLocaleTmpl.Body, variables)
	}

	rows := make([]invoiceDetailRow, 0, 7)
	rows = append(rows, invoiceDetailRow{label: labels.orderNo, value: strings.TrimSpace(input.OrderNo), monospace: true})
	rows = append(rows, invoiceDetailRow{label: labels.invoiceType, value: invoiceTypeLabel})
	if invoiceTitle != "" {
		rows = append(rows, invoiceDetailRow{label: labels.invoiceTitle, value: invoiceTitle})
	}
	if invoiceTaxNo != "" {
		rows = append(rows, invoiceDetailRow{label: labels.taxNo, value: invoiceTaxNo, monospace: true})
	}
	rows = append(rows, invoiceDetailRow{label: labels.orderAmount, value: formatAmountWithCurrency(input.OrderAmount.String(), currency), monospace: true})
	if remark != "" {
		rows = append(rows, invoiceDetailRow{label: labels.remark, value: remark})
	}

	// 纯文本回退：保留模板正文，并补齐未在正文中引用的结构化详情与附件信息。
	var textBuf strings.Builder
	textBuf.WriteString(renderedBody)
	var extraLines []string
	appendIfMissing := func(token, line string) {
		if !strings.Contains(localeTmpl.Body, token) && strings.TrimSpace(line) != "" {
			extraLines = append(extraLines, line)
		}
	}
	appendIfMissing("{{order_no}}", fmt.Sprintf("%s：%s", labels.orderNo, strings.TrimSpace(input.OrderNo)))
	appendIfMissing("{{invoice_type}}", fmt.Sprintf("%s：%s", labels.invoiceType, invoiceTypeLabel))
	if invoiceTitle != "" {
		appendIfMissing("{{invoice_title}}", fmt.Sprintf("%s：%s", labels.invoiceTitle, invoiceTitle))
	}
	if invoiceTaxNo != "" {
		appendIfMissing("{{invoice_tax_no}}", fmt.Sprintf("%s：%s", labels.taxNo, invoiceTaxNo))
	}
	appendIfMissing("{{amount}}", fmt.Sprintf("%s：%s", labels.orderAmount, formatAmountWithCurrency(input.OrderAmount.String(), currency)))
	if remark != "" {
		appendIfMissing("{{remark}}", fmt.Sprintf("%s：%s", labels.remark, remark))
	}
	if attachmentName != "" {
		appendIfMissing("{{attachment_name}}", fmt.Sprintf("%s：%s", labels.attachmentHead, attachmentName))
	}
	if len(extraLines) > 0 {
		textBuf.WriteString("\n\n")
		textBuf.WriteString(labels.summaryTitle)
		textBuf.WriteString("\n")
		textBuf.WriteString(strings.Join(extraLines, "\n"))
	}
	if siteName != "" || siteURL != "" {
		if !strings.Contains(localeTmpl.Body, "{{site_name}}") && !strings.Contains(localeTmpl.Body, "{{site_url}}") {
			textBuf.WriteString("\n\n")
			if siteName != "" {
				textBuf.WriteString(siteName)
			}
			if siteURL != "" {
				if siteName != "" {
					textBuf.WriteString(" - ")
				}
				textBuf.WriteString(siteURL)
			}
		}
	}
	textBody = textBuf.String()

	htmlBody = buildInvoiceHTMLCard(normalized, labels, siteName, siteURL, siteLogo, renderedBody, rows)
	return subject, textBody, htmlBody
}

func buildInvoiceHTMLCard(
	locale string,
	labels invoiceEmailLabels,
	siteName string,
	siteURL string,
	siteLogo string,
	renderedBody string,
	rows []invoiceDetailRow,
) string {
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

	escapedParagraphs := buildHTMLParagraphs(renderedBody)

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
%s
<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="margin-top:20px;background-color:#f8fafc;border:1px solid #e2e8f0;border-radius:8px;overflow:hidden;">
<tr>
<td colspan="2" style="padding:10px 14px;background-color:#f1f5f9;border-bottom:1px solid #e2e8f0;font-size:12px;font-weight:600;color:#334155;letter-spacing:0.02em;">%s</td>
</tr>
%s
</table>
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
		escapedParagraphs,
		html.EscapeString(labels.summaryTitle),
		rowsHTML.String(),
		footerHTML,
	)
}

func buildHTMLParagraphs(text string) string {
	normalized := strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	normalized = strings.TrimSpace(normalized)
	if normalized == "" {
		return ""
	}
	blocks := strings.Split(normalized, "\n\n")
	var out strings.Builder
	for i, block := range blocks {
		block = strings.TrimSpace(block)
		if block == "" {
			continue
		}
		marginBottom := "12px"
		if i == len(blocks)-1 {
			marginBottom = "0"
		}
		escaped := html.EscapeString(block)
		escaped = strings.ReplaceAll(escaped, "\n", "<br>")
		out.WriteString(fmt.Sprintf(
			`<p style="margin:0 0 %s;font-size:14px;line-height:1.7;color:#334155;">%s</p>`,
			marginBottom,
			escaped,
		))
	}
	return out.String()
}
