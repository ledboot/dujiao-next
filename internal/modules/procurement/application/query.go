package application

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/logger"
	procurementcontract "github.com/dujiao-next/internal/modules/procurement/contract"
	procurementdomain "github.com/dujiao-next/internal/modules/procurement/domain"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/shared/money"

	"github.com/shopspring/decimal"
)

// GetByID 根据 ID 获取采购单
func (s *Service) GetByID(id uint) (*procurementdomain.Order, error) {
	procOrder, err := s.procRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if procOrder == nil {
		return nil, procurementcontract.ErrNotFound
	}
	s.fillUpstreamRefundRecordsForProcurementOrder(context.Background(), procOrder)
	return procOrder, nil
}

// GetByLocalOrderNo 根据本地订单号获取采购单
func (s *Service) GetByLocalOrderNo(localOrderNo string) (*procurementdomain.Order, error) {
	return s.procRepo.GetByLocalOrderNo(localOrderNo)
}

// List 列表查询采购单
func (s *Service) List(filter procurementcontract.ListFilter) ([]procurementdomain.Order, int64, error) {
	orders, total, err := s.procRepo.List(filter)
	if err != nil {
		return nil, 0, err
	}
	s.fillParentOrderNos(orders)
	s.fillUpstreamRefundRecordsForProcurementOrders(orders)
	return orders, total, nil
}

// StatsByStatus 按状态聚合采购单数量（基于全量数据）
func (s *Service) StatsByStatus(filter procurementcontract.ListFilter) (map[string]int64, error) {
	return s.procRepo.StatsByStatus(filter)
}

// FillParentOrderNo 为单个采购单填充父订单号
func (s *Service) FillParentOrderNo(order *procurementdomain.Order) {
	if order == nil || order.LocalOrder == nil || order.LocalOrder.ParentID == nil {
		return
	}
	parentOrder, err := s.orderRepo.GetByID(*order.LocalOrder.ParentID)
	if err == nil && parentOrder != nil {
		order.ParentOrderNo = parentOrder.OrderNo
		applyProcurementLocalRefundedAmountFallback(order.LocalOrder, parentOrder)
	}
}

// fillParentOrderNos 为采购单批量填充父订单号
func (s *Service) fillParentOrderNos(orders []procurementdomain.Order) {
	// 收集需要查询的父订单 ID
	parentIDs := make(map[uint]bool)
	for i := range orders {
		if orders[i].LocalOrder != nil && orders[i].LocalOrder.ParentID != nil {
			parentIDs[*orders[i].LocalOrder.ParentID] = true
		}
	}
	if len(parentIDs) == 0 {
		return
	}

	ids := make([]uint, 0, len(parentIDs))
	for id := range parentIDs {
		ids = append(ids, id)
	}

	parentOrders, err := s.orderRepo.GetByIDs(ids)
	if err != nil {
		return
	}
	parentMap := make(map[uint]*procurementdomain.LocalOrder, len(parentOrders))
	for _, o := range parentOrders {
		order := o
		parentMap[o.ID] = &order
	}

	for i := range orders {
		if orders[i].LocalOrder != nil && orders[i].LocalOrder.ParentID != nil {
			if parent := parentMap[*orders[i].LocalOrder.ParentID]; parent != nil {
				orders[i].ParentOrderNo = parent.OrderNo
				applyProcurementLocalRefundedAmountFallback(orders[i].LocalOrder, parent)
			}
		}
	}
}

// applyProcurementLocalRefundedAmountFallback 计算子订单应展示的本地已退金额。
// 直接退子订单时父订单 refunded_amount 也会同步累加，因此父订单层待分摊退款必须先减去各子订单自身已退之和，
// 剩余部分再按各子订单剩余可退金额权重分摊，避免把兄弟子订单的退款误算到未退款采购单上。
func applyProcurementLocalRefundedAmountFallback(localOrder *procurementdomain.LocalOrder, parentOrder *procurementdomain.LocalOrder) {
	if localOrder == nil || parentOrder == nil {
		return
	}
	toCents := func(amount decimal.Decimal) int64 {
		cents := amount.Round(2).Mul(decimal.NewFromInt(100)).IntPart()
		if cents < 0 {
			return 0
		}
		return cents
	}

	parentRefundedCents := toCents(parentOrder.RefundedAmount.Decimal)
	if parentRefundedCents <= 0 {
		return
	}

	if len(parentOrder.Children) == 0 {
		if toCents(localOrder.RefundedAmount.Decimal) <= 0 {
			localOrder.RefundedAmount = money.FromDecimal(parentOrder.RefundedAmount.Decimal.Round(2))
		}
		return
	}

	children := append([]procurementdomain.LocalOrder(nil), parentOrder.Children...)
	sort.Slice(children, func(i, j int) bool {
		return children[i].ID < children[j].ID
	})

	targetIndex := -1
	var ownTotalCents int64
	ownCents := make([]int64, len(children))
	weights := make([]int64, len(children))
	var totalWeight int64
	remainderIndex := -1

	for i := range children {
		if children[i].ID == localOrder.ID {
			targetIndex = i
		}
		own := toCents(children[i].RefundedAmount.Decimal)
		ownCents[i] = own
		ownTotalCents += own

		weight := toCents(children[i].TotalAmount.Decimal) - own
		if weight < 0 {
			weight = 0
		}
		weights[i] = weight
		totalWeight += weight
		if weight > 0 {
			remainderIndex = i
		}
	}

	if targetIndex < 0 {
		return
	}

	parentRemainingCents := parentRefundedCents - ownTotalCents
	if parentRemainingCents <= 0 {
		return
	}

	shares := make([]int64, len(children))
	if totalWeight <= 0 {
		base := parentRemainingCents / int64(len(children))
		rem := parentRemainingCents - base*int64(len(children))
		for i := range shares {
			extra := int64(0)
			if rem > 0 {
				extra = 1
				rem--
			}
			shares[i] = base + extra
		}
	} else {
		parentRemainingDec := decimal.NewFromInt(parentRemainingCents)
		totalWeightDec := decimal.NewFromInt(totalWeight)
		var assigned int64
		for i := range shares {
			if i == remainderIndex {
				continue
			}
			q, _ := parentRemainingDec.Mul(decimal.NewFromInt(weights[i])).QuoRem(totalWeightDec, 0)
			share := q.IntPart()
			shares[i] = share
			assigned += share
		}
		if remainderIndex >= 0 && parentRemainingCents > assigned {
			shares[remainderIndex] = parentRemainingCents - assigned
		}
	}

	allocatedCents := ownCents[targetIndex] + shares[targetIndex]
	localOrder.RefundedAmount = money.FromDecimal(decimal.New(allocatedCents, -2))
}

// shouldSyncUpstreamRefundStatus 判断当前采购单状态是否需要从上游拉取退款信息。
func shouldSyncUpstreamRefundStatus(localStatus string) bool {
	switch strings.ToLower(strings.TrimSpace(localStatus)) {
	case constants.ProcurementStatusFulfilled,
		constants.ProcurementStatusCompleted,
		constants.ProcurementStatusPartiallyRefunded,
		constants.ProcurementStatusRefunded:
		return true
	default:
		return false
	}
}

// normalizeProcurementUpstreamStatus 规范化上游状态字符串（去空白+小写）。
func normalizeProcurementUpstreamStatus(status string) string {
	return strings.ToLower(strings.TrimSpace(status))
}

// buildUpstreamRefundRecords 标准化上游退款记录并按 created_at 升序排序，随后重排顺序ID。
func buildUpstreamRefundRecords(records []jsonmap.JSON) []jsonmap.JSON {
	if len(records) == 0 {
		return make([]jsonmap.JSON, 0)
	}
	normalized := make([]jsonmap.JSON, 0, len(records))
	for i := range records {
		record := make(jsonmap.JSON, len(records[i]))
		for k, v := range records[i] {
			record[k] = v
		}
		normalized = append(normalized, record)
	}
	sort.SliceStable(normalized, func(i, j int) bool {
		ti, okI := parseUpstreamRefundRecordCreatedAt(normalized[i]["created_at"])
		tj, okJ := parseUpstreamRefundRecordCreatedAt(normalized[j]["created_at"])
		switch {
		case okI && okJ:
			if ti.Equal(tj) {
				return false
			}
			return ti.Before(tj)
		case okI:
			return true
		case okJ:
			return false
		default:
			return false
		}
	})
	for i := range normalized {
		// 不透传上游退款记录主键，统一使用列表自增序号（按排序后序号）。
		normalized[i]["id"] = i + 1
	}
	return normalized
}

// parseUpstreamRefundRecordCreatedAt 解析上游退款记录中的 created_at 字段并返回可排序时间值。
func parseUpstreamRefundRecordCreatedAt(v interface{}) (time.Time, bool) {
	switch value := v.(type) {
	case time.Time:
		return value, true
	case *time.Time:
		if value == nil {
			return time.Time{}, false
		}
		return *value, true
	case string:
		s := strings.TrimSpace(value)
		if s == "" {
			return time.Time{}, false
		}
		formats := []string{
			time.RFC3339Nano,
			time.RFC3339,
			"2006-01-02 15:04:05.999999999",
			"2006-01-02 15:04:05",
		}
		for _, layout := range formats {
			if parsed, err := time.Parse(layout, s); err == nil {
				return parsed, true
			}
		}
		return time.Time{}, false
	case int64:
		return time.Unix(value, 0), true
	case int:
		return time.Unix(int64(value), 0), true
	case float64:
		return time.Unix(int64(value), 0), true
	default:
		return time.Time{}, false
	}
}

// fillUpstreamRefundRecordsForProcurementOrder 为单条采购单补充上游退款记录与退款金额，并同步退款状态。
func (s *Service) fillUpstreamRefundRecordsForProcurementOrder(parent context.Context, order *procurementdomain.Order) {
	if order == nil {
		return
	}
	order.UpstreamRefundRecords = nil
	order.UpstreamRefundedAmount = ""
	if s.connections == nil || order.UpstreamOrderID == 0 || !shouldSyncUpstreamRefundStatus(order.Status) {
		return
	}
	connection, err := s.connections.Open(order.ConnectionID)
	if err != nil || connection == nil {
		return
	}
	ctx, cancel := context.WithTimeout(parent, 8*time.Second)
	defer cancel()
	detail, err := connection.GetOrder(ctx, order.UpstreamOrderID)
	if err != nil || detail == nil {
		return
	}
	upstreamRefundRecords := buildUpstreamRefundRecords(detail.RefundRecords)
	upstreamRefundedAmount := strings.TrimSpace(detail.RefundedAmount)
	hasRefundRecords := len(upstreamRefundRecords) > 0
	hasRefundedAmount := isPositiveUpstreamRefundAmount(upstreamRefundedAmount)
	if hasRefundRecords {
		order.UpstreamRefundRecords = upstreamRefundRecords
	}
	if hasRefundedAmount {
		order.UpstreamRefundedAmount = upstreamRefundedAmount
	}

	upstreamStatus := normalizeProcurementUpstreamStatus(detail.Status)
	targetStatus := order.Status
	if upstreamStatus == "refunded" {
		targetStatus = constants.ProcurementStatusRefunded
	} else if upstreamStatus == "partially_refunded" {
		targetStatus = constants.ProcurementStatusPartiallyRefunded
	}

	persistedRefund := decimal.Zero
	if hasRefundedAmount {
		if parsed, parseErr := decimal.NewFromString(upstreamRefundedAmount); parseErr == nil && parsed.GreaterThan(decimal.Zero) {
			persistedRefund = parsed.Round(2)
		}
	} else if targetStatus == constants.ProcurementStatusRefunded && order.UpstreamAmount.Decimal.GreaterThan(decimal.Zero) {
		persistedRefund = order.UpstreamAmount.Decimal.Round(2)
	}

	statusChanged := !strings.EqualFold(strings.TrimSpace(order.Status), targetStatus)
	refundChanged := persistedRefund.GreaterThan(decimal.Zero) && !persistedRefund.Equal(order.UpstreamRefundedAmountValue.Decimal.Round(2))
	if !statusChanged && !refundChanged {
		if upstreamStatus == "refunded" || upstreamStatus == "partially_refunded" {
			order.Status = targetStatus
		}
		return
	}

	updates := map[string]interface{}{"updated_at": time.Now()}
	if refundChanged {
		updates["upstream_refunded_amount"] = money.FromDecimal(persistedRefund)
	}
	if _, err := s.procRepo.UpdateStatus(order.ID, order.Status, targetStatus, updates); err != nil {
		logger.Warnw("procurement_sync_refund_status_failed",
			"procurement_order_id", order.ID,
			"upstream_order_id", order.UpstreamOrderID,
			"upstream_status", upstreamStatus,
			"error", err,
		)
		return
	}
	order.Status = targetStatus
	if refundChanged {
		order.UpstreamRefundedAmountValue = money.FromDecimal(persistedRefund)
	}
}

// isPositiveUpstreamRefundAmount 判断上游退款金额字符串是否为正数。
func isPositiveUpstreamRefundAmount(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return false
	}
	amount, err := decimal.NewFromString(trimmed)
	if err != nil {
		return false
	}
	return amount.Round(2).GreaterThan(decimal.Zero)
}

// fillUpstreamRefundRecordsForProcurementOrders 批量为采购单补充上游退款记录与退款金额。
// 列表页并发查询并设整页总超时：上游变慢或宕机时，超时的行只是缺少上游退款数据，页面不会被拖到超时。
func (s *Service) fillUpstreamRefundRecordsForProcurementOrders(orders []procurementdomain.Order) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	sem := make(chan struct{}, 8)
	var wg sync.WaitGroup
	for i := range orders {
		wg.Add(1)
		sem <- struct{}{}
		go func(order *procurementdomain.Order) {
			defer wg.Done()
			defer func() { <-sem }()
			s.fillUpstreamRefundRecordsForProcurementOrder(ctx, order)
		}(&orders[i])
	}
	wg.Wait()
}
