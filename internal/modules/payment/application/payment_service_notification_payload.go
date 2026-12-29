package application

import (
	"fmt"
	"strings"
	"time"

	paymentdomain "github.com/dujiao-next/internal/modules/payment/domain"

	orderapp "github.com/dujiao-next/internal/modules/order/application"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"

	walletdomain "github.com/dujiao-next/internal/modules/wallet/domain"

	"github.com/dujiao-next/internal/constants"
	notificationformat "github.com/dujiao-next/internal/modules/notification/application/format"
	settingsmessaging "github.com/dujiao-next/internal/modules/settings/schema/messaging"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/shared/money"

	"github.com/shopspring/decimal"
)

func (s *PaymentService) buildOrderNotificationPayload(order *orderdomain.Order, payment *paymentdomain.Payment) jsonmap.JSON {
	locale := s.notificationTemplateLocale()
	customerEmail, customerLabel, customerType := s.resolveNotificationCustomer(order)
	// 父订单拆单时商品项可能只存在于子订单，通知变量需先补齐聚合商品明细。
	orderapp.FillOrderItemsFromChildren(order)
	itemsSummary, fulfillmentItemsSummary, counts := notificationformat.BuildOrderItemSummaries(order.Items, locale)
	providerType, channelType, paymentChannel := notificationPaymentChannel(order, payment)

	totalCost := decimal.Zero
	totalItemRevenue := decimal.Zero
	for _, item := range order.Items {
		qty := item.Quantity
		if qty <= 0 {
			qty = 1
		}
		totalCost = totalCost.Add(item.CostPrice.Decimal.Mul(decimal.NewFromInt(int64(qty))))
		totalItemRevenue = totalItemRevenue.Add(item.TotalPrice.Decimal.Sub(item.CouponDiscount.Decimal))
	}
	totalCost = totalCost.Round(2)
	revenueBasis := order.TotalAmount.Decimal.Sub(order.TaxAmount.Decimal).Round(2)
	if len(order.Items) > 0 && (!totalItemRevenue.IsZero() || order.TotalAmount.Decimal.IsZero()) {
		revenueBasis = totalItemRevenue.Round(2)
	}
	profit := revenueBasis.Sub(totalCost).Round(2)
	costAmount := money.FromDecimal(totalCost).String()
	profitAmount := money.FromDecimal(profit).String()
	if profit.GreaterThan(decimal.Zero) {
		profitAmount = "+" + profitAmount
	}

	const timeLayout = "2006-01-02 15:04:05"
	nowFormatted := time.Now().In(time.Local).Format(timeLayout)
	orderTime := nowFormatted
	if !order.CreatedAt.IsZero() {
		orderTime = order.CreatedAt.In(time.Local).Format(timeLayout)
	} else if order.PaidAt != nil && !order.PaidAt.IsZero() {
		orderTime = order.PaidAt.In(time.Local).Format(timeLayout)
	}
	paidTime := orderTime
	if order.PaidAt != nil && !order.PaidAt.IsZero() {
		paidTime = order.PaidAt.In(time.Local).Format(timeLayout)
	}

	localOrderIDParts := make([]string, 0, 1+len(order.Children))
	if order.ID > 0 {
		localOrderIDParts = append(localOrderIDParts, fmt.Sprintf("%d", order.ID))
	}
	expectedProcurementCount := 0
	if len(order.Children) > 0 {
		for _, child := range order.Children {
			if child.ID > 0 {
				localOrderIDParts = append(localOrderIDParts, fmt.Sprintf("%d", child.ID))
			}
			for _, item := range child.Items {
				if notificationformat.NormalizeFulfillmentType(item.FulfillmentType) == constants.FulfillmentTypeUpstream {
					expectedProcurementCount++
					break
				}
			}
		}
	} else if counts.Upstream > 0 {
		expectedProcurementCount = 1
	}

	paidAmount := order.TotalAmount.Decimal.Add(order.CustomerFeeAmount.Decimal).Add(order.PaymentTaxAmount.Decimal)
	if payment != nil && payment.Amount.Decimal.GreaterThan(decimal.Zero) {
		paymentCurrency := strings.ToUpper(strings.TrimSpace(payment.Currency))
		orderCurrency := strings.ToUpper(strings.TrimSpace(order.Currency))
		if paymentCurrency == "" || orderCurrency == "" || paymentCurrency == orderCurrency {
			if strings.EqualFold(strings.TrimSpace(payment.ProviderType), constants.PaymentProviderWallet) {
				paidAmount = payment.Amount.Decimal
			} else {
				paidAmount = order.WalletPaidAmount.Decimal.Add(payment.Amount.Decimal)
			}
		}
	}
	paidAmount = paidAmount.Round(2)

	paymentTaxAmount := decimal.Zero
	if payment != nil && payment.TaxAmount.Decimal.GreaterThan(decimal.Zero) {
		paymentTaxAmount = payment.TaxAmount.Decimal
	}
	invoiceType := order.ResolvedInvoiceType()
	invoiceTypeLabel := notificationformat.BuildOrderInvoiceTypeLabel(invoiceType, locale)
	invoiceSummary := notificationformat.BuildOrderInvoiceSummary(order, paymentTaxAmount, locale)
	invoiceTaxAmount := ""
	invoiceTitle := ""
	invoiceTaxNo := ""
	invoiceEmail := ""
	invoiceRequested := "false"
	if invoiceType != orderdomain.InvoiceTypeNone {
		invoiceRequested = "true"
		invoiceTitle = strings.TrimSpace(order.InvoiceTitle)
		invoiceTaxNo = strings.TrimSpace(order.InvoiceTaxNo)
		invoiceEmail = strings.TrimSpace(order.InvoiceEmail)
		invoiceTaxTotal := order.TaxAmount.Decimal
		if paymentTaxAmount.GreaterThan(decimal.Zero) {
			invoiceTaxTotal = invoiceTaxTotal.Add(paymentTaxAmount)
		} else if order.PaymentTaxAmount.Decimal.GreaterThan(decimal.Zero) {
			invoiceTaxTotal = invoiceTaxTotal.Add(order.PaymentTaxAmount.Decimal)
		}
		invoiceTaxTotal = invoiceTaxTotal.Round(2)
		if invoiceTaxTotal.GreaterThan(decimal.Zero) {
			invoiceTaxAmount = money.FromDecimal(invoiceTaxTotal).String()
		}
	}

	couponDiscount := order.DiscountAmount.Decimal
	if !couponDiscount.GreaterThan(decimal.Zero) {
		for _, item := range order.Items {
			if item.CouponDiscount.Decimal.GreaterThan(decimal.Zero) {
				couponDiscount = couponDiscount.Add(item.CouponDiscount.Decimal)
			}
		}
	}
	couponDiscount = couponDiscount.Round(2)
	couponUsed := (order.CouponID != nil && *order.CouponID > 0) || couponDiscount.GreaterThan(decimal.Zero)
	couponUsedStr := "false"
	if couponUsed {
		couponUsedStr = "true"
	}
	orderCurrency := strings.ToUpper(strings.TrimSpace(order.Currency))
	couponDiscountSummary := notificationformat.BuildOrderCouponDiscountSummary(couponUsed, couponDiscount, orderCurrency, locale)

	payload := jsonmap.JSON{
		"order_id":                   fmt.Sprintf("%d", order.ID),
		"order_no":                   strings.TrimSpace(order.OrderNo),
		"local_order_ids":            strings.Join(localOrderIDParts, ","),
		"expected_procurement_count": fmt.Sprintf("%d", expectedProcurementCount),
		"user_id":                    fmt.Sprintf("%d", order.UserID),
		"guest_email":                strings.TrimSpace(order.GuestEmail),
		"amount":                     money.FromDecimal(paidAmount).String(),
		"order_amount":               order.TotalAmount.String(),
		"coupon_used":                couponUsedStr,
		"coupon_discount_amount":     money.FromDecimal(couponDiscount).String(),
		"coupon_discount_summary":    couponDiscountSummary,
		"cost_amount":                costAmount,
		"profit_amount":              profitAmount,
		"order_time":                 orderTime,
		"paid_at":                    paidTime,
		"currency":                   orderCurrency,
		"order_status":               strings.TrimSpace(order.Status),
		"customer_email":             customerEmail,
		"customer_label":             customerLabel,
		"customer_type":              customerType,
		"items_summary":              itemsSummary,
		"fulfillment_items_summary":  fulfillmentItemsSummary,
		"delivery_summary":           notificationformat.BuildDeliverySummary(locale, counts),
		"item_count":                 fmt.Sprintf("%d", counts.Total),
		"auto_item_count":            fmt.Sprintf("%d", counts.Auto),
		"manual_item_count":          fmt.Sprintf("%d", counts.Manual),
		"upstream_item_count":        fmt.Sprintf("%d", counts.Upstream),
		"payment_channel":            paymentChannel,
		"invoice_requested":          invoiceRequested,
		"invoice_type":               invoiceTypeLabel,
		"invoice_title":              invoiceTitle,
		"invoice_tax_no":             invoiceTaxNo,
		"invoice_email":              invoiceEmail,
		"invoice_tax_amount":         invoiceTaxAmount,
		"invoice_summary":            invoiceSummary,
	}
	if payment != nil {
		payload["payment_id"] = fmt.Sprintf("%d", payment.ID)
	}
	if providerType != "" {
		payload["provider_type"] = providerType
	}
	if channelType != "" {
		payload["channel_type"] = channelType
	}
	return payload
}

func (s *PaymentService) buildWalletRechargeNotificationPayload(recharge *walletdomain.RechargeOrder, payment *paymentdomain.Payment) jsonmap.JSON {
	customerEmail, customerLabel := s.resolveUserNotificationIdentity(recharge.UserID)
	providerType := strings.TrimSpace(recharge.ProviderType)
	channelType := strings.TrimSpace(recharge.ChannelType)
	paymentChannel := providerType
	if paymentChannel != "" && channelType != "" {
		paymentChannel += "/" + channelType
	} else if paymentChannel == "" {
		paymentChannel = channelType
	}

	payload := jsonmap.JSON{
		"user_id":         fmt.Sprintf("%d", recharge.UserID),
		"recharge_id":     fmt.Sprintf("%d", recharge.ID),
		"recharge_no":     strings.TrimSpace(recharge.RechargeNo),
		"amount":          recharge.Amount.String(),
		"currency":        strings.ToUpper(strings.TrimSpace(recharge.Currency)),
		"provider_type":   providerType,
		"channel_type":    channelType,
		"payment_channel": paymentChannel,
		"customer_email":  customerEmail,
		"customer_label":  customerLabel,
	}
	if payment != nil {
		payload["payment_id"] = fmt.Sprintf("%d", payment.ID)
	}
	return payload
}

func (s *PaymentService) buildManualFulfillmentNotificationPayload(order *orderdomain.Order, parent *orderdomain.Order) jsonmap.JSON {
	payload := s.buildOrderNotificationPayload(order, nil)
	if parent != nil {
		payload["parent_order_id"] = fmt.Sprintf("%d", parent.ID)
		payload["parent_order_no"] = strings.TrimSpace(parent.OrderNo)
	}
	return payload
}

func (s *PaymentService) notificationTemplateLocale() string {
	if s == nil || s.settingService == nil {
		return constants.LocaleZhCN
	}
	setting, err := s.settingService.GetNotificationCenterSetting()
	if err != nil {
		return constants.LocaleZhCN
	}
	return settingsmessaging.NormalizeNotificationLocale(setting.DefaultLocale)
}

func (s *PaymentService) resolveNotificationCustomer(order *orderdomain.Order) (string, string, string) {
	if order == nil {
		return "", "", "guest"
	}
	if order.UserID == 0 {
		guestEmail := strings.TrimSpace(order.GuestEmail)
		return guestEmail, guestEmail, "guest"
	}
	email, label := s.resolveUserNotificationIdentity(order.UserID)
	if email == "" {
		email = strings.TrimSpace(order.GuestEmail)
	}
	if label == "" {
		label = email
	}
	if label == "" {
		label = fmt.Sprintf("user#%d", order.UserID)
	}
	return email, label, "registered"
}

func (s *PaymentService) resolveUserNotificationIdentity(userID uint) (string, string) {
	if userID == 0 || s == nil || s.userRepo == nil {
		return "", ""
	}
	user, err := s.userRepo.GetByID(userID)
	if err != nil || user == nil {
		return "", ""
	}
	email := strings.TrimSpace(user.Email)
	displayName := strings.TrimSpace(user.DisplayName)
	switch {
	case displayName != "" && email != "":
		return email, displayName + " <" + email + ">"
	case email != "":
		return email, email
	case displayName != "":
		return "", displayName
	default:
		return "", fmt.Sprintf("user#%d", userID)
	}
}

func notificationPaymentChannel(order *orderdomain.Order, payment *paymentdomain.Payment) (string, string, string) {
	providerType := ""
	channelType := ""
	if payment != nil {
		providerType = strings.TrimSpace(payment.ProviderType)
		channelType = strings.TrimSpace(payment.ChannelType)
		// display_channel_type 是创建支付时由 adapter 写入的通用展示覆盖值。
		// 例如 BEpusdt 交易模式数据库 channel_type 固定为 bepusdt，
		// 但通知里的支付渠道应展示为例如 bepusdt/usdt.arbitrum。
		if displayChannelType := notificationPayloadString(payment.ProviderPayload, "display_channel_type"); displayChannelType != "" {
			channelType = displayChannelType
		}
	}
	if providerType == "" && order != nil && order.WalletPaidAmount.Decimal.GreaterThan(decimal.Zero) {
		providerType = constants.PaymentProviderWallet
		channelType = constants.PaymentChannelTypeBalance
	}
	paymentChannel := providerType
	if paymentChannel != "" && channelType != "" {
		paymentChannel += "/" + channelType
	} else if paymentChannel == "" {
		paymentChannel = channelType
	}
	return providerType, channelType, paymentChannel
}

// notificationPayloadString 从通知相关 payload 中安全读取字符串字段。
// payload 可能来自 JSON 反序列化，值类型不固定，因此统一 fmt.Sprint 后 trim；
// 缺失或 nil 时返回空字符串，避免 fmt.Sprint(nil) 变成 "<nil>"。
func notificationPayloadString(payload map[string]interface{}, key string) string {
	if payload == nil {
		return ""
	}
	value, ok := payload[key]
	if !ok || value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}
