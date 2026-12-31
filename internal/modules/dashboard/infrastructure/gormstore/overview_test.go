package gormstore

import (
	"testing"
	"time"

	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"
	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	paymentdomain "github.com/dujiao-next/internal/modules/payment/domain"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/shared/money"

	"github.com/shopspring/decimal"
)

func TestGetOverviewUsesOrderCreationWindowForPaidGMV(t *testing.T) {
	repo, db := setupDashboardRepositoryTest(t)
	now := time.Now().UTC().Truncate(time.Second)

	paidOutsideWindow := now.Add(24 * time.Hour)
	inWindowOrder := &orderdomain.Order{
		OrderNo:        "DJ-GMV-IN-WINDOW",
		UserID:         1,
		Status:         constants.OrderStatusPaid,
		Currency:       "CNY",
		OriginalAmount: money.FromDecimal(decimal.NewFromInt(100)),
		DiscountAmount: money.FromDecimal(decimal.Zero),
		TotalAmount:    money.FromDecimal(decimal.NewFromInt(100)),
		CreatedAt:      now,
		PaidAt:         &paidOutsideWindow,
	}
	if err := db.Create(inWindowOrder).Error; err != nil {
		t.Fatalf("create in-window order failed: %v", err)
	}

	paidInsideWindow := now
	outOfWindowOrder := &orderdomain.Order{
		OrderNo:        "DJ-GMV-OUT-WINDOW",
		UserID:         1,
		Status:         constants.OrderStatusPaid,
		Currency:       "CNY",
		OriginalAmount: money.FromDecimal(decimal.NewFromInt(60)),
		DiscountAmount: money.FromDecimal(decimal.Zero),
		TotalAmount:    money.FromDecimal(decimal.NewFromInt(60)),
		CreatedAt:      now.Add(-48 * time.Hour),
		PaidAt:         &paidInsideWindow,
	}
	if err := db.Create(outOfWindowOrder).Error; err != nil {
		t.Fatalf("create out-of-window order failed: %v", err)
	}

	deletedAt := now.Add(time.Minute)
	deletedInWindowOrder := &orderdomain.Order{
		OrderNo:        "DJ-GMV-DELETED-IN-WINDOW",
		UserID:         1,
		Status:         constants.OrderStatusPaid,
		Currency:       "CNY",
		OriginalAmount: money.FromDecimal(decimal.NewFromInt(999)),
		DiscountAmount: money.FromDecimal(decimal.Zero),
		TotalAmount:    money.FromDecimal(decimal.NewFromInt(999)),
		CreatedAt:      now,
		PaidAt:         &paidInsideWindow,
		DeletedAt:      &deletedAt,
	}
	if err := db.Create(deletedInWindowOrder).Error; err != nil {
		t.Fatalf("create deleted in-window order failed: %v", err)
	}

	overview, err := repo.GetOverview(now.Add(-time.Hour), now.Add(time.Hour))
	if err != nil {
		t.Fatalf("get overview failed: %v", err)
	}
	if overview.GMVPaid != 100 {
		t.Fatalf("gmv paid want 100 got %.2f", overview.GMVPaid)
	}
}

func TestDashboardExcludesConfiguredUserEmails(t *testing.T) {
	repo, db := setupDashboardRepositoryTest(t)
	now := time.Now().UTC().Truncate(time.Second)

	excludedUser := &userdomain.User{
		Email:        "Excluded.User@Example.com",
		PasswordHash: "x",
	}
	if err := db.Create(excludedUser).Error; err != nil {
		t.Fatalf("create excluded user failed: %v", err)
	}
	normalUser := &userdomain.User{
		Email:        "buyer@example.com",
		PasswordHash: "x",
	}
	if err := db.Create(normalUser).Error; err != nil {
		t.Fatalf("create normal user failed: %v", err)
	}

	category := createDashboardCategory(t, db, "exclude-cat")
	product := &productdomain.Product{
		CategoryID:      category.ID,
		Slug:            "exclude-prod",
		TitleJSON:       jsonmap.JSON{"zh-CN": "测试商品"},
		PriceAmount:     money.FromDecimal(decimal.NewFromInt(100)),
		FulfillmentType: constants.FulfillmentTypeManual,
		IsActive:        true,
	}
	if err := db.Create(product).Error; err != nil {
		t.Fatalf("create product failed: %v", err)
	}

	channel := &paymentdomain.PaymentChannel{
		Name:            "支付宝",
		ProviderType:    constants.PaymentProviderOfficial,
		ChannelType:     constants.PaymentChannelTypeAlipay,
		InteractionMode: constants.PaymentInteractionRedirect,
		FeeRate:         money.FromDecimal(decimal.Zero),
		IsActive:        true,
	}
	if err := db.Create(channel).Error; err != nil {
		t.Fatalf("create payment channel failed: %v", err)
	}

	createOrderWithItem := func(orderNo string, userID uint, guestEmail, status string, amount, cost int64) *orderdomain.Order {
		t.Helper()
		order := &orderdomain.Order{
			OrderNo:        orderNo,
			UserID:         userID,
			GuestEmail:     guestEmail,
			Status:         status,
			Currency:       "CNY",
			OriginalAmount: money.FromDecimal(decimal.NewFromInt(amount)),
			DiscountAmount: money.FromDecimal(decimal.Zero),
			TotalAmount:    money.FromDecimal(decimal.NewFromInt(amount)),
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		if err := db.Create(order).Error; err != nil {
			t.Fatalf("create order %s failed: %v", orderNo, err)
		}
		item := &orderdomain.OrderItem{
			OrderID:         order.ID,
			ProductID:       product.ID,
			TitleJSON:       jsonmap.JSON{"zh-CN": "测试商品"},
			UnitPrice:       money.FromDecimal(decimal.NewFromInt(amount)),
			CostPrice:       money.FromDecimal(decimal.NewFromInt(cost)),
			Quantity:        1,
			TotalPrice:      money.FromDecimal(decimal.NewFromInt(amount)),
			CouponDiscount:  money.FromDecimal(decimal.Zero),
			FulfillmentType: constants.FulfillmentTypeManual,
			CreatedAt:       now,
			UpdatedAt:       now,
		}
		if err := db.Create(item).Error; err != nil {
			t.Fatalf("create order item %s failed: %v", orderNo, err)
		}
		return order
	}

	createPayment := func(orderID uint, status string, amount, fee int64) {
		t.Helper()
		payment := &paymentdomain.Payment{
			OrderID:         orderID,
			ChannelID:       channel.ID,
			ProviderType:    constants.PaymentProviderOfficial,
			ChannelType:     constants.PaymentChannelTypeAlipay,
			InteractionMode: constants.PaymentInteractionRedirect,
			Amount:          money.FromDecimal(decimal.NewFromInt(amount)),
			FeeRate:         money.FromDecimal(decimal.Zero),
			FeeAmount:       money.FromDecimal(decimal.NewFromInt(fee)),
			FeePolicy:       constants.PaymentFeePolicyMerchantAbsorbed,
			Currency:        "CNY",
			Status:          status,
			CreatedAt:       now,
			UpdatedAt:       now,
		}
		if err := db.Create(payment).Error; err != nil {
			t.Fatalf("create payment for order %d failed: %v", orderID, err)
		}
	}

	createRefund := func(orderID, userID uint, amount int64) {
		t.Helper()
		record := &orderdomain.OrderRefundRecord{
			UserID:    userID,
			OrderID:   orderID,
			Type:      constants.OrderRefundTypeManual,
			Amount:    money.FromDecimal(decimal.NewFromInt(amount)),
			Currency:  "CNY",
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err := db.Create(record).Error; err != nil {
			t.Fatalf("create refund for order %d failed: %v", orderID, err)
		}
	}

	// 1. 注册排除用户的已支付订单 + 退款 + 待支付订单 + 失败支付
	excludedPaid := createOrderWithItem("DJ-EXCL-USER-PAID", excludedUser.ID, "", constants.OrderStatusPaid, 100, 40)
	createPayment(excludedPaid.ID, constants.PaymentStatusSuccess, 100, 5)
	createRefund(excludedPaid.ID, excludedUser.ID, 20)

	excludedPending := createOrderWithItem("DJ-EXCL-USER-PENDING", excludedUser.ID, "", constants.OrderStatusPendingPayment, 50, 10)
	createPayment(excludedPending.ID, constants.PaymentStatusFailed, 50, 0)

	// 2. 游客排除邮箱的已支付订单
	excludedGuest := createOrderWithItem("DJ-EXCL-GUEST-PAID", 0, "EXCLUDED.USER@EXAMPLE.COM", constants.OrderStatusPaid, 80, 30)
	createPayment(excludedGuest.ID, constants.PaymentStatusSuccess, 80, 3)

	// 3. 正常注册用户的已支付订单 + 退款
	normalPaid := createOrderWithItem("DJ-NORMAL-PAID", normalUser.ID, "", constants.OrderStatusPaid, 200, 60)
	createPayment(normalPaid.ID, constants.PaymentStatusSuccess, 200, 4)
	createRefund(normalPaid.ID, normalUser.ID, 10)

	startAt := now.Add(-time.Hour)
	endAt := now.Add(time.Hour)

	unscopedOverview, err := repo.GetOverview(startAt, endAt)
	if err != nil {
		t.Fatalf("get unscoped overview failed: %v", err)
	}
	if unscopedOverview.OrdersTotal != 4 || unscopedOverview.GMVPaid != 380 {
		t.Fatalf("unexpected unscoped overview: %+v", unscopedOverview)
	}

	scoped := repo.WithExcludedUserEmails([]string{"excluded.user@example.com"})

	overview, err := scoped.GetOverview(startAt, endAt)
	if err != nil {
		t.Fatalf("get scoped overview failed: %v", err)
	}
	if overview.OrdersTotal != 1 || overview.PaidOrders != 1 || overview.PendingPaymentOrders != 0 || overview.GMVPaid != 200 {
		t.Fatalf("unexpected scoped order overview: %+v", overview)
	}
	if overview.PaymentsTotal != 1 || overview.PaymentsSuccess != 1 || overview.PaymentsFailed != 0 {
		t.Fatalf("unexpected scoped payment overview: %+v", overview)
	}

	alertCounts, err := scoped.GetPaymentOrderAlertCounts(startAt, endAt)
	if err != nil {
		t.Fatalf("get scoped alert counts failed: %v", err)
	}
	if alertCounts.PendingPaymentOrders != 0 || alertCounts.PaymentsFailed != 0 {
		t.Fatalf("unexpected scoped alert counts: %+v", alertCounts)
	}

	orderTrends, err := scoped.GetOrderTrends(startAt, endAt)
	if err != nil {
		t.Fatalf("get scoped order trends failed: %v", err)
	}
	if len(orderTrends) != 1 || orderTrends[0].OrdersTotal != 1 || orderTrends[0].OrdersPaid != 1 {
		t.Fatalf("unexpected scoped order trends: %+v", orderTrends)
	}

	paymentTrends, err := scoped.GetPaymentTrends(startAt, endAt)
	if err != nil {
		t.Fatalf("get scoped payment trends failed: %v", err)
	}
	if len(paymentTrends) != 1 || paymentTrends[0].PaymentsSuccess != 1 || paymentTrends[0].PaymentsFailed != 0 || paymentTrends[0].GMVPaid != 200 {
		t.Fatalf("unexpected scoped payment trends: %+v", paymentTrends)
	}

	profitOverview, err := scoped.GetProfitOverview(startAt, endAt)
	if err != nil {
		t.Fatalf("get scoped profit overview failed: %v", err)
	}
	if profitOverview.TotalRevenue != 190 || profitOverview.TotalCost != 60 || profitOverview.PaymentFee != 4 {
		t.Fatalf("unexpected scoped profit overview: %+v", profitOverview)
	}

	profitTrends, err := scoped.GetProfitTrends(startAt, endAt)
	if err != nil {
		t.Fatalf("get scoped profit trends failed: %v", err)
	}
	if len(profitTrends) != 1 || profitTrends[0].Revenue != 190 || profitTrends[0].Cost != 60 || profitTrends[0].PaymentFee != 4 {
		t.Fatalf("unexpected scoped profit trends: %+v", profitTrends)
	}

	topProducts, err := scoped.GetTopProducts(startAt, endAt, 5)
	if err != nil {
		t.Fatalf("get scoped top products failed: %v", err)
	}
	if len(topProducts) != 1 || topProducts[0].PaidOrders != 1 || topProducts[0].Quantity != 1 || topProducts[0].PaidAmount != 200 || topProducts[0].TotalCost != 60 {
		t.Fatalf("unexpected scoped top products: %+v", topProducts)
	}

	topChannels, err := scoped.GetTopChannels(startAt, endAt, 5)
	if err != nil {
		t.Fatalf("get scoped top channels failed: %v", err)
	}
	if len(topChannels) != 1 || topChannels[0].SuccessCount != 1 || topChannels[0].FailedCount != 0 || topChannels[0].SuccessAmount != 200 {
		t.Fatalf("unexpected scoped top channels: %+v", topChannels)
	}
}
