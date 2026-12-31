package gormstore

import (
	"fmt"
	"strings"
	"time"

	paymentdomain "github.com/dujiao-next/internal/modules/payment/domain"

	"github.com/dujiao-next/internal/constants"
	dashboard "github.com/dujiao-next/internal/modules/dashboard/contract"

	"gorm.io/gorm"
)

// Store is the GORM adapter for dashboard persistence ports.
type Store struct {
	db                 *gorm.DB
	excludedUserEmails []string
}

func New(db *gorm.DB) *Store {
	return &Store{db: db}
}

// WithExcludedUserEmails 返回绑定了统计排除邮箱列表的只读视图。
func (r *Store) WithExcludedUserEmails(emails []string) dashboard.Repository {
	if r == nil {
		return nil
	}
	return &Store{
		db:                 r.db,
		excludedUserEmails: normalizeExcludedUserEmails(emails),
	}
}

func normalizeExcludedUserEmails(emails []string) []string {
	if len(emails) == 0 {
		return nil
	}
	result := make([]string, 0, len(emails))
	seen := make(map[string]struct{}, len(emails))
	for _, raw := range emails {
		email := strings.ToLower(strings.TrimSpace(raw))
		if email == "" {
			continue
		}
		if _, exists := seen[email]; exists {
			continue
		}
		seen[email] = struct{}{}
		result = append(result, email)
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

func excludedOrderOwnerPredicate(alias string) string {
	return fmt.Sprintf(
		"(COALESCE(LOWER(%s.guest_email), '') IN ? OR (COALESCE(%s.user_id, 0) > 0 AND EXISTS (SELECT 1 FROM users WHERE users.id = %s.user_id AND LOWER(users.email) IN ?)))",
		alias, alias, alias,
	)
}

func (r *Store) applyOrderExclusion(q *gorm.DB, table string) *gorm.DB {
	if r == nil || len(r.excludedUserEmails) == 0 {
		return q
	}
	if table == "" {
		table = "orders"
	}
	ownMatch := excludedOrderOwnerPredicate(table)
	parentMatch := excludedOrderOwnerPredicate("excluded_parent")
	clause := fmt.Sprintf(
		"NOT %s AND NOT (%s.parent_id IS NOT NULL AND EXISTS (SELECT 1 FROM orders AS excluded_parent WHERE excluded_parent.id = %s.parent_id AND %s))",
		ownMatch, table, table, parentMatch,
	)
	return q.Where(
		clause,
		r.excludedUserEmails,
		r.excludedUserEmails,
		r.excludedUserEmails,
		r.excludedUserEmails,
	)
}

func (r *Store) applyPaymentExclusion(q *gorm.DB) *gorm.DB {
	if r == nil || len(r.excludedUserEmails) == 0 {
		return q
	}
	orderMatch := excludedOrderOwnerPredicate("excluded_order")
	parentMatch := excludedOrderOwnerPredicate("excluded_parent")
	clause := fmt.Sprintf(
		"NOT (payments.order_id > 0 AND EXISTS (SELECT 1 FROM orders AS excluded_order WHERE excluded_order.id = payments.order_id AND (%s OR (excluded_order.parent_id IS NOT NULL AND EXISTS (SELECT 1 FROM orders AS excluded_parent WHERE excluded_parent.id = excluded_order.parent_id AND %s)))))",
		orderMatch, parentMatch,
	)
	return q.Where(
		clause,
		r.excludedUserEmails,
		r.excludedUserEmails,
		r.excludedUserEmails,
		r.excludedUserEmails,
	)
}

func (r *Store) applyRefundExclusion(q *gorm.DB) *gorm.DB {
	if r == nil || len(r.excludedUserEmails) == 0 {
		return q
	}
	orderMatch := excludedOrderOwnerPredicate("excluded_order")
	parentMatch := excludedOrderOwnerPredicate("excluded_parent")
	clause := fmt.Sprintf(
		"NOT EXISTS (SELECT 1 FROM orders AS excluded_order WHERE excluded_order.id = order_refund_records.order_id AND (%s OR (excluded_order.parent_id IS NOT NULL AND EXISTS (SELECT 1 FROM orders AS excluded_parent WHERE excluded_parent.id = excluded_order.parent_id AND %s))))",
		orderMatch, parentMatch,
	)
	return q.Where(
		clause,
		r.excludedUserEmails,
		r.excludedUserEmails,
		r.excludedUserEmails,
		r.excludedUserEmails,
	)
}

func paidOrderStatuses() []string {
	return []string{
		constants.OrderStatusPaid,
		constants.OrderStatusFulfilling,
		constants.OrderStatusPartiallyDelivered,
		constants.OrderStatusPartiallyRefunded,
		constants.OrderStatusDelivered,
		constants.OrderStatusCompleted,
	}
}

func onlinePaymentBase(db *gorm.DB, startAt, endAt time.Time) *gorm.DB {
	timeWhere, timeArgs := timeRangeQuery(db, "payments.created_at", startAt, endAt)
	args := append(timeArgs, constants.PaymentProviderWallet)
	return db.Model(&paymentdomain.Payment{}).
		Where("payments.deleted_at IS NULL").
		Where(timeWhere+" AND payments.provider_type <> ?", args...)
}

var _ dashboard.Repository = (*Store)(nil)
