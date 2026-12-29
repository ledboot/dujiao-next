package format

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/dujiao-next/internal/constants"
	settingsmessaging "github.com/dujiao-next/internal/modules/settings/schema/messaging"
	"github.com/dujiao-next/internal/queue"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

var notificationTemplateVariablePattern = regexp.MustCompile(`\{\{\s*([a-zA-Z0-9_]+)\s*\}\}`)

func BuildTemplateVariables(payload queue.NotificationDispatchPayload) map[string]interface{} {
	return BuildTemplateVariablesForLocale(payload, payload.Locale)
}

func BuildTemplateVariablesForLocale(payload queue.NotificationDispatchPayload, locale string) map[string]interface{} {
	locale = ResolveLocale(locale, constants.LocaleZhCN)
	data := CloneVariables(payload.Data)
	if data == nil {
		data = map[string]interface{}{}
	}
	eventType := strings.ToLower(strings.TrimSpace(payload.EventType))
	data["event_type"] = eventType
	data["biz_type"] = strings.TrimSpace(payload.BizType)
	data["biz_id"] = fmt.Sprintf("%d", payload.BizID)
	data["occurred_at"] = time.Now().Format("2006-01-02 15:04:05")

	switch eventType {
	case constants.NotificationEventOrderPaidSuccess:
		enrichOrderPaidVariables(data, locale)
	case constants.NotificationEventProcurementFailed:
		enrichProcurementFailedVariables(data, locale)
	case constants.NotificationEventProcurementSucceeded:
		enrichProcurementSucceededVariables(data, locale)
	case constants.NotificationEventProductAutoDeactivated:
		enrichProductDeactivatedVariables(data, locale)
	}
	return data
}

func enrichOrderPaidVariables(data map[string]interface{}, locale string) {
	if toString(data["user_id"]) == "0" {
		data["user_id"] = localizedNotificationText(locale, "游客", "訪客", "Guest")
	}
	if toString(data["coupon_discount_summary"]) == "" {
		if summary := BuildOrderCouponDiscountSummaryFromRaw(
			toString(data["coupon_used"]),
			toString(data["coupon_discount_amount"]),
			toString(data["currency"]),
			locale,
		); summary != "" {
			data["coupon_discount_summary"] = summary
		}
	}
}

func RenderTemplate(tmpl string, variables map[string]interface{}) string {
	tmpl = strings.TrimSpace(strings.ReplaceAll(tmpl, "\r\n", "\n"))
	if tmpl == "" {
		return ""
	}
	rawLines := strings.Split(tmpl, "\n")
	renderedLines := make([]string, 0, len(rawLines))
	for _, rawLine := range rawLines {
		renderedLine := notificationTemplateVariablePattern.ReplaceAllStringFunc(rawLine, func(matched string) string {
			submatch := notificationTemplateVariablePattern.FindStringSubmatch(matched)
			if len(submatch) != 2 {
				return matched
			}
			value, ok := variables[strings.TrimSpace(submatch[1])]
			if !ok || value == nil {
				return ""
			}
			return strings.TrimSpace(fmt.Sprintf("%v", value))
		})
		if shouldOmitEmptyRenderedTemplateLine(rawLine, renderedLine) {
			continue
		}
		renderedLines = append(renderedLines, renderedLine)
	}
	return strings.TrimSpace(strings.Join(renderedLines, "\n"))
}

func shouldOmitEmptyRenderedTemplateLine(rawLine, renderedLine string) bool {
	if !notificationTemplateVariablePattern.MatchString(rawLine) {
		return false
	}
	if strings.TrimSpace(renderedLine) == "" {
		return true
	}
	rawVal, hasColon := extractTemplateLineValueAfterColon(rawLine)
	if !hasColon || !notificationTemplateVariablePattern.MatchString(rawVal) {
		return false
	}
	renderedVal, ok := extractTemplateLineValueAfterColon(renderedLine)
	return ok && strings.TrimSpace(renderedVal) == ""
}

func extractTemplateLineValueAfterColon(line string) (string, bool) {
	trimmed := strings.TrimSpace(line)
	if idx := strings.Index(trimmed, "："); idx > 0 {
		return trimmed[idx+len("："):], true
	}
	if idx := strings.IndexByte(trimmed, ':'); idx > 0 {
		return trimmed[idx+1:], true
	}
	return "", false
}

func ResolveLocale(locale, fallback string) string {
	locale = strings.TrimSpace(locale)
	if locale == "" {
		locale = strings.TrimSpace(fallback)
	}
	return normalizeNotificationLocale(locale)
}

func ComposePlainTextMessage(title, body string) string {
	title = strings.TrimSpace(title)
	body = strings.TrimSpace(body)
	if title == "" {
		return body
	}
	if body == "" {
		return title
	}
	return title + "\n\n" + body
}

func enrichProcurementFailedVariables(data map[string]interface{}, locale string) {
	if toString(data["connection_name"]) == "" {
		if connID := toString(data["connection_id"]); connID != "" && connID != "0" {
			data["connection_name"] = "#" + connID
		} else {
			data["connection_name"] = "-"
		}
	}
	if toString(data["items_summary"]) == "" {
		data["items_summary"] = buildProcurementItemsSummaryFromRaw(data["items_raw"], locale)
	}
	rawErr := toString(data["error_raw"])
	if rawErr == "" {
		rawErr = toString(data["error"])
	}
	data["error"] = localizeProcurementErrorMessage(rawErr, locale)
	if toString(data["message"]) == "" {
		data["message"] = toString(data["error"])
	}
}

func enrichProcurementSucceededVariables(data map[string]interface{}, locale string) {
	if toString(data["connection_name"]) == "" {
		if connID := toString(data["connection_id"]); connID != "" && connID != "0" {
			data["connection_name"] = "#" + connID
		} else {
			data["connection_name"] = "-"
		}
	}
	if toString(data["items_summary"]) == "" {
		data["items_summary"] = buildProcurementItemsSummaryFromRaw(data["items_raw"], locale)
	}
	if toString(data["order_time"]) == "" {
		data["order_time"] = toString(data["occurred_at"])
	}
}

func buildProcurementItemsSummaryFromRaw(raw interface{}, locale string) string {
	empty := localizedNotificationText(locale, "暂无商品明细", "暫無商品明細", "No item details")
	items, ok := toMapSlice(raw)
	if !ok || len(items) == 0 {
		return empty
	}
	lines := make([]string, 0, len(items))
	for i, item := range items {
		title := notificationInterfaceText(item["title_json"], locale, constants.LocaleZhCN)
		if title == "" {
			title = localizedNotificationText(locale, "未命名商品", "未命名商品", "Unnamed item")
		}
		skuText := buildNotificationSKUSummary(toJSONMap(item["sku_snapshot_json"]), locale)
		qty := toString(item["quantity"])
		if qty == "" || qty == "0" {
			qty = "1"
		}
		line := title
		if len(items) > 1 {
			line = fmt.Sprintf("%d. %s", i+1, title)
		}
		if skuText != "" {
			line += " / " + skuText
		}
		line += " x" + qty
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func localizeProcurementErrorMessage(raw, locale string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return localizedNotificationText(locale, "未知错误", "未知錯誤", "Unknown error")
	}
	lower := strings.ToLower(trimmed)
	type hint struct{ zhCN, zhTW, enUS string }
	known := map[string]hint{
		"insufficient_balance": {"上游账户余额不足", "上游帳戶餘額不足", "Upstream balance insufficient"},
		"product_out_of_stock": {"上游商品缺货", "上游商品缺貨", "Upstream product out of stock"},
		"product_unavailable":  {"上游商品已下架或不可用", "上游商品已下架或不可用", "Upstream product unavailable"},
		"sku_unavailable":      {"上游规格已下架或不可用", "上游規格已下架或不可用", "Upstream SKU unavailable"},
		"payment_failed":       {"上游扣款支付失败", "上游扣款支付失敗", "Upstream payment failed"},
		"unauthorized":         {"上游认证失败（请检查 API 密钥）", "上游認證失敗（請檢查 API 金鑰）", "Upstream authentication failed"},
		"forbidden":            {"上游权限不足", "上游權限不足", "Upstream permission denied"},
		"upstream canceled order": {
			"上游已取消该采购订单",
			"上游已取消該採購訂單",
			"Upstream canceled the procurement order",
		},
	}
	if matched, ok := known[lower]; ok {
		label := localizedNotificationText(locale, matched.zhCN, matched.zhTW, matched.enUS)
		if strings.EqualFold(label, trimmed) {
			return trimmed
		}
		return fmt.Sprintf("%s (%s)", label, trimmed)
	}
	return trimmed
}

func enrichProductDeactivatedVariables(data map[string]interface{}, locale string) {
	if toString(data["product_title"]) == "" {
		title := notificationInterfaceText(data["product_title_json"], locale, constants.LocaleZhCN)
		if title == "" {
			title = localizedNotificationText(locale, "未命名商品", "未命名商品", "Unnamed product")
		}
		data["product_title"] = title
	}
	if toString(data["connection_name"]) == "" {
		if connID := toString(data["connection_id"]); connID != "" && connID != "0" {
			data["connection_name"] = "#" + connID
		} else {
			data["connection_name"] = "-"
		}
	}
	if toString(data["deactivated_scope"]) == "" {
		if strings.EqualFold(toString(data["product_deactivated"]), "true") {
			data["deactivated_scope"] = localizedNotificationText(locale, "整件商品已自动下架", "整件商品已自動下架", "Entire product auto-deactivated")
		} else {
			data["deactivated_scope"] = localizedNotificationText(locale, "部分规格已自动下架（商品仍有其他在售规格）", "部分規格已自動下架（商品仍有其他在售規格）", "Specific SKU(s) auto-deactivated")
		}
	}
	if toString(data["reason"]) == "" {
		data["reason"] = localizeDeactivationReason(toString(data["reason_code"]), locale)
	}
	if toString(data["sku_summary"]) == "" {
		data["sku_summary"] = buildDeactivatedSKUSummary(data["sku_items"], toString(data["currency"]), locale)
	}
	if toString(data["message"]) == "" {
		data["message"] = toString(data["reason"])
	}
}

func localizeDeactivationReason(code, locale string) string {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "upstream_deleted":
		return localizedNotificationText(locale, "上游商品已删除", "上游商品已刪除", "Upstream product deleted")
	case "upstream_inactive":
		return localizedNotificationText(locale, "上游商品已下架", "上游商品已下架", "Upstream product deactivated")
	case "cost_exceeds_price":
		return localizedNotificationText(locale, "上游调价导致拿货成本高于本地售价", "上游調價導致拿貨成本高於本地售價", "Upstream cost exceeds local selling price")
	case "upstream_sku_unavailable":
		return localizedNotificationText(locale, "上游规格已下架或删除", "上游規格已下架或刪除", "Upstream SKU deactivated or removed")
	case "mixed":
		return localizedNotificationText(locale, "上游规格下架及拿货成本高于本地售价", "上游規格下架及拿貨成本高於本地售價", "Upstream SKU unavailable and cost exceeds selling price")
	default:
		if trimmed := strings.TrimSpace(code); trimmed != "" {
			return trimmed
		}
		return localizedNotificationText(locale, "上游状态变更触发自动下架", "上游狀態變更觸發自動下架", "Auto-deactivated due to upstream change")
	}
}

func buildDeactivatedSKUSummary(raw interface{}, currency, locale string) string {
	items, ok := toMapSlice(raw)
	if !ok || len(items) == 0 {
		return localizedNotificationText(locale, "全部关联规格已停用", "全部關聯規格已停用", "All mapped SKUs deactivated")
	}
	currencySuffix := ""
	if trimmed := strings.TrimSpace(currency); trimmed != "" {
		currencySuffix = " " + trimmed
	}
	lines := make([]string, 0, len(items))
	for i, item := range items {
		label := notificationInterfaceText(item["spec_values_json"], locale, constants.LocaleZhCN)
		if label == "" {
			label = toString(item["sku_code"])
		}
		if label == "" {
			if skuID := toString(item["sku_id"]); skuID != "" {
				label = "SKU #" + skuID
			} else {
				label = "SKU"
			}
		}
		cost := toString(item["local_cost"])
		price := toString(item["local_price"])
		reasonCode := toString(item["reason_code"])
		detail := localizeDeactivationReason(reasonCode, locale)
		if cost != "" && price != "" && strings.EqualFold(reasonCode, "cost_exceeds_price") {
			detail = localizedNotificationText(
				locale,
				fmt.Sprintf("拿货成本 %s%s > 本地售价 %s%s", cost, currencySuffix, price, currencySuffix),
				fmt.Sprintf("拿貨成本 %s%s > 本地售價 %s%s", cost, currencySuffix, price, currencySuffix),
				fmt.Sprintf("Cost %s%s > Price %s%s", cost, currencySuffix, price, currencySuffix),
			)
		}
		lines = append(lines, fmt.Sprintf("%d. %s — %s", i+1, label, detail))
	}
	return strings.Join(lines, "\n")
}

func toMapSlice(raw interface{}) ([]map[string]interface{}, bool) {
	switch typed := raw.(type) {
	case []map[string]interface{}:
		return typed, true
	case []jsonmap.JSON:
		result := make([]map[string]interface{}, 0, len(typed))
		for _, item := range typed {
			result = append(result, map[string]interface{}(item))
		}
		return result, true
	case []interface{}:
		result := make([]map[string]interface{}, 0, len(typed))
		for _, item := range typed {
			if m := toJSONMap(item); len(m) > 0 {
				result = append(result, map[string]interface{}(m))
			}
		}
		return result, len(result) > 0
	default:
		return nil, false
	}
}

func toJSONMap(raw interface{}) jsonmap.JSON {
	switch typed := raw.(type) {
	case jsonmap.JSON:
		return typed
	case map[string]interface{}:
		return jsonmap.JSON(typed)
	default:
		return nil
	}
}

func JSONToMap(data jsonmap.JSON) map[string]interface{} {
	if data == nil {
		return map[string]interface{}{}
	}
	result := make(map[string]interface{}, len(data))
	for key, value := range data {
		result[key] = value
	}
	return result
}

func CloneVariables(data map[string]interface{}) map[string]interface{} {
	if len(data) == 0 {
		return map[string]interface{}{}
	}
	result := make(map[string]interface{}, len(data))
	for key, value := range data {
		result[key] = value
	}
	return result
}

func normalizeNotificationLocale(locale string) string {
	return settingsmessaging.NormalizeNotificationLocale(locale)
}

func normalizeNotificationInventoryAlertInterval(seconds int) int {
	return settingsmessaging.NormalizeNotificationInventoryAlertInterval(seconds)
}

func normalizeNotificationPaymentOrderAlertInterval(seconds int) int {
	return settingsmessaging.NormalizeNotificationPaymentOrderAlertInterval(seconds)
}
