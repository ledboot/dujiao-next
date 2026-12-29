package format

import (
	"fmt"
	"strings"
	"time"

	"github.com/dujiao-next/internal/constants"
)

func PickMessage(value interface{}, fallback string) string {
	normalized := strings.TrimSpace(fmt.Sprintf("%v", value))
	if normalized == "" || normalized == "<nil>" {
		return fallback
	}
	return normalized
}

func ApplyTestVariables(target map[string]interface{}, defaults map[string]interface{}) {
	if target == nil || len(defaults) == 0 {
		return
	}
	for key, value := range defaults {
		if _, exists := target[key]; exists {
			continue
		}
		target[key] = value
	}
}

func BuildTestVariables(scene, locale string) map[string]interface{} {
	locale = ResolveLocale(locale, constants.LocaleZhCN)
	switch strings.ToLower(strings.TrimSpace(scene)) {
	case constants.NotificationEventWalletRechargeSuccess:
		return map[string]interface{}{
			"customer_label":  localizedNotificationText(locale, "张三 <zhangsan@example.com>", "張三 <zhangsan@example.com>", "Alex Zhang <zhangsan@example.com>"),
			"customer_email":  "zhangsan@example.com",
			"recharge_no":     "RC202603230001",
			"amount":          "100.00",
			"currency":        "USD",
			"payment_channel": "epay/alipay",
		}
	case constants.NotificationEventOrderPaidSuccess:
		nowText := time.Now().In(time.Local).Format("2006-01-02 15:04:05")
		invoiceTypeLabel := BuildOrderInvoiceTypeLabel("general", locale)
		invoiceTitle := localizedNotificationText(locale, "示例科技有限公司", "示例科技有限公司", "Example Tech Ltd.")
		invoiceTaxNo := "91310000MA1FL00000"
		invoiceEmail := "billing@example.com"
		invoiceTaxAmount := "8.97"
		invoiceSummary := strings.Join([]string{
			localizedNotificationText(locale, "开票类型："+invoiceTypeLabel, "開票類型："+invoiceTypeLabel, "Invoice Type: "+invoiceTypeLabel),
			localizedNotificationText(locale, "开票抬头："+invoiceTitle, "開票抬頭："+invoiceTitle, "Invoice Title: "+invoiceTitle),
			localizedNotificationText(locale, "开票税号："+invoiceTaxNo, "開票稅號："+invoiceTaxNo, "Tax ID: "+invoiceTaxNo),
			localizedNotificationText(locale, "发票邮箱："+invoiceEmail, "發票郵箱："+invoiceEmail, "Invoice Email: "+invoiceEmail),
			localizedNotificationText(locale, "开票税额："+invoiceTaxAmount+" CNY", "開票稅額："+invoiceTaxAmount+" CNY", "Invoice Tax: "+invoiceTaxAmount+" CNY"),
		}, "\n")
		return map[string]interface{}{
			"user_id":                   "1001",
			"customer_label":            localizedNotificationText(locale, "张三 <zhangsan@example.com>", "張三 <zhangsan@example.com>", "Alex Zhang <zhangsan@example.com>"),
			"customer_email":            "zhangsan@example.com",
			"order_no":                  "DJ202603230001",
			"upstream_order_no":         "DJ202603230099",
			"procurement_order_id":      "#18",
			"amount":                    "299.00",
			"order_amount":              "299.00",
			"coupon_used":               "true",
			"coupon_discount_amount":    "10.00",
			"coupon_discount_summary":   BuildOrderCouponDiscountSummaryFromRaw("true", "10.00", "CNY", locale),
			"cost_amount":               "240.00",
			"profit_amount":             "+59.00",
			"order_time":                nowText,
			"paid_at":                   nowText,
			"currency":                  "CNY",
			"payment_channel":           "epay/alipay",
			"items_summary":             buildNotificationTestOrderItems(locale),
			"fulfillment_items_summary": buildNotificationTestFulfillmentItems(locale),
			"delivery_summary":          BuildDeliverySummary(locale, OrderItemCounts{Total: 2, Auto: 1, Manual: 1}),
			"invoice_requested":         "true",
			"invoice_type":              invoiceTypeLabel,
			"invoice_title":             invoiceTitle,
			"invoice_tax_no":            invoiceTaxNo,
			"invoice_email":             invoiceEmail,
			"invoice_tax_amount":        invoiceTaxAmount,
			"invoice_summary":           invoiceSummary,
		}
	case constants.NotificationEventManualFulfillmentPending:
		return map[string]interface{}{
			"customer_label":            localizedNotificationText(locale, "张三 <zhangsan@example.com>", "張三 <zhangsan@example.com>", "Alex Zhang <zhangsan@example.com>"),
			"customer_email":            "zhangsan@example.com",
			"order_no":                  "DJ202603230001",
			"order_status":              constants.OrderStatusPaid,
			"fulfillment_items_summary": buildNotificationTestFulfillmentItems(locale),
			"delivery_summary":          BuildDeliverySummary(locale, OrderItemCounts{Total: 2, Auto: 1, Manual: 1}),
		}
	case constants.NotificationEventProcurementFailed:
		return map[string]interface{}{
			"local_order_no":       "DJ202612050001",
			"procurement_order_id": "18",
			"connection_name":      localizedNotificationText(locale, "主力上游货源站", "主力上游貨源站", "Primary Upstream"),
			"items_summary":        localizedNotificationText(locale, "Claude Pro / 美区成品号 x1", "Claude Pro / 美區成品號 x1", "Claude Pro / US Account x1"),
			"order_amount":         "120.00",
			"currency":             "CNY",
			"error":                localizedNotificationText(locale, "上游账户余额不足 (insufficient_balance)", "上游帳戶餘額不足 (insufficient_balance)", "Upstream balance insufficient (insufficient_balance)"),
			"message":              localizedNotificationText(locale, "上游账户余额不足 (insufficient_balance)", "上游帳戶餘額不足 (insufficient_balance)", "Upstream balance insufficient (insufficient_balance)"),
		}
	case constants.NotificationEventProcurementSucceeded:
		nowText := time.Now().In(time.Local).Format("2006-01-02 15:04:05")
		return map[string]interface{}{
			"local_order_no":       "DJ20261210113452398656-01",
			"procurement_order_id": "57",
			"upstream_order_no":    "DJ20261210113759053672",
			"connection_name":      localizedNotificationText(locale, "主力上游货源站", "主力上游貨源站", "Primary Upstream"),
			"items_summary":        localizedNotificationText(locale, "Claude Pro / 美区成品号 x1", "Claude Pro / 美區成品號 x1", "Claude Pro / US Account x1"),
			"order_amount":         "370.00",
			"cost_amount":          "280.00",
			"profit_amount":        "+90.00",
			"currency":             "CNY",
			"order_time":           nowText,
		}
	case constants.NotificationEventProductAutoDeactivated:
		return map[string]interface{}{
			"product_id":        "34",
			"product_title":     "Claude Pro",
			"connection_name":   localizedNotificationText(locale, "主力上游货源站", "主力上游貨源站", "Primary Upstream"),
			"deactivated_scope": localizedNotificationText(locale, "整件商品已自动下架", "整件商品已自動下架", "Entire product auto-deactivated"),
			"reason":            localizedNotificationText(locale, "上游调价导致拿货成本高于本地售价", "上游調價導致拿貨成本高於本地售價", "Upstream cost exceeds local selling price"),
			"sku_summary": localizedNotificationText(
				locale,
				"1. 美区成品号 — 拿货成本 135.00 CNY > 本地售价 120.00 CNY",
				"1. 美區成品號 — 拿貨成本 135.00 CNY > 本地售價 120.00 CNY",
				"1. US Account — Cost 135.00 CNY > Price 120.00 CNY",
			),
			"message": localizedNotificationText(locale, "上游调价导致拿货成本高于本地售价", "上游調價導致拿貨成本高於本地售價", "Upstream cost exceeds local selling price"),
		}
	default:
		return map[string]interface{}{
			"alert_type":             alertTypeLabelByType(locale, constants.NotificationAlertTypeLowStockProducts),
			"alert_type_label":       alertTypeLabelByType(locale, constants.NotificationAlertTypeLowStockProducts),
			"alert_level":            "warning",
			"alert_value":            "2",
			"alert_threshold":        "5",
			"affected_items_count":   "2",
			"affected_product_count": "2",
			"affected_items_summary": buildNotificationTestInventoryItems(locale),
			"message": localizedNotificationText(
				locale,
				"检测到 2 个低库存商品，涉及 2 个具体库存项；本类告警最短 30 分钟发送一次。",
				"偵測到 2 個低庫存商品，涉及 2 個具體庫存項；本類告警最短 30 分鐘發送一次。",
				"Detected 2 low-stock products across 2 inventory items; this alert is sent at most once every 30 minutes.",
			),
		}
	}
}

func buildNotificationTestOrderItems(locale string) string {
	return strings.Join([]string{
		localizedNotificationText(locale, "1. Netflix 年付 / 区域: HK x1 [自动交付]", "1. Netflix 年付 / 區域: HK x1 [自動交付]", "1. Netflix Annual / Region: HK x1 [Auto]"),
		localizedNotificationText(locale, "2. ChatGPT Plus 代充 / 周期: 1个月 x1 [人工交付]", "2. ChatGPT Plus 代充 / 週期: 1個月 x1 [人工交付]", "2. ChatGPT Plus Recharge / Cycle: 1 month x1 [Manual]"),
	}, "\n")
}

func buildNotificationTestFulfillmentItems(locale string) string {
	return localizedNotificationText(
		locale,
		"1. ChatGPT Plus 代充 / 周期: 1个月 x1 [人工交付]",
		"1. ChatGPT Plus 代充 / 週期: 1個月 x1 [人工交付]",
		"1. ChatGPT Plus Recharge / Cycle: 1 month x1 [Manual]",
	)
}

func buildNotificationTestInventoryItems(locale string) string {
	return strings.Join([]string{
		localizedNotificationText(locale, "1. Netflix 年付 / 区域: HK [自动交付] 剩余 1（低库存）", "1. Netflix 年付 / 區域: HK [自動交付] 剩餘 1（低庫存）", "1. Netflix Annual / Region: HK [Auto] | Remaining 1 (Low stock)"),
		localizedNotificationText(locale, "2. ChatGPT Plus 代充 / 周期: 1个月 [人工交付] 剩余 0（缺货）", "2. ChatGPT Plus 代充 / 週期: 1個月 [人工交付] 剩餘 0（缺貨）", "2. ChatGPT Plus Recharge / Cycle: 1 month [Manual] | Remaining 0 (Out of stock)"),
	}, "\n")
}
