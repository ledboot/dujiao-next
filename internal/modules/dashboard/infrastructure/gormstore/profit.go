package gormstore

import (
	"fmt"
	"sort"
	"strings"
	"time"

	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	paymentdomain "github.com/dujiao-next/internal/modules/payment/domain"
	procurementdomain "github.com/dujiao-next/internal/modules/procurement/domain"

	"github.com/dujiao-next/internal/constants"
	dashboard "github.com/dujiao-next/internal/modules/dashboard/contract"
)

func profitOrderStatuses() []string {
	statuses := append([]string{}, paidOrderStatuses()...)
	return append(statuses, constants.OrderStatusRefunded)
}

type refundAdjustmentRow struct {
	Day                     string
	RefundAmount            float64
	RefundedCost            float64
	ProcurementRefundedCost float64
	PaymentFeeRefunded      float64
}

type refundAggregateRow struct {
	Day                string
	OrderID            uint
	RefundAmount       float64 `gorm:"column:refund_amount"`
	PaymentFeeRefunded float64 `gorm:"column:payment_fee_refunded"`
}

// getRefundAdjustments 按退款发生日计算退款金额与同比例冲回的成本。
// 父订单本身没有订单项，因此其成本基数包含自身及直接子订单的订单项成本。
func (r *Store) getRefundAdjustments(startAt, endAt time.Time) ([]refundAdjustmentRow, error) {
	refundDayExpr := dateGroupExpr(r.db, "order_refund_records.created_at", startAt.Location(), startAt)
	refundRows := make([]refundAggregateRow, 0)
	timeWhere, timeArgs := timeRangeQuery(r.db, "order_refund_records.created_at", startAt, endAt)
	if err := r.applyRefundExclusion(
		r.db.Model(&orderdomain.OrderRefundRecord{}).
			Select(fmt.Sprintf(`
				%s as day,
				order_refund_records.order_id as order_id,
				COALESCE(SUM(order_refund_records.amount), 0) as refund_amount,
				COALESCE(SUM(order_refund_records.payment_fee_refunded_amount), 0) as payment_fee_refunded
			`, refundDayExpr)).
			Where("order_refund_records.deleted_at IS NULL AND "+timeWhere, timeArgs...),
	).Group(fmt.Sprintf("%s, order_refund_records.order_id", refundDayExpr)).
		Scan(&refundRows).Error; err != nil {
		return nil, err
	}
	if len(refundRows) == 0 {
		return []refundAdjustmentRow{}, nil
	}

	orderIDs := make([]uint, 0, len(refundRows))
	seenOrderIDs := make(map[uint]struct{}, len(refundRows))
	for _, row := range refundRows {
		if row.OrderID == 0 {
			continue
		}
		if _, exists := seenOrderIDs[row.OrderID]; exists {
			continue
		}
		seenOrderIDs[row.OrderID] = struct{}{}
		orderIDs = append(orderIDs, row.OrderID)
	}

	type refundOrderRow struct {
		ID                 uint
		ParentID           *uint    `gorm:"column:parent_id"`
		TotalAmount        float64  `gorm:"column:total_amount"`
		ManualCostOverride *float64 `gorm:"column:manual_cost_override"`
	}
	orderRows := make([]refundOrderRow, 0, len(orderIDs))
	if err := r.db.Model(&orderdomain.Order{}).
		Select("id, parent_id, total_amount, manual_cost_override").
		Where("deleted_at IS NULL AND id IN ?", orderIDs).
		Scan(&orderRows).Error; err != nil {
		return nil, err
	}
	orderTotalByID := make(map[uint]float64, len(orderRows))
	loadedOverrideByID := make(map[uint]bool, len(orderRows))
	missingParentIDs := make([]uint, 0)
	seenMissingParents := make(map[uint]struct{})
	for _, row := range orderRows {
		orderTotalByID[row.ID] = row.TotalAmount
		loadedOverrideByID[row.ID] = row.ManualCostOverride != nil
	}
	for _, row := range orderRows {
		if row.ParentID == nil || *row.ParentID == 0 {
			continue
		}
		if _, loaded := loadedOverrideByID[*row.ParentID]; loaded {
			continue
		}
		if _, seen := seenMissingParents[*row.ParentID]; seen {
			continue
		}
		seenMissingParents[*row.ParentID] = struct{}{}
		missingParentIDs = append(missingParentIDs, *row.ParentID)
	}
	if len(missingParentIDs) > 0 {
		type parentOverrideRow struct {
			ID                 uint
			ManualCostOverride *float64 `gorm:"column:manual_cost_override"`
		}
		parentRows := make([]parentOverrideRow, 0, len(missingParentIDs))
		if err := r.db.Model(&orderdomain.Order{}).
			Select("id, manual_cost_override").
			Where("deleted_at IS NULL AND id IN ?", missingParentIDs).
			Scan(&parentRows).Error; err != nil {
			return nil, err
		}
		for _, parent := range parentRows {
			loadedOverrideByID[parent.ID] = parent.ManualCostOverride != nil
		}
	}
	costOverriddenByOrderID := make(map[uint]bool, len(orderRows))
	for _, row := range orderRows {
		if loadedOverrideByID[row.ID] || (row.ParentID != nil && loadedOverrideByID[*row.ParentID]) {
			costOverriddenByOrderID[row.ID] = true
		}
	}

	type orderTotalRefundRow struct {
		OrderID     uint
		TotalRefund float64 `gorm:"column:total_refund"`
	}
	totalRefundRows := make([]orderTotalRefundRow, 0, len(orderIDs))
	if err := r.db.Model(&orderdomain.OrderRefundRecord{}).
		Select("order_id, COALESCE(SUM(amount), 0) as total_refund").
		Where("deleted_at IS NULL AND order_id IN ?", orderIDs).
		Group("order_id").
		Scan(&totalRefundRows).Error; err != nil {
		return nil, err
	}
	totalRefundedByOrderID := make(map[uint]float64, len(totalRefundRows))
	for _, row := range totalRefundRows {
		totalRefundedByOrderID[row.OrderID] = row.TotalRefund
	}

	type orderCostRow struct {
		OrderID   uint
		ParentID  *uint
		TotalCost float64 `gorm:"column:total_cost"`
	}
	costRows := make([]orderCostRow, 0)
	if err := r.db.Model(&orderdomain.OrderItem{}).
		Select(`
			orders.id as order_id,
			orders.parent_id as parent_id,
			COALESCE(SUM(order_items.cost_price * order_items.quantity), 0) as total_cost
		`).
		Joins("JOIN orders ON orders.id = order_items.order_id").
		Where("order_items.deleted_at IS NULL AND orders.deleted_at IS NULL AND (orders.id IN ? OR orders.parent_id IN ?)", orderIDs, orderIDs).
		Group("orders.id, orders.parent_id").
		Scan(&costRows).Error; err != nil {
		return nil, err
	}
	orderItemCostByOrderID := make(map[uint]float64, len(costRows))
	familyOrdersByRefundOrderID := make(map[uint][]uint, len(orderIDs))
	familyOrderSeenByRefund := make(map[uint]map[uint]struct{}, len(orderIDs))
	allFamilyOrderIDs := make([]uint, 0, len(costRows)+len(orderIDs))
	allFamilySeen := make(map[uint]struct{}, len(costRows)+len(orderIDs))
	addFamilyOrder := func(refundOrderID, memberOrderID uint) {
		if memberOrderID == 0 {
			return
		}
		if _, ok := familyOrderSeenByRefund[refundOrderID]; !ok {
			familyOrderSeenByRefund[refundOrderID] = make(map[uint]struct{}, 2)
		}
		if _, exists := familyOrderSeenByRefund[refundOrderID][memberOrderID]; !exists {
			familyOrderSeenByRefund[refundOrderID][memberOrderID] = struct{}{}
			familyOrdersByRefundOrderID[refundOrderID] = append(familyOrdersByRefundOrderID[refundOrderID], memberOrderID)
		}
		if _, exists := allFamilySeen[memberOrderID]; !exists {
			allFamilySeen[memberOrderID] = struct{}{}
			allFamilyOrderIDs = append(allFamilyOrderIDs, memberOrderID)
		}
	}
	for _, oid := range orderIDs {
		addFamilyOrder(oid, oid)
	}
	for _, row := range costRows {
		orderItemCostByOrderID[row.OrderID] += row.TotalCost
		if _, ok := seenOrderIDs[row.OrderID]; ok {
			addFamilyOrder(row.OrderID, row.OrderID)
		}
		if row.ParentID != nil {
			if _, ok := seenOrderIDs[*row.ParentID]; ok {
				addFamilyOrder(*row.ParentID, row.OrderID)
			}
		}
	}

	resolvedByUpstream := make(map[uint]bool)
	upstreamRefundLocalByLocalOrder := make(map[uint]float64)
	if len(allFamilyOrderIDs) > 0 && r.db.Migrator().HasTable(&procurementdomain.Order{}) {
		type procurementRefundRow struct {
			LocalOrderID           uint    `gorm:"column:local_order_id"`
			Status                 string  `gorm:"column:status"`
			UpstreamAmount         float64 `gorm:"column:upstream_amount"`
			UpstreamRefundedAmount float64 `gorm:"column:upstream_refunded_amount"`
			ExchangeRate           float64 `gorm:"column:exchange_rate"`
		}
		procRows := make([]procurementRefundRow, 0)
		if err := r.db.Model(&procurementdomain.Order{}).
			Select(`
				procurement_orders.local_order_id as local_order_id,
				procurement_orders.status as status,
				procurement_orders.upstream_amount as upstream_amount,
				procurement_orders.upstream_refunded_amount as upstream_refunded_amount,
				COALESCE(site_connections.exchange_rate, 0) as exchange_rate
			`).
			Joins("LEFT JOIN site_connections ON site_connections.id = procurement_orders.connection_id AND site_connections.deleted_at IS NULL").
			Where("procurement_orders.deleted_at IS NULL AND procurement_orders.local_order_id IN ?", allFamilyOrderIDs).
			Scan(&procRows).Error; err != nil {
			return nil, err
		}
		for _, proc := range procRows {
			rate := proc.ExchangeRate
			if rate <= 0 {
				rate = 1
			}
			status := strings.ToLower(strings.TrimSpace(proc.Status))
			switch {
			case proc.UpstreamRefundedAmount > 0:
				upstreamRefundLocalByLocalOrder[proc.LocalOrderID] += proc.UpstreamRefundedAmount * rate
				resolvedByUpstream[proc.LocalOrderID] = true
			case status == constants.ProcurementStatusRefunded:
				amt := proc.UpstreamAmount * rate
				if amt <= 0 {
					amt = orderItemCostByOrderID[proc.LocalOrderID]
				}
				upstreamRefundLocalByLocalOrder[proc.LocalOrderID] += amt
				resolvedByUpstream[proc.LocalOrderID] = true
			case status == constants.ProcurementStatusPartiallyRefunded:
				// 历史部分退款尚未同步精确金额时，保持回退到按本地退款比例冲回（受开关控制）
			case status != constants.ProcurementStatusFailed && status != constants.ProcurementStatusRejected && status != constants.ProcurementStatusCanceled:
				resolvedByUpstream[proc.LocalOrderID] = true
			}
		}
	}

	adjustments := make([]refundAdjustmentRow, 0, len(refundRows))
	for _, row := range refundRows {
		adjustment := refundAdjustmentRow{
			Day:                row.Day,
			RefundAmount:       row.RefundAmount,
			PaymentFeeRefunded: row.PaymentFeeRefunded,
		}
		if costOverriddenByOrderID[row.OrderID] {
			adjustments = append(adjustments, adjustment)
			continue
		}
		nonProcurementCostBasis := 0.0
		exactUpstreamRefund := 0.0
		for _, memberOrderID := range familyOrdersByRefundOrderID[row.OrderID] {
			if resolvedByUpstream[memberOrderID] {
				exactUpstreamRefund += upstreamRefundLocalByLocalOrder[memberOrderID]
			} else {
				nonProcurementCostBasis += orderItemCostByOrderID[memberOrderID]
			}
		}
		orderTotal := orderTotalByID[row.OrderID]
		if orderTotal > 0 && row.RefundAmount > 0 && nonProcurementCostBasis > 0 {
			adjustment.RefundedCost = nonProcurementCostBasis * row.RefundAmount / orderTotal
		}
		if exactUpstreamRefund > 0 && row.RefundAmount > 0 {
			denom := totalRefundedByOrderID[row.OrderID]
			if denom <= 0 {
				denom = row.RefundAmount
			}
			adjustment.ProcurementRefundedCost = exactUpstreamRefund * row.RefundAmount / denom
		}
		adjustments = append(adjustments, adjustment)
	}
	return adjustments, nil
}

// GetProfitOverview 获取利润总览统计
func (r *Store) GetProfitOverview(startAt, endAt time.Time) (dashboard.ProfitOverviewRow, error) {
	result := dashboard.ProfitOverviewRow{}
	timeWhere, timeArgs := timeRangeQuery(r.db, "orders.created_at", startAt, endAt)
	args := append(append([]interface{}{}, timeArgs...), profitOrderStatuses())
	if err := r.applyOrderExclusion(
		r.db.Model(&orderdomain.OrderItem{}).
			Select(`
				COALESCE(SUM(order_items.total_price - order_items.coupon_discount), 0) as total_revenue,
				COALESCE(SUM(CASE WHEN COALESCE(parent_orders.manual_cost_override, orders.manual_cost_override) IS NULL THEN order_items.cost_price * order_items.quantity ELSE 0 END), 0) as total_cost
			`).
			Joins("JOIN orders ON orders.id = order_items.order_id").
			Joins("LEFT JOIN orders parent_orders ON parent_orders.id = orders.parent_id AND parent_orders.deleted_at IS NULL").
			Where("order_items.deleted_at IS NULL AND orders.deleted_at IS NULL AND "+timeWhere+" AND orders.status IN ?", args...),
		"orders",
	).Scan(&result).Error; err != nil {
		return result, err
	}
	var overriddenCost float64
	overrideArgs := append(append([]interface{}{}, timeArgs...), profitOrderStatuses())
	if err := r.applyOrderExclusion(
		r.db.Model(&orderdomain.Order{}).
			Select("COALESCE(SUM(orders.manual_cost_override), 0)").
			Where("orders.deleted_at IS NULL AND orders.parent_id IS NULL AND orders.manual_cost_override IS NOT NULL AND "+timeWhere+" AND orders.status IN ?", overrideArgs...),
		"orders",
	).Scan(&overriddenCost).Error; err != nil {
		return result, err
	}
	result.TotalCost += overriddenCost

	refundAdjustments, err := r.getRefundAdjustments(startAt, endAt)
	if err != nil {
		return result, err
	}
	paymentFeeRefunded := 0.0
	for _, adjustment := range refundAdjustments {
		result.TotalRevenue -= adjustment.RefundAmount
		result.RefundedCost += adjustment.RefundedCost
		result.ProcurementRefundedCost += adjustment.ProcurementRefundedCost
		paymentFeeRefunded += adjustment.PaymentFeeRefunded
	}
	paymentTimeWhere, paymentTimeArgs := timeRangeQuery(r.db, "created_at", startAt, endAt)
	paymentArgs := append(paymentTimeArgs, constants.PaymentStatusSuccess, constants.PaymentProviderWallet, constants.PaymentFeePolicyMerchantAbsorbed)
	if err := r.applyPaymentExclusion(
		r.db.Model(&paymentdomain.Payment{}).
			Select("COALESCE(SUM(fee_amount), 0)").
			Where("deleted_at IS NULL AND "+paymentTimeWhere+" AND status = ? AND provider_type <> ? AND fee_policy = ?", paymentArgs...),
	).Scan(&result.PaymentFee).Error; err != nil {
		return result, err
	}
	result.PaymentFee -= paymentFeeRefunded
	return result, nil
}

// GetProfitTrends 获取利润趋势
func (r *Store) GetProfitTrends(startAt, endAt time.Time) ([]dashboard.ProfitTrendRow, error) {
	orderDayExpr := dateGroupExpr(r.db, "orders.created_at", startAt.Location(), startAt)

	rows := make([]dashboard.ProfitTrendRow, 0)
	timeWhere, timeArgs := timeRangeQuery(r.db, "orders.created_at", startAt, endAt)
	args := append(append([]interface{}{}, timeArgs...), profitOrderStatuses())
	if err := r.applyOrderExclusion(
		r.db.Model(&orderdomain.OrderItem{}).Select(fmt.Sprintf(`
			%s as day,
			COALESCE(SUM(order_items.total_price - order_items.coupon_discount), 0) as revenue,
			COALESCE(SUM(CASE WHEN COALESCE(parent_orders.manual_cost_override, orders.manual_cost_override) IS NULL THEN order_items.cost_price * order_items.quantity ELSE 0 END), 0) as cost
		`, orderDayExpr)).
			Joins("JOIN orders ON orders.id = order_items.order_id").
			Joins("LEFT JOIN orders parent_orders ON parent_orders.id = orders.parent_id AND parent_orders.deleted_at IS NULL").
			Where("order_items.deleted_at IS NULL AND orders.deleted_at IS NULL AND "+timeWhere+" AND orders.status IN ?", args...),
		"orders",
	).Group(orderDayExpr).
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	type overriddenCostTrendRow struct {
		Day  string
		Cost float64 `gorm:"column:cost"`
	}
	overriddenCostRows := make([]overriddenCostTrendRow, 0)
	overrideArgs := append(append([]interface{}{}, timeArgs...), profitOrderStatuses())
	if err := r.applyOrderExclusion(
		r.db.Model(&orderdomain.Order{}).
			Select(fmt.Sprintf(`
				%s as day,
				COALESCE(SUM(orders.manual_cost_override), 0) as cost
			`, orderDayExpr)).
			Where("orders.deleted_at IS NULL AND orders.parent_id IS NULL AND orders.manual_cost_override IS NOT NULL AND "+timeWhere+" AND orders.status IN ?", overrideArgs...),
		"orders",
	).Group(orderDayExpr).
		Scan(&overriddenCostRows).Error; err != nil {
		return nil, err
	}

	refundRows, err := r.getRefundAdjustments(startAt, endAt)
	if err != nil {
		return nil, err
	}

	type paymentFeeTrendRow struct {
		Day        string
		PaymentFee float64 `gorm:"column:payment_fee"`
	}
	paymentFeeRows := make([]paymentFeeTrendRow, 0)
	paymentFeeDayExpr := dateGroupExpr(r.db, "payments.created_at", startAt.Location(), startAt)
	paymentTimeWhere, paymentTimeArgs := timeRangeQuery(r.db, "created_at", startAt, endAt)
	paymentArgs := append(paymentTimeArgs, constants.PaymentStatusSuccess, constants.PaymentProviderWallet, constants.PaymentFeePolicyMerchantAbsorbed)
	if err := r.applyPaymentExclusion(
		r.db.Model(&paymentdomain.Payment{}).
			Select(fmt.Sprintf(`
				%s as day,
				COALESCE(SUM(fee_amount), 0) as payment_fee
			`, paymentFeeDayExpr)).
			Where("deleted_at IS NULL AND "+paymentTimeWhere+" AND status = ? AND provider_type <> ? AND fee_policy = ?", paymentArgs...),
	).Group(paymentFeeDayExpr).
		Scan(&paymentFeeRows).Error; err != nil {
		return nil, err
	}

	byDay := make(map[string]dashboard.ProfitTrendRow, len(rows)+len(overriddenCostRows)+len(refundRows))
	for _, row := range rows {
		byDay[row.Day] = row
	}
	for _, costRow := range overriddenCostRows {
		day := strings.TrimSpace(costRow.Day)
		if day == "" {
			continue
		}
		row := byDay[day]
		row.Day = day
		row.Cost += costRow.Cost
		byDay[day] = row
	}
	for _, refundRow := range refundRows {
		day := refundRow.Day
		if day == "" {
			continue
		}
		row := byDay[day]
		row.Day = day
		row.Revenue -= refundRow.RefundAmount
		row.RefundedCost += refundRow.RefundedCost
		row.ProcurementRefundedCost += refundRow.ProcurementRefundedCost
		row.PaymentFee -= refundRow.PaymentFeeRefunded
		byDay[day] = row
	}
	for _, paymentFeeRow := range paymentFeeRows {
		day := strings.TrimSpace(paymentFeeRow.Day)
		if day == "" {
			continue
		}
		row := byDay[day]
		row.Day = day
		row.PaymentFee += paymentFeeRow.PaymentFee
		byDay[day] = row
	}

	merged := make([]dashboard.ProfitTrendRow, 0, len(byDay))
	for _, row := range byDay {
		merged = append(merged, row)
	}
	sort.Slice(merged, func(i, j int) bool {
		return merged[i].Day < merged[j].Day
	})
	return merged, nil
}
