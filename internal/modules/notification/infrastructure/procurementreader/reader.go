package procurementreader

import (
	notificationcontract "github.com/dujiao-next/internal/modules/notification/contract"
	procurementdomain "github.com/dujiao-next/internal/modules/procurement/domain"
)

type Source interface {
	ListByLocalOrderIDs(localOrderIDs []uint) ([]procurementdomain.Order, error)
}

type Reader struct {
	source Source
}

var _ notificationcontract.ProcurementOrderReader = (*Reader)(nil)

func New(source Source) *Reader {
	if source == nil {
		return nil
	}
	return &Reader{source: source}
}

func (r *Reader) ListByLocalOrderIDs(localOrderIDs []uint) ([]notificationcontract.ProcurementOrderSummary, error) {
	if r == nil || r.source == nil || len(localOrderIDs) == 0 {
		return nil, nil
	}
	orders, err := r.source.ListByLocalOrderIDs(localOrderIDs)
	if err != nil {
		return nil, err
	}
	result := make([]notificationcontract.ProcurementOrderSummary, 0, len(orders))
	for _, item := range orders {
		result = append(result, notificationcontract.ProcurementOrderSummary{
			ID:              item.ID,
			LocalOrderID:    item.LocalOrderID,
			LocalOrderNo:    item.LocalOrderNo,
			UpstreamOrderNo: item.UpstreamOrderNo,
			Status:          item.Status,
		})
	}
	return result, nil
}
