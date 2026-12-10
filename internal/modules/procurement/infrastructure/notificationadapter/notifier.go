package notificationadapter

import (
	"strings"
	"time"

	"github.com/dujiao-next/internal/constants"
	notificationcontract "github.com/dujiao-next/internal/modules/notification/contract"
	procurementcontract "github.com/dujiao-next/internal/modules/procurement/contract"
	procurementdomain "github.com/dujiao-next/internal/modules/procurement/domain"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/shared/money"

	"github.com/shopspring/decimal"
)

type Notifier struct {
	enqueuer notificationcontract.NotificationEnqueuer
}

var _ procurementcontract.FailureNotifier = (*Notifier)(nil)
var _ procurementcontract.SuccessNotifier = (*Notifier)(nil)

func New(enqueuer notificationcontract.NotificationEnqueuer) procurementcontract.FailureNotifier {
	if enqueuer == nil {
		return nil
	}
	return &Notifier{enqueuer: enqueuer}
}

func (n *Notifier) NotifyFailure(order *procurementdomain.Order, message string) error {
	if n == nil || n.enqueuer == nil || order == nil {
		return nil
	}
	localOrderNo := strings.TrimSpace(order.LocalOrderNo)
	orderAmount := order.LocalSellAmount.String()
	currency := strings.TrimSpace(order.Currency)
	connName := ""
	if order.Connection != nil {
		connName = strings.TrimSpace(order.Connection.Name)
	}

	itemsRaw := make([]jsonmap.JSON, 0)
	if order.LocalOrder != nil {
		if localOrderNo == "" {
			localOrderNo = strings.TrimSpace(order.LocalOrder.OrderNo)
		}
		if order.LocalSellAmount.IsZero() && !order.LocalOrder.TotalAmount.IsZero() {
			orderAmount = order.LocalOrder.TotalAmount.String()
		}
		if currency == "" {
			currency = strings.TrimSpace(order.LocalOrder.Currency)
		}
		for _, item := range order.LocalOrder.Items {
			itemsRaw = append(itemsRaw, jsonmap.JSON{
				"product_id":        item.ProductID,
				"sku_id":            item.SKUID,
				"title_json":        item.Title,
				"sku_snapshot_json": item.SKUSnapshot,
				"quantity":          item.Quantity,
			})
		}
	}

	return n.enqueuer.Enqueue(notificationcontract.EnqueueInput{
		EventType: constants.NotificationEventProcurementFailed,
		BizType:   constants.NotificationBizTypeProcurement,
		BizID:     order.ID,
		Data: jsonmap.JSON{
			"procurement_order_id": order.ID,
			"local_order_id":       order.LocalOrderID,
			"local_order_no":       localOrderNo,
			"connection_id":        order.ConnectionID,
			"connection_name":      connName,
			"order_amount":         orderAmount,
			"currency":             currency,
			"items_raw":            itemsRaw,
			"error_raw":            strings.TrimSpace(message),
			"error":                strings.TrimSpace(message),
		},
	})
}

func (n *Notifier) NotifySuccess(order *procurementdomain.Order, upstreamOrderNo, upstreamAmount, upstreamCurrency string) error {
	if n == nil || n.enqueuer == nil || order == nil {
		return nil
	}
	localOrderNo := strings.TrimSpace(order.LocalOrderNo)
	sellAmount := order.LocalSellAmount.Decimal
	currency := strings.TrimSpace(order.Currency)
	connName := ""
	if order.Connection != nil {
		connName = strings.TrimSpace(order.Connection.Name)
	}

	itemsRaw := make([]jsonmap.JSON, 0)
	localCost := decimal.Zero
	if order.LocalOrder != nil {
		if localOrderNo == "" {
			localOrderNo = strings.TrimSpace(order.LocalOrder.OrderNo)
		}
		if sellAmount.IsZero() && !order.LocalOrder.TotalAmount.IsZero() {
			sellAmount = order.LocalOrder.TotalAmount.Decimal
		}
		if currency == "" {
			currency = strings.TrimSpace(order.LocalOrder.Currency)
		}
		for _, item := range order.LocalOrder.Items {
			qty := item.Quantity
			if qty <= 0 {
				qty = 1
			}
			localCost = localCost.Add(item.CostPrice.Decimal.Mul(decimal.NewFromInt(int64(qty))))
			itemsRaw = append(itemsRaw, jsonmap.JSON{
				"product_id":        item.ProductID,
				"sku_id":            item.SKUID,
				"title_json":        item.Title,
				"sku_snapshot_json": item.SKUSnapshot,
				"quantity":          item.Quantity,
			})
		}
	}

	if localCost.IsZero() {
		if parsed, err := decimal.NewFromString(strings.TrimSpace(upstreamAmount)); err == nil && parsed.GreaterThan(decimal.Zero) {
			localCost = parsed
			if order.Connection != nil && order.Connection.ExchangeRate.GreaterThan(decimal.Zero) &&
				upstreamCurrency != "" && currency != "" && !strings.EqualFold(strings.TrimSpace(upstreamCurrency), currency) {
				localCost = localCost.Mul(order.Connection.ExchangeRate)
			}
		}
	}

	localCost = localCost.Round(2)
	sellAmount = sellAmount.Round(2)
	profit := sellAmount.Sub(localCost).Round(2)
	profitStr := money.FromDecimal(profit).String()
	if profit.GreaterThan(decimal.Zero) {
		profitStr = "+" + profitStr
	}

	orderTime := time.Now().In(time.Local).Format("2006-01-02 15:04:05")
	if !order.UpdatedAt.IsZero() {
		orderTime = order.UpdatedAt.In(time.Local).Format("2006-01-02 15:04:05")
	}

	return n.enqueuer.Enqueue(notificationcontract.EnqueueInput{
		EventType: constants.NotificationEventProcurementSucceeded,
		BizType:   constants.NotificationBizTypeProcurement,
		BizID:     order.ID,
		Force:     true,
		Data: jsonmap.JSON{
			"procurement_order_id": order.ID,
			"local_order_id":       order.LocalOrderID,
			"local_order_no":       localOrderNo,
			"upstream_order_no":    strings.TrimSpace(upstreamOrderNo),
			"connection_id":        order.ConnectionID,
			"connection_name":      connName,
			"order_amount":         money.FromDecimal(sellAmount).String(),
			"cost_amount":          money.FromDecimal(localCost).String(),
			"profit_amount":        profitStr,
			"currency":             strings.ToUpper(currency),
			"order_time":           orderTime,
			"items_raw":            itemsRaw,
		},
	})
}
