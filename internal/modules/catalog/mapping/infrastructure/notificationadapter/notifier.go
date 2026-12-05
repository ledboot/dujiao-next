package notificationadapter

import (
	"strings"

	"github.com/dujiao-next/internal/constants"
	mappingcontract "github.com/dujiao-next/internal/modules/catalog/mapping/contract"
	notificationcontract "github.com/dujiao-next/internal/modules/notification/contract"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

type Notifier struct {
	enqueuer notificationcontract.NotificationEnqueuer
}

var _ mappingcontract.DeactivationNotifier = (*Notifier)(nil)

func New(enqueuer notificationcontract.NotificationEnqueuer) mappingcontract.DeactivationNotifier {
	if enqueuer == nil {
		return nil
	}
	return &Notifier{enqueuer: enqueuer}
}

func (n *Notifier) NotifyProductDeactivated(input mappingcontract.ProductDeactivatedAlertInput) error {
	if n == nil || n.enqueuer == nil {
		return nil
	}
	skuItems := make([]jsonmap.JSON, 0, len(input.SKUItems))
	for _, item := range input.SKUItems {
		skuItems = append(skuItems, jsonmap.JSON{
			"sku_id":           item.SKUID,
			"sku_code":         strings.TrimSpace(item.SKUCode),
			"spec_values_json": item.SpecValuesJSON,
			"local_cost":       strings.TrimSpace(item.LocalCost),
			"local_price":      strings.TrimSpace(item.LocalPrice),
			"reason_code":      strings.TrimSpace(item.ReasonCode),
		})
	}
	bizID := input.LocalProductID
	if bizID == 0 {
		bizID = input.MappingID
	}
	return n.enqueuer.Enqueue(notificationcontract.EnqueueInput{
		EventType: constants.NotificationEventProductAutoDeactivated,
		BizType:   constants.NotificationBizTypeProductMapping,
		BizID:     bizID,
		Data: jsonmap.JSON{
			"mapping_id":          input.MappingID,
			"product_id":          input.LocalProductID,
			"upstream_product_id": input.UpstreamProductID,
			"connection_id":       input.ConnectionID,
			"connection_name":     strings.TrimSpace(input.ConnectionName),
			"product_title_json":  input.ProductTitleJSON,
			"currency":            strings.TrimSpace(input.Currency),
			"product_deactivated": input.ProductDeactivated,
			"reason_code":         strings.TrimSpace(input.ReasonCode),
			"sku_items":           skuItems,
		},
	})
}
