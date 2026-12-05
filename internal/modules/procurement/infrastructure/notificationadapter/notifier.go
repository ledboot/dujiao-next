package notificationadapter

import (
	"strings"

	"github.com/dujiao-next/internal/constants"
	notificationcontract "github.com/dujiao-next/internal/modules/notification/contract"
	procurementcontract "github.com/dujiao-next/internal/modules/procurement/contract"
	procurementdomain "github.com/dujiao-next/internal/modules/procurement/domain"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

type Notifier struct {
	enqueuer notificationcontract.NotificationEnqueuer
}

var _ procurementcontract.FailureNotifier = (*Notifier)(nil)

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
