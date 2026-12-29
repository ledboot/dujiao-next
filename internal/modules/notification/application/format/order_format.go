package format

import (
	"fmt"
	"strings"

	orderdomain "github.com/dujiao-next/internal/modules/order/domain"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/shared/money"
	"github.com/shopspring/decimal"
)

type OrderItemCounts struct {
	Total    int
	Auto     int
	Manual   int
	Upstream int
}

func BuildOrderItemSummaries(items []orderdomain.OrderItem, locale string) (string, string, OrderItemCounts) {
	counts := OrderItemCounts{Total: len(items)}
	if len(items) == 0 {
		empty := localizedNotificationText(locale, "暂无商品明细", "暫無商品明細", "No item details")
		return empty, empty, counts
	}

	allLines := make([]string, 0, len(items))
	fulfillmentLines := make([]string, 0, len(items))
	for idx, item := range items {
		line := buildNotificationOrderItemLine(idx, item, locale)
		allLines = append(allLines, line)

		switch NormalizeFulfillmentType(item.FulfillmentType) {
		case constants.FulfillmentTypeAuto:
			counts.Auto++
		case constants.FulfillmentTypeUpstream:
			counts.Upstream++
			fulfillmentLines = append(fulfillmentLines, line)
		default:
			counts.Manual++
			fulfillmentLines = append(fulfillmentLines, line)
		}
	}

	if len(fulfillmentLines) == 0 {
		fulfillmentLines = append(fulfillmentLines, localizedNotificationText(locale, "无需人工跟进", "無需人工跟進", "No manual follow-up required"))
	}
	return strings.Join(allLines, "\n"), strings.Join(fulfillmentLines, "\n"), counts
}

func buildNotificationOrderItemLine(index int, item orderdomain.OrderItem, locale string) string {
	title := resolveNotificationLocalizedJSON(item.TitleJSON, locale, constants.LocaleZhCN)
	if title == "" {
		title = localizedNotificationText(locale, "未命名商品", "未命名商品", "Unnamed item")
	}

	skuText := buildNotificationSKUSummary(item.SKUSnapshotJSON, locale)
	fulfillmentLabel := notificationFulfillmentLabel(locale, item.FulfillmentType)
	line := fmt.Sprintf("%d. %s", index+1, title)
	if skuText != "" {
		line += " / " + skuText
	}
	line += fmt.Sprintf(" x%d", item.Quantity)
	if fulfillmentLabel != "" {
		line += " [" + fulfillmentLabel + "]"
	}
	return line
}

func buildNotificationSKUSummary(snapshot jsonmap.JSON, locale string) string {
	if len(snapshot) == 0 {
		return ""
	}
	specText := notificationInterfaceText(snapshot["spec_values"], locale, constants.LocaleZhCN)
	if specText != "" {
		return specText
	}
	code := strings.TrimSpace(fmt.Sprintf("%v", snapshot["sku_code"]))
	if code == "" || code == "<nil>" {
		return ""
	}
	return code
}

func BuildDeliverySummary(locale string, counts OrderItemCounts) string {
	return localizedNotificationText(
		locale,
		fmt.Sprintf("共%d项，自动交付%d项，人工交付%d项，上游交付%d项", counts.Total, counts.Auto, counts.Manual, counts.Upstream),
		fmt.Sprintf("共%d項，自動交付%d項，人工交付%d項，上游交付%d項", counts.Total, counts.Auto, counts.Manual, counts.Upstream),
		fmt.Sprintf("Total %d items, auto %d, manual %d, upstream %d", counts.Total, counts.Auto, counts.Manual, counts.Upstream),
	)
}

func BuildOrderInvoiceTypeLabel(invoiceType, locale string) string {
	switch orderdomain.NormalizeInvoiceType(invoiceType) {
	case orderdomain.InvoiceTypeGeneral:
		return localizedNotificationText(locale, "普票（3%）", "普票（3%）", "General (3%)")
	case orderdomain.InvoiceTypeSpecial:
		return localizedNotificationText(locale, "专票（5%）", "專票（5%）", "Special (5%)")
	default:
		return ""
	}
}

func BuildOrderInvoiceSummary(order *orderdomain.Order, paymentTaxAmount decimal.Decimal, locale string) string {
	if order == nil {
		return ""
	}
	invoiceType := order.ResolvedInvoiceType()
	if invoiceType == orderdomain.InvoiceTypeNone {
		return ""
	}
	typeLabel := BuildOrderInvoiceTypeLabel(invoiceType, locale)
	lines := make([]string, 0, 5)
	lines = append(lines, localizedNotificationText(
		locale,
		"开票类型："+typeLabel,
		"開票類型："+typeLabel,
		"Invoice Type: "+typeLabel,
	))
	if title := strings.TrimSpace(order.InvoiceTitle); title != "" {
		lines = append(lines, localizedNotificationText(
			locale,
			"开票抬头："+title,
			"開票抬頭："+title,
			"Invoice Title: "+title,
		))
	}
	if taxNo := strings.TrimSpace(order.InvoiceTaxNo); taxNo != "" {
		lines = append(lines, localizedNotificationText(
			locale,
			"开票税号："+taxNo,
			"開票稅號："+taxNo,
			"Tax ID: "+taxNo,
		))
	}
	if email := strings.TrimSpace(order.InvoiceEmail); email != "" {
		lines = append(lines, localizedNotificationText(
			locale,
			"发票邮箱："+email,
			"發票郵箱："+email,
			"Invoice Email: "+email,
		))
	}
	totalTax := order.TaxAmount.Decimal
	if paymentTaxAmount.GreaterThan(decimal.Zero) {
		totalTax = totalTax.Add(paymentTaxAmount)
	} else if order.PaymentTaxAmount.Decimal.GreaterThan(decimal.Zero) {
		totalTax = totalTax.Add(order.PaymentTaxAmount.Decimal)
	}
	totalTax = totalTax.Round(2)
	if totalTax.GreaterThan(decimal.Zero) {
		taxText := money.FromDecimal(totalTax).String()
		if currency := strings.ToUpper(strings.TrimSpace(order.Currency)); currency != "" {
			taxText += " " + currency
		}
		lines = append(lines, localizedNotificationText(
			locale,
			"开票税额："+taxText,
			"開票稅額："+taxText,
			"Invoice Tax: "+taxText,
		))
	}
	return strings.Join(lines, "\n")
}

func FormatOrderUserID(variables map[string]interface{}, locale string) string {
	raw := PickMessage(variables["user_id"], "")
	if raw == "" {
		return ""
	}
	if raw == "0" {
		return localizedNotificationText(locale, "游客", "訪客", "Guest")
	}
	return raw
}

func PrependOrderUserIDIfMissing(templateBody, renderedBody, locale string, variables map[string]interface{}) string {
	for _, match := range notificationTemplateVariablePattern.FindAllStringSubmatch(templateBody, -1) {
		if len(match) == 2 && strings.EqualFold(strings.TrimSpace(match[1]), "user_id") {
			return renderedBody
		}
	}
	userID := FormatOrderUserID(variables, locale)
	if userID == "" {
		return renderedBody
	}
	line := localizedNotificationText(
		locale,
		"用户ID："+userID,
		"用戶ID："+userID,
		"User ID: "+userID,
	)
	if strings.TrimSpace(renderedBody) == "" {
		return line
	}
	return line + "\n" + renderedBody
}

func BuildOrderCouponDiscountSummary(couponUsed bool, discountAmount decimal.Decimal, currency, locale string) string {
	if !couponUsed {
		return localizedNotificationText(locale, "否", "否", "No")
	}
	amt := discountAmount.Round(2)
	amountText := money.FromDecimal(amt).String()
	if curr := strings.ToUpper(strings.TrimSpace(currency)); curr != "" {
		amountText += " " + curr
	}
	if amt.GreaterThan(decimal.Zero) {
		amountText = "-" + amountText
	}
	return localizedNotificationText(locale, "是（"+amountText+"）", "是（"+amountText+"）", "Yes ("+amountText+")")
}

func BuildOrderCouponDiscountSummaryFromRaw(couponUsedRaw, discountAmountRaw, currency, locale string) string {
	usedText := strings.ToLower(strings.TrimSpace(couponUsedRaw))
	amountText := strings.TrimSpace(discountAmountRaw)
	if usedText == "" && amountText == "" {
		return ""
	}
	amt := decimal.Zero
	if amountText != "" {
		if parsed, err := decimal.NewFromString(amountText); err == nil {
			amt = parsed.Round(2)
		}
	}
	used := usedText == "true" || amt.GreaterThan(decimal.Zero)
	return BuildOrderCouponDiscountSummary(used, amt, currency, locale)
}

func InsertOrderCouponDiscountIfMissing(templateBody, renderedBody, locale string, variables map[string]interface{}) string {
	for _, match := range notificationTemplateVariablePattern.FindAllStringSubmatch(templateBody, -1) {
		if len(match) == 2 && strings.HasPrefix(strings.ToLower(strings.TrimSpace(match[1])), "coupon_") {
			return renderedBody
		}
	}
	summary := PickMessage(variables["coupon_discount_summary"], "")
	if summary == "" {
		return renderedBody
	}
	line := localizedNotificationText(locale, "优惠券抵扣："+summary, "優惠券折抵："+summary, "Coupon Discount: "+summary)
	if strings.TrimSpace(renderedBody) == "" {
		return line
	}
	lines := strings.Split(renderedBody, "\n")
	insertIdx := -1
	for i, rawLine := range lines {
		trimmed := strings.TrimSpace(rawLine)
		if strings.HasPrefix(trimmed, "订单金额：") || strings.HasPrefix(trimmed, "訂單金額：") || strings.HasPrefix(trimmed, "Amount:") {
			insertIdx = i + 1
			break
		}
	}
	if insertIdx < 0 {
		return renderedBody + "\n" + line
	}
	out := make([]string, 0, len(lines)+1)
	out = append(out, lines[:insertIdx]...)
	out = append(out, line)
	out = append(out, lines[insertIdx:]...)
	return strings.Join(out, "\n")
}

func AppendInvoiceSummaryIfMissing(templateBody, renderedBody string, variables map[string]interface{}) string {
	summary := PickMessage(variables["invoice_summary"], "")
	if summary == "" {
		return renderedBody
	}
	for _, match := range notificationTemplateVariablePattern.FindAllStringSubmatch(templateBody, -1) {
		if len(match) == 2 && strings.HasPrefix(strings.ToLower(strings.TrimSpace(match[1])), "invoice_") {
			return renderedBody
		}
	}
	if strings.TrimSpace(renderedBody) == "" {
		return summary
	}
	return renderedBody + "\n" + summary
}

func notificationFulfillmentLabel(locale, fulfillmentType string) string {
	switch NormalizeFulfillmentType(fulfillmentType) {
	case constants.FulfillmentTypeAuto:
		return localizedNotificationText(locale, "自动交付", "自動交付", "Auto")
	case constants.FulfillmentTypeUpstream:
		return localizedNotificationText(locale, "上游交付", "上游交付", "Upstream")
	default:
		return localizedNotificationText(locale, "人工交付", "人工交付", "Manual")
	}
}

func NormalizeFulfillmentType(fulfillmentType string) string {
	switch strings.ToLower(strings.TrimSpace(fulfillmentType)) {
	case constants.FulfillmentTypeAuto:
		return constants.FulfillmentTypeAuto
	case constants.FulfillmentTypeUpstream:
		return constants.FulfillmentTypeUpstream
	default:
		return constants.FulfillmentTypeManual
	}
}

func notificationInterfaceText(value interface{}, locale, defaultLocale string) string {
	switch typed := value.(type) {
	case jsonmap.JSON:
		return resolveNotificationLocalizedJSON(typed, locale, defaultLocale)
	case map[string]interface{}:
		return resolveNotificationLocalizedJSON(jsonmap.JSON(typed), locale, defaultLocale)
	case nil:
		return ""
	default:
		text := strings.TrimSpace(fmt.Sprintf("%v", typed))
		if text == "<nil>" {
			return ""
		}
		return text
	}
}

func resolveNotificationLocalizedJSON(value jsonmap.JSON, locale, defaultLocale string) string {
	if len(value) == 0 {
		return ""
	}
	if text := strings.TrimSpace(fmt.Sprintf("%v", value[locale])); text != "" && text != "<nil>" {
		return text
	}
	if text := strings.TrimSpace(fmt.Sprintf("%v", value[defaultLocale])); text != "" && text != "<nil>" {
		return text
	}
	for _, item := range value {
		if text := strings.TrimSpace(fmt.Sprintf("%v", item)); text != "" && text != "<nil>" {
			return text
		}
	}
	return ""
}

func localizedNotificationText(locale, zhCN, zhTW, enUS string) string {
	switch normalizeNotificationLocale(locale) {
	case constants.LocaleZhTW:
		return zhTW
	case constants.LocaleEnUS:
		return enUS
	default:
		return zhCN
	}
}
