package application_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/dujiao-next/internal/constants"
	fulfillmentdomain "github.com/dujiao-next/internal/modules/fulfillment/domain"
	. "github.com/dujiao-next/internal/modules/order/application"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	ordergormstore "github.com/dujiao-next/internal/modules/order/infrastructure/gormstore"
	"github.com/dujiao-next/internal/shared/money"
	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

func TestUpdateOrderAdminMeta(t *testing.T) {
	dsn := fmt.Sprintf("file:order_service_admin_meta_%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	if err := db.AutoMigrate(&orderdomain.Order{}, &orderdomain.OrderItem{}, &fulfillmentdomain.Fulfillment{}); err != nil {
		t.Fatalf("auto migrate failed: %v", err)
	}
	now := time.Now()
	parent := &orderdomain.Order{OrderNo: "META-PARENT", Status: constants.OrderStatusPartiallyRefunded, Currency: "CNY", TotalAmount: money.FromDecimal(decimal.NewFromInt(370)), CreatedAt: now, UpdatedAt: now}
	if err := db.Create(parent).Error; err != nil {
		t.Fatalf("create parent failed: %v", err)
	}
	child := &orderdomain.Order{OrderNo: "META-PARENT-01", ParentID: &parent.ID, Status: constants.OrderStatusPartiallyRefunded, Currency: "CNY", TotalAmount: money.FromDecimal(decimal.NewFromInt(370)), CreatedAt: now, UpdatedAt: now}
	if err := db.Create(child).Error; err != nil {
		t.Fatalf("create child failed: %v", err)
	}

	svc := NewOrderService(OrderServiceOptions{OrderStore: ordergormstore.New(db, "test-guest-credential-secret-with-32-bytes")})

	// 1. Set remark and positive cost override
	cost235 := money.FromDecimal(decimal.RequireFromString("235.005"))
	updated, err := svc.UpdateOrderAdminMeta(parent.ID, UpdateOrderAdminMetaInput{
		AdminRemark:        "  改自发账号成交，成本235  ",
		ManualCostOverride: &cost235,
	})
	if err != nil {
		t.Fatalf("set admin meta failed: %v", err)
	}
	if updated.AdminRemark != "改自发账号成交，成本235" {
		t.Fatalf("admin_remark = %q", updated.AdminRemark)
	}
	if updated.ManualCostOverride == nil || updated.ManualCostOverride.String() != "235.01" {
		t.Fatalf("manual_cost_override = %v, want 235.01", updated.ManualCostOverride)
	}

	// 2. Set zero cost override
	zero := money.FromDecimal(decimal.Zero)
	updated, err = svc.UpdateOrderAdminMeta(parent.ID, UpdateOrderAdminMetaInput{
		AdminRemark:        "零成本补单",
		ManualCostOverride: &zero,
	})
	if err != nil {
		t.Fatalf("set zero override failed: %v", err)
	}
	if updated.ManualCostOverride == nil || updated.ManualCostOverride.String() != "0.00" {
		t.Fatalf("manual_cost_override = %v, want 0.00", updated.ManualCostOverride)
	}

	// 3. Clear cost override to nil
	updated, err = svc.UpdateOrderAdminMeta(parent.ID, UpdateOrderAdminMetaInput{
		AdminRemark:        "",
		ManualCostOverride: nil,
	})
	if err != nil {
		t.Fatalf("clear override failed: %v", err)
	}
	if updated.AdminRemark != "" {
		t.Fatalf("expected empty admin_remark, got %q", updated.AdminRemark)
	}
	if updated.ManualCostOverride != nil {
		t.Fatalf("expected nil manual_cost_override, got %v", updated.ManualCostOverride)
	}

	// 4. Reject negative cost override
	neg := money.FromDecimal(decimal.NewFromInt(-1))
	if _, err := svc.UpdateOrderAdminMeta(parent.ID, UpdateOrderAdminMetaInput{ManualCostOverride: &neg}); err != ErrInvalidOrderAmount {
		t.Fatalf("negative override error = %v, want %v", err, ErrInvalidOrderAmount)
	}

	// 5. Reject child order
	if _, err := svc.UpdateOrderAdminMeta(child.ID, UpdateOrderAdminMetaInput{AdminRemark: "nope"}); err != ErrOrderStatusInvalid {
		t.Fatalf("child order error = %v, want %v", err, ErrOrderStatusInvalid)
	}
}
