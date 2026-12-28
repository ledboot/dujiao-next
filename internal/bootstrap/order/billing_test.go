package orderwiring

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/constants"
	coupondomain "github.com/dujiao-next/internal/modules/coupon/domain"
	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"
	notificationsmtp "github.com/dujiao-next/internal/modules/notification/infrastructure/smtp"
	orderapp "github.com/dujiao-next/internal/modules/order/application"
	ordercontract "github.com/dujiao-next/internal/modules/order/contract"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	ordertransport "github.com/dujiao-next/internal/modules/order/transport/http"
	orderpresenter "github.com/dujiao-next/internal/modules/order/transport/presenter"
	paymentdomain "github.com/dujiao-next/internal/modules/payment/domain"
	procurementcontract "github.com/dujiao-next/internal/modules/procurement/contract"
	procurementdomain "github.com/dujiao-next/internal/modules/procurement/domain"
	promotiondomain "github.com/dujiao-next/internal/modules/promotion/domain"
	settingsmessaging "github.com/dujiao-next/internal/modules/settings/schema/messaging"
	siteconnectiondomain "github.com/dujiao-next/internal/modules/siteconnection/domain"
	"github.com/dujiao-next/internal/shared/mailbrand"
	"github.com/dujiao-next/internal/shared/money"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"testing"
	"time"
)

func billingMoney(s string) money.Amount { return money.FromDecimal(decimal.RequireFromString(s)) }

type adminBillingOrderStore struct {
	ordercontract.Store
	orders []orderdomain.Order
}

func (s adminBillingOrderStore) ListAdmin(ordercontract.ListFilter) ([]orderdomain.Order, int64, error) {
	return s.orders, 42, nil
}

func TestAdminOrderListIncludesBillingSnapshots(t *testing.T) {
	now := time.Now()
	store := adminBillingOrderStore{orders: []orderdomain.Order{{ID: 1, Status: constants.OrderStatusCompleted,
		TotalAmount: billingMoney("123.60"), PaidAt: &now}}}
	payments := billingStoreStub{payments: []paymentdomain.Payment{{OrderID: 1, Status: constants.PaymentStatusSuccess,
		FeePolicy: constants.PaymentFeePolicyCustomerSurcharge, FeeAmount: billingMoney("6"), TaxAmount: billingMoney("0.18")}}}
	adapter := orderAdminQueryAdapter{
		orders:  orderapp.NewOrderService(orderapp.OrderServiceOptions{OrderStore: store}),
		billing: orderBillingReader{payments: payments},
	}
	orders, total, err := adapter.ListOrdersForAdmin(ordertransport.OrderListFilter{UserID: 1})
	if err != nil || len(orders) != 1 || total != 42 {
		t.Fatalf("admin list: orders=%v total=%d err=%v", orders, total, err)
	}
	if orders[0].CustomerFeeAmount.StringFixed(2) != "6.00" || orders[0].PaymentTaxAmount.StringFixed(2) != "0.18" {
		t.Fatalf("admin list missing customer billing: %+v", orders[0])
	}
	if orders[0].TotalAmount.StringFixed(2) != "123.60" {
		t.Fatal("admin list changed settlement amount")
	}
	payments.err = errors.New("billing query failed")
	adapter.billing.payments = payments
	if _, _, err := adapter.ListOrdersForAdmin(ordertransport.OrderListFilter{}); err == nil {
		t.Fatal("admin list ignored billing query error")
	}
}

func TestOrderBillingIncludesFeeAndTaxWithoutChangingSettlement(t *testing.T) {
	now := time.Now()
	root := &orderdomain.Order{ID: 1, Currency: "CNY", TotalAmount: billingMoney("123.60"), TaxAmount: billingMoney("3.60"), OnlinePaidAmount: billingMoney("123.60"), PaidAt: &now,
		Children: []orderdomain.Order{
			{ID: 3, TotalAmount: billingMoney("82.40"), TaxAmount: billingMoney("2.40"), OnlinePaidAmount: billingMoney("82.40"), PaidAt: &now},
			{ID: 2, TotalAmount: billingMoney("41.20"), TaxAmount: billingMoney("1.20"), OnlinePaidAmount: billingMoney("41.20"), PaidAt: &now},
		}}
	payments := []paymentdomain.Payment{{ID: 10, OrderID: 1, Status: constants.PaymentStatusSuccess, Amount: billingMoney("129.78"), FeeAmount: billingMoney("6.00"), TaxAmount: billingMoney("0.18"), FeePolicy: constants.PaymentFeePolicyCustomerSurcharge},
		{ID: 11, OrderID: 1, Status: constants.PaymentStatusSuccess, FeeAmount: billingMoney("99"), ExceptionCode: "duplicate"},
		{ID: 12, OrderID: 1, Status: constants.PaymentStatusPending, FeeAmount: billingMoney("88")},
	}
	applyOrderBilling(root, payments, now)
	raw, err := json.Marshal(root)
	if err != nil {
		t.Fatal(err)
	}
	var adminView struct {
		Fee      money.Amount `json:"fee_amount"`
		FeeTax   money.Amount `json:"payment_tax_amount"`
		Children []struct {
			Fee money.Amount `json:"fee_amount"`
		} `json:"children"`
	}
	if err := json.Unmarshal(raw, &adminView); err != nil {
		t.Fatal(err)
	}
	if adminView.Fee.StringFixed(2) != "6.00" || adminView.FeeTax.StringFixed(2) != "0.18" || len(adminView.Children) != 2 {
		t.Fatalf("admin billing missing: %s", raw)
	}
	detail := orderpresenter.NewOrderDetail(root)
	if detail.PaidAmount.StringFixed(2) != "129.78" || detail.InvoiceTaxAmount.StringFixed(2) != "3.78" || detail.FeeAmount.StringFixed(2) != "6.00" || detail.OnlinePayableAmount.StringFixed(2) != "129.78" {
		t.Fatalf("parent billing %+v", detail)
	}
	fee, tax, paid := decimal.Zero, decimal.Zero, decimal.Zero
	for _, child := range detail.Children {
		fee = fee.Add(child.FeeAmount.Decimal)
		tax = tax.Add(child.InvoiceTaxAmount.Decimal)
		paid = paid.Add(child.PaidAmount.Decimal)
	}
	if fee.StringFixed(2) != "6.00" || tax.StringFixed(2) != "3.78" || paid.StringFixed(2) != "129.78" {
		t.Fatalf("children fee=%s tax=%s paid=%s", fee, tax, paid)
	}
	if root.TotalAmount.StringFixed(2) != "123.60" || root.TaxAmount.StringFixed(2) != "3.60" || root.OnlinePaidAmount.StringFixed(2) != "123.60" {
		t.Fatal("read model changed settlement bases")
	}
}

func TestOrderBillingPendingSelectionAndMerchantFees(t *testing.T) {
	now := time.Now()
	expired := now.Add(-time.Minute)
	future := now.Add(time.Minute)
	for _, policy := range []string{constants.PaymentFeePolicyCustomerSurcharge, constants.PaymentFeePolicyMerchantAbsorbed, ""} {
		t.Run(policy, func(t *testing.T) {
			root := &orderdomain.Order{ID: 1, Status: constants.OrderStatusPendingPayment, TotalAmount: billingMoney("123.60"), TaxAmount: billingMoney("3.60")}
			payments := []paymentdomain.Payment{
				{ID: 1, OrderID: 1, Status: constants.PaymentStatusPending, FeePolicy: policy, FeeAmount: billingMoney("6"), TaxAmount: billingMoney("0.18"), ExpiredAt: &future},
				{ID: 2, OrderID: 1, Status: constants.PaymentStatusPending, FeeAmount: billingMoney("99"), SupersededAt: &now},
				{ID: 3, OrderID: 1, Status: constants.PaymentStatusPending, FeeAmount: billingMoney("99"), ExpiredAt: &expired},
				{ID: 4, OrderID: 2, Status: constants.PaymentStatusSuccess, FeeAmount: billingMoney("99")},
			}
			applyOrderBilling(root, payments, now)
			detail := orderpresenter.NewOrderDetail(root)
			want := "129.78"
			if policy == constants.PaymentFeePolicyMerchantAbsorbed {
				want = "123.60"
			}
			if detail.PayableAmount.StringFixed(2) != want || !detail.PaidAmount.Decimal.IsZero() {
				t.Fatalf("pending billing %+v", detail)
			}
		})
	}
}

type billingStoreStub struct {
	root     *orderdomain.Order
	payments []paymentdomain.Payment
	err      error
}

func (s billingStoreStub) GetByID(uint) (*orderdomain.Order, error) { return s.root, s.err }
func (s billingStoreStub) ListByOrderID(uint) ([]paymentdomain.Payment, error) {
	return s.payments, s.err
}
func (s billingStoreStub) ListBillingByOrderIDs(ids []uint) ([]paymentdomain.Payment, error) {
	var payments []paymentdomain.Payment
	for _, payment := range s.payments {
		for _, id := range ids {
			if payment.OrderID == id {
				payments = append(payments, payment)
				break
			}
		}
	}
	return payments, s.err
}
func TestOrderBillingDirectChildUsesParentAllocationAndPropagatesErrors(t *testing.T) {
	now := time.Now()
	parentID := uint(1)
	child := orderdomain.Order{ID: 2, ParentID: &parentID, TotalAmount: billingMoney("123.60"), TaxAmount: billingMoney("3.60"), PaidAt: &now}
	root := &orderdomain.Order{ID: 1, TotalAmount: billingMoney("123.60"), PaidAt: &now, Children: []orderdomain.Order{child}}
	store := billingStoreStub{root: root, payments: []paymentdomain.Payment{{ID: 1, OrderID: 1, Status: constants.PaymentStatusSuccess, FeePolicy: constants.PaymentFeePolicyCustomerSurcharge, FeeAmount: billingMoney("6"), TaxAmount: billingMoney("0.18")}}}
	got, err := (orderBillingReader{orders: store, payments: store}).enrich(&child, nil)
	if err != nil || orderpresenter.NewOrderDetail(got).PaidAmount.StringFixed(2) != "129.78" {
		t.Fatalf("direct child %+v, %v", got, err)
	}
	store.err = errors.New("database unavailable")
	if _, err := (orderBillingReader{orders: store, payments: store}).enrich(&child, nil); err == nil {
		t.Fatal("missing database error")
	}
}

func TestOrderBillingChildAllocationAbsorbsRounding(t *testing.T) {
	now := time.Now()
	root := &orderdomain.Order{ID: 1, TotalAmount: billingMoney("1.00"), Children: []orderdomain.Order{{ID: 2, TotalAmount: billingMoney("0.33")}, {ID: 3, TotalAmount: billingMoney("0.33")}, {ID: 4, TotalAmount: billingMoney("0.34")}}}
	applyOrderBilling(root, []paymentdomain.Payment{{OrderID: 1, Status: constants.PaymentStatusSuccess, FeePolicy: constants.PaymentFeePolicyCustomerSurcharge, FeeAmount: billingMoney("0.01"), TaxAmount: billingMoney("0.01")}}, now)
	fee, tax := decimal.Zero, decimal.Zero
	for _, child := range root.Children {
		fee = fee.Add(child.CustomerFeeAmount.Decimal)
		tax = tax.Add(child.PaymentTaxAmount.Decimal)
	}
	if fee.StringFixed(2) != "0.01" || tax.StringFixed(2) != "0.01" {
		t.Fatalf("rounding allocation fee=%s tax=%s", fee, tax)
	}
}

func TestCanceledOrderBillingPreservesLastQuoteAndInvoiceTax(t *testing.T) {
	now := time.Now()
	expired := now.Add(-time.Minute)
	for _, policy := range []string{constants.PaymentFeePolicyCustomerSurcharge, constants.PaymentFeePolicyLegacyCustomerSurcharge, "", constants.PaymentFeePolicyMerchantAbsorbed} {
		t.Run(policy, func(t *testing.T) {
			root := &orderdomain.Order{ID: 1, Status: constants.OrderStatusCanceled, Currency: "CNY", InvoiceRequested: true,
				TotalAmount: billingMoney("123.60"), TaxAmount: billingMoney("3.60"), OnlinePaidAmount: billingMoney("123.60"), CanceledAt: &now,
				Children: []orderdomain.Order{
					{ID: 3, Status: constants.OrderStatusCanceled, TotalAmount: billingMoney("82.40"), TaxAmount: billingMoney("2.40")},
					{ID: 2, Status: constants.OrderStatusCanceled, TotalAmount: billingMoney("41.20"), TaxAmount: billingMoney("1.20")},
				},
			}
			payments := []paymentdomain.Payment{
				{ID: 10, OrderID: 1, Status: constants.PaymentStatusExpired, FeePolicy: constants.PaymentFeePolicyCustomerSurcharge, FeeAmount: billingMoney("9"), TaxAmount: billingMoney("0.27"), QRCode: "old", SupersededAt: &expired},
				{ID: 11, OrderID: 1, Status: constants.PaymentStatusExpired, FeePolicy: policy, FeeAmount: billingMoney("6"), TaxAmount: billingMoney("0.18"), QRCode: "last-quote", ExpiredAt: &expired},
				{ID: 12, OrderID: 1, Status: constants.PaymentStatusFailed, FeeAmount: billingMoney("99"), QRCode: "failed"},
				{ID: 13, OrderID: 1, Status: constants.PaymentStatusExpired, FeeAmount: billingMoney("99")},
				{ID: 14, OrderID: 1, Status: constants.PaymentStatusSuccess, FeeAmount: billingMoney("99"), ExceptionCode: constants.PaymentExceptionClosedOrderSucceeded},
				{ID: 15, OrderID: 2, Status: constants.PaymentStatusExpired, FeeAmount: billingMoney("99"), QRCode: "another-order"},
			}
			// Apply to pending then canceled, proving the fee and tax do not disappear.
			root.Status = constants.OrderStatusPendingPayment
			payments[1].Status = constants.PaymentStatusPending
			payments[1].ExpiredAt = nil
			applyOrderBilling(root, payments, now)
			before := orderpresenter.NewOrderDetail(root)
			root.Status = constants.OrderStatusCanceled
			payments[1].Status = constants.PaymentStatusExpired
			payments[1].ExpiredAt = &expired
			applyOrderBilling(root, payments, now)
			detail := orderpresenter.NewOrderDetail(root)
			wantFee, wantTax, wantPayable := "6.00", "3.78", "129.78"
			if policy == constants.PaymentFeePolicyMerchantAbsorbed {
				wantFee, wantTax, wantPayable = "0.00", "3.60", "123.60"
			}
			if detail.FeeAmount.StringFixed(2) != wantFee || detail.InvoiceTaxAmount.StringFixed(2) != wantTax || detail.PayableAmount.StringFixed(2) != wantPayable {
				t.Fatalf("canceled amounts %+v", detail)
			}
			if !detail.PayableAmount.Decimal.Equal(before.PayableAmount.Decimal) || !detail.InvoiceTaxAmount.Decimal.Equal(before.InvoiceTaxAmount.Decimal) {
				t.Fatal("cancel changed the recorded quote")
			}
			if !detail.PaidAmount.Decimal.IsZero() || detail.PaidAt != nil || !detail.RefundedAmount.Decimal.IsZero() {
				t.Fatal("unpaid quote was reported as payment or refund")
			}
			fees, taxes, totals := decimal.Zero, decimal.Zero, decimal.Zero
			for _, child := range detail.Children {
				fees = fees.Add(child.FeeAmount.Decimal)
				taxes = taxes.Add(child.InvoiceTaxAmount.Decimal)
				totals = totals.Add(child.PayableAmount.Decimal)
				if !child.PaidAmount.Decimal.IsZero() {
					t.Fatal("unpaid child reported paid")
				}
			}
			if fees.StringFixed(2) != wantFee || taxes.StringFixed(2) != wantTax || totals.StringFixed(2) != wantPayable {
				t.Fatalf("child sums fee=%s tax=%s total=%s", fees, taxes, totals)
			}
			if root.TotalAmount.StringFixed(2) != "123.60" || root.TaxAmount.StringFixed(2) != "3.60" {
				t.Fatal("settlement changed")
			}
		})
	}
}

func TestCanceledOrderBillingChoosesLatestUsableQuote(t *testing.T) {
	now := time.Now()
	root := &orderdomain.Order{ID: 1, Status: constants.OrderStatusCanceled, TotalAmount: billingMoney("100")}
	payments := []paymentdomain.Payment{
		{ID: 2, OrderID: 1, Status: constants.PaymentStatusExpired, FeePolicy: constants.PaymentFeePolicyMerchantAbsorbed, FeeAmount: billingMoney("3"), PayURL: "last"},
		{ID: 1, OrderID: 1, Status: constants.PaymentStatusExpired, FeePolicy: constants.PaymentFeePolicyCustomerSurcharge, FeeAmount: billingMoney("6"), PayURL: "older"},
	}
	applyOrderBilling(root, payments, now)
	if !root.CustomerFeeAmount.Decimal.IsZero() {
		t.Fatal("older customer fee replaced newer merchant-paid quote")
	}
	applyOrderBilling(root, nil, now)
	if !root.CustomerFeeAmount.Decimal.IsZero() || !root.PaymentTaxAmount.Decimal.IsZero() {
		t.Fatal("fee invented without a payment quote")
	}
}

func TestCanceledOrderBillingWithoutInvoiceAndDirectChild(t *testing.T) {
	now := time.Now()
	parentID := uint(1)
	child := orderdomain.Order{ID: 2, ParentID: &parentID, Status: constants.OrderStatusCanceled, TotalAmount: billingMoney("120")}
	root := &orderdomain.Order{ID: parentID, Status: constants.OrderStatusCanceled, TotalAmount: billingMoney("120"), Children: []orderdomain.Order{child}}
	store := billingStoreStub{root: root, payments: []paymentdomain.Payment{{ID: 1, OrderID: 1, Status: constants.PaymentStatusExpired, FeePolicy: constants.PaymentFeePolicyCustomerSurcharge, FeeAmount: billingMoney("6"), QRCode: "expired-quote", ExpiredAt: &now}}}
	got, err := (orderBillingReader{orders: store, payments: store}).enrich(&child, nil)
	if err != nil {
		t.Fatal(err)
	}
	detail := orderpresenter.NewOrderDetail(got)
	if detail.FeeAmount.StringFixed(2) != "6.00" || !detail.InvoiceTaxAmount.Decimal.IsZero() || detail.PayableAmount.StringFixed(2) != "126.00" || !detail.PaidAmount.Decimal.IsZero() {
		t.Fatalf("non-invoice child billing %+v", detail)
	}
}

type billingBatchSpy struct {
	billingStoreStub
	batchCalls  int
	singleCalls int
}

func (s *billingBatchSpy) ListByOrderID(id uint) ([]paymentdomain.Payment, error) {
	s.singleCalls++
	return s.billingStoreStub.ListByOrderID(id)
}

func (s *billingBatchSpy) ListBillingByOrderIDs(ids []uint) ([]paymentdomain.Payment, error) {
	s.batchCalls++
	return s.billingStoreStub.ListBillingByOrderIDs(ids)
}

func TestOrderListBillingMatchesDetailsInOneBatch(t *testing.T) {
	now := time.Now()
	orders := []orderdomain.Order{
		{ID: 1, PaidAt: &now, TotalAmount: billingMoney("123.60"), TaxAmount: billingMoney("3.60"), Children: []orderdomain.Order{{ID: 11, PaidAt: &now, TotalAmount: billingMoney("61.80")}, {ID: 12, PaidAt: &now, TotalAmount: billingMoney("61.80")}}},
		{ID: 2, Status: constants.OrderStatusCanceled, TotalAmount: billingMoney("123.60"), TaxAmount: billingMoney("3.60")},
	}
	store := &billingBatchSpy{billingStoreStub: billingStoreStub{payments: []paymentdomain.Payment{
		{ID: 1, OrderID: 1, Status: constants.PaymentStatusSuccess, FeeAmount: billingMoney("6"), TaxAmount: billingMoney("0.18")},
		{ID: 2, OrderID: 2, Status: constants.PaymentStatusExpired, FeeAmount: billingMoney("6"), TaxAmount: billingMoney("0.18"), QRCode: "quote"},
		{ID: 3, OrderID: 99, Status: constants.PaymentStatusSuccess, FeeAmount: billingMoney("999")},
	}}}
	reader := orderBillingReader{payments: store}
	got, total, err := reader.enrichList(orders, 42, nil)
	if err != nil || total != 42 || len(got) != 2 || store.batchCalls != 1 || store.singleCalls != 0 {
		t.Fatalf("batch result total=%d err=%v batch=%d single=%d", total, err, store.batchCalls, store.singleCalls)
	}
	for i := range got {
		summary := orderpresenter.NewOrderSummary(&got[i])
		detail := orderpresenter.NewOrderDetail(&got[i])
		if summary.PayableAmount.StringFixed(2) != "129.78" || !summary.PayableAmount.Equal(detail.PayableAmount.Decimal) || !summary.PaidAmount.Equal(detail.PaidAmount.Decimal) || summary.InvoiceTaxAmount.StringFixed(2) != "3.78" {
			t.Fatalf("list/detail amount mismatch: %+v", summary)
		}
		if i == 1 && !summary.PaidAmount.IsZero() {
			t.Fatal("canceled order must have zero paid amount")
		}
	}
	children := orderpresenter.NewOrderSummary(&got[0]).Children
	if len(children) != 2 || children[0].PaidAmount.StringFixed(2) != "64.89" || children[1].PaidAmount.StringFixed(2) != "64.89" {
		t.Fatalf("child totals: %+v", children)
	}
	store.err = errors.New("payment read failed")
	if _, _, err := reader.enrichList(orders, 42, nil); err == nil {
		t.Fatal("failed payment lookup must not return incomplete totals")
	}
	calls := store.batchCalls
	if _, _, err := reader.enrichList(nil, 0, nil); err != nil || calls != store.batchCalls {
		t.Fatal("empty page queried payments")
	}
}

type adminDetailQueryStub struct{ order *orderdomain.Order }

func (s adminDetailQueryStub) ListOrdersForAdmin(ordertransport.OrderListFilter) ([]orderdomain.Order, int64, error) {
	return nil, 0, nil
}
func (s adminDetailQueryStub) GetOrderForAdmin(uint) (*orderdomain.Order, error) { return s.order, nil }
func (s adminDetailQueryStub) UpdateOrderStatus(uint, string) (*orderdomain.Order, error) {
	return s.order, nil
}
func (s adminDetailQueryStub) UpdateOrderAdminMeta(uint, ordertransport.AdminOrderMetaInput) (*orderdomain.Order, error) {
	return s.order, nil
}

type adminUserDirStub struct{}

func (adminUserDirStub) ListByIDs([]uint) ([]userdomain.User, error) { return nil, nil }
func (adminUserDirStub) GetByID(uint) (*userdomain.User, error)      { return nil, nil }

type adminCouponStub struct{}

func (adminCouponStub) GetByID(uint) (*coupondomain.Coupon, error) { return nil, nil }

type adminPromotionStub struct{}

func (adminPromotionStub) GetByID(uint) (*promotiondomain.Promotion, error) { return nil, nil }

type adminPaymentDirStub struct{}

func (adminPaymentDirStub) ListByOrderID(uint) ([]paymentdomain.Payment, error) { return nil, nil }

type adminChannelDirStub struct{}

func (adminChannelDirStub) ListByIDs([]uint) ([]paymentdomain.PaymentChannel, error) { return nil, nil }

type adminAccountingStub struct{}

func (adminAccountingStub) RefundReversesCost() bool { return false }

type adminProcurementRepoStub struct {
	procurementcontract.Repository
	orders []procurementdomain.Order
	gotIDs []uint
}

func (s *adminProcurementRepoStub) ListByLocalOrderIDs(ids []uint) ([]procurementdomain.Order, error) {
	s.gotIDs = append([]uint(nil), ids...)
	return append([]procurementdomain.Order(nil), s.orders...), nil
}

type adminProcurementDetailStub struct {
	byID map[uint]*procurementdomain.Order
}

func (s adminProcurementDetailStub) GetByID(id uint) (*procurementdomain.Order, error) {
	if item, ok := s.byID[id]; ok {
		copied := *item
		return &copied, nil
	}
	return nil, nil
}

func TestAdminGetOrderIncludesParentAndChildProcurementOrders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	procRepo := &adminProcurementRepoStub{
		orders: []procurementdomain.Order{
			{
				ID:               91,
				ConnectionID:     3,
				LocalOrderID:     201,
				LocalOrderNo:     "DJ-CHILD-201",
				UpstreamOrderNo:  "UP-ORDER-8899",
				Status:           constants.ProcurementStatusFulfilled,
				UpstreamAmount:   billingMoney("45.00"),
				UpstreamCurrency: "USD",
				Connection:       &siteconnectiondomain.Connection{ID: 3, Name: "Alpha Upstream", ExchangeRate: decimal.RequireFromString("7.2")},
			},
		},
	}
	procDetails := adminProcurementDetailStub{
		byID: map[uint]*procurementdomain.Order{
			91: {
				ID:                     91,
				ConnectionID:           3,
				LocalOrderID:           201,
				LocalOrderNo:           "DJ-CHILD-201",
				UpstreamOrderNo:        "UP-ORDER-8899",
				Status:                 constants.ProcurementStatusPartiallyRefunded,
				UpstreamAmount:         billingMoney("45.00"),
				UpstreamCurrency:       "USD",
				UpstreamRefundedAmount: "36.00",
				Connection:             &siteconnectiondomain.Connection{ID: 3, Name: "Alpha Upstream", ExchangeRate: decimal.RequireFromString("7.2")},
			},
		},
	}
	parentOrder := &orderdomain.Order{
		ID:      200,
		OrderNo: "DJ-PARENT-200",
		Status:  constants.OrderStatusDelivered,
		Children: []orderdomain.Order{
			{ID: 201, OrderNo: "DJ-CHILD-201", Status: constants.OrderStatusDelivered},
		},
	}
	handler := ordertransport.NewAdminHandler(
		adminDetailQueryStub{order: parentOrder},
		adminUserDirStub{},
		adminCouponStub{},
		adminPromotionStub{},
		adminPaymentDirStub{},
		adminChannelDirStub{},
		adminAccountingStub{},
		orderAdminProcurementAdapter{procurements: procRepo, details: procDetails},
	)

	router := gin.New()
	router.GET("/api/v1/admin/orders/:id", handler.AdminGetOrder)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/orders/200", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("AdminGetOrder status=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(procRepo.gotIDs) != 2 || procRepo.gotIDs[0] != 200 || procRepo.gotIDs[1] != 201 {
		t.Fatalf("expected ListByLocalOrderIDs([200, 201]), got %v", procRepo.gotIDs)
	}
	var resp struct {
		Data struct {
			ProcurementOrders []ordertransport.AdminOrderProcurementItem `json:"procurement_orders"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(resp.Data.ProcurementOrders) != 1 {
		t.Fatalf("expected 1 procurement order, got %+v", resp.Data.ProcurementOrders)
	}
	got := resp.Data.ProcurementOrders[0]
	if got.UpstreamOrderNo != "UP-ORDER-8899" || got.ConnectionName != "Alpha Upstream" || got.LocalOrderNo != "DJ-CHILD-201" {
		t.Fatalf("unexpected procurement item: %+v", got)
	}
	if got.Status != constants.ProcurementStatusPartiallyRefunded || got.UpstreamRefundedAmount != "36.00" || got.ConnectionExchangeRate != "7.2" {
		t.Fatalf("expected enriched upstream refund fields, got %+v", got)
	}
}

type invoiceSenderStub struct {
	got ordertransport.SendOrderInvoiceInput
	err error
}

func (s *invoiceSenderStub) SendOrderInvoice(_ context.Context, input ordertransport.SendOrderInvoiceInput) (ordertransport.SendOrderInvoiceResult, error) {
	s.got = input
	if s.err != nil {
		return ordertransport.SendOrderInvoiceResult{}, s.err
	}
	return ordertransport.SendOrderInvoiceResult{
		SentAt:    time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC),
		SentEmail: input.ToEmail,
		FileName:  input.Filename,
	}, nil
}

type invoiceUpdateOrderStore struct {
	ordercontract.Store
	gotID      uint
	gotUpdates map[string]interface{}
}

func (s *invoiceUpdateOrderStore) UpdateFields(id uint, updates map[string]interface{}) error {
	s.gotID = id
	s.gotUpdates = updates
	return nil
}

type staticMailBrandResolver struct {
	brand mailbrand.Brand
}

func (r staticMailBrandResolver) ResolveEmailBrand(context.Context, mailbrand.Scope) (mailbrand.Brand, error) {
	return r.brand, nil
}

func buildInvoiceMultipartRequest(t *testing.T, url, filename string, content []byte, fields map[string]string) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if filename != "" {
		part, err := writer.CreateFormFile("file", filename)
		if err != nil {
			t.Fatalf("create form file: %v", err)
		}
		if _, err := part.Write(content); err != nil {
			t.Fatalf("write form file: %v", err)
		}
	}
	for k, v := range fields {
		if err := writer.WriteField(k, v); err != nil {
			t.Fatalf("write field %s: %v", k, err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, url, &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}

func TestAdminSendOrderInvoiceValidationAndSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	pdfData := []byte("%PDF-1.4 sample invoice")

	t.Run("success_uses_order_invoice_email_fallback", func(t *testing.T) {
		sender := &invoiceSenderStub{}
		order := &orderdomain.Order{
			ID:           301,
			OrderNo:      "DJ-INV-301",
			Status:       constants.OrderStatusCompleted,
			InvoiceEmail: "bill@cqu.edu.cn",
			GuestLocale:  "zh-CN",
		}
		handler := ordertransport.NewAdminHandler(
			adminDetailQueryStub{order: order},
			adminUserDirStub{},
			adminCouponStub{},
			adminPromotionStub{},
			adminPaymentDirStub{},
			adminChannelDirStub{},
			adminAccountingStub{},
		).SetInvoiceSender(sender)
		router := gin.New()
		router.POST("/api/v1/admin/orders/:id/send-invoice", handler.AdminSendOrderInvoice)

		req := buildInvoiceMultipartRequest(t, "/api/v1/admin/orders/301/send-invoice", "重庆大学_20261224163840.pdf", pdfData, map[string]string{
			"remark": "  财务报销用  ",
		})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		var resp struct {
			StatusCode int                    `json:"status_code"`
			Data       map[string]interface{} `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal response: %v body=%s", err, rec.Body.String())
		}
		if resp.StatusCode != 0 {
			t.Fatalf("expected status_code=0, got %d body=%s", resp.StatusCode, rec.Body.String())
		}
		if sender.got.ToEmail != "bill@cqu.edu.cn" || sender.got.Filename != "重庆大学_20261224163840.pdf" || sender.got.ContentType != "application/pdf" || sender.got.Remark != "财务报销用" {
			t.Fatalf("unexpected invoice send input: %+v", sender.got)
		}
		if !bytes.Equal(sender.got.FileContent, pdfData) {
			t.Fatalf("unexpected file content: %q", string(sender.got.FileContent))
		}
	})

	for _, tc := range []struct {
		name     string
		status   string
		filename string
		content  []byte
		toEmail  string
		wantCode int
	}{
		{"reject_pending_payment", constants.OrderStatusPendingPayment, "a.pdf", pdfData, "a@example.com", 400},
		{"reject_canceled", constants.OrderStatusCanceled, "a.pdf", pdfData, "a@example.com", 400},
		{"reject_invalid_ext", constants.OrderStatusPaid, "evil.exe", pdfData, "a@example.com", 400},
		{"reject_empty_file", constants.OrderStatusPaid, "empty.pdf", nil, "a@example.com", 400},
		{"reject_missing_file", constants.OrderStatusPaid, "", nil, "a@example.com", 400},
		{"reject_invalid_email", constants.OrderStatusPaid, "a.pdf", pdfData, "not-an-email", 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sender := &invoiceSenderStub{}
			order := &orderdomain.Order{
				ID:      302,
				OrderNo: "DJ-INV-302",
				Status:  tc.status,
			}
			handler := ordertransport.NewAdminHandler(
				adminDetailQueryStub{order: order},
				adminUserDirStub{},
				adminCouponStub{},
				adminPromotionStub{},
				adminPaymentDirStub{},
				adminChannelDirStub{},
				adminAccountingStub{},
			).SetInvoiceSender(sender)
			router := gin.New()
			router.POST("/api/v1/admin/orders/:id/send-invoice", handler.AdminSendOrderInvoice)

			fields := map[string]string{}
			if tc.toEmail != "" {
				fields["to_email"] = tc.toEmail
			}
			req := buildInvoiceMultipartRequest(t, "/api/v1/admin/orders/302/send-invoice", tc.filename, tc.content, fields)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			var resp struct {
				StatusCode int `json:"status_code"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Fatalf("unmarshal response: %v body=%s", err, rec.Body.String())
			}
			if resp.StatusCode != tc.wantCode {
				t.Fatalf("status_code = %d, want %d body=%s", resp.StatusCode, tc.wantCode, rec.Body.String())
			}
		})
	}
}

func TestOrderAdminInvoiceSenderAdapterCalculatesTotalsAndMarksSent(t *testing.T) {
	var capturedBody string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		capturedBody = string(raw)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"email_inv_1"}`))
	}))
	defer server.Close()

	orderStore := &invoiceUpdateOrderStore{}
	orderSvc := orderapp.NewOrderService(orderapp.OrderServiceOptions{OrderStore: orderStore})
	emailSvc := notificationsmtp.New(&config.EmailConfig{
		Enabled:       true,
		Provider:      settingsmessaging.EmailProviderResend,
		From:          "billing@example.com",
		ResendAPIKey:  "re_test_adapter",
		ResendBaseURL: server.URL,
	})
	adapter := orderAdminInvoiceSenderAdapter{
		orders: orderSvc,
		email:  emailSvc,
		brands: staticMailBrandResolver{brand: mailbrand.Brand{
			SiteName: "云柚AI",
			SiteURL:  "https://shop.99999911.xyz/",
			SiteLogo: "https://shop.99999911.xyz/uploads/site/logo.png",
		}},
	}

	res, err := adapter.SendOrderInvoice(context.Background(), ordertransport.SendOrderInvoiceInput{
		Order: &orderdomain.Order{
			ID:                401,
			OrderNo:           "DJ-INV-401",
			InvoiceRequested:  true,
			InvoiceType:       orderdomain.InvoiceTypeGeneral,
			InvoiceTitle:      "重庆大学",
			InvoiceTaxNo:      "12100000400002697C",
			Currency:          "CNY",
			TotalAmount:       billingMoney("133.85"),
			TaxAmount:         billingMoney("1.20"),
			CustomerFeeAmount: billingMoney("1.20"),
			PaymentTaxAmount:  billingMoney("0.14"),
		},
		ToEmail:     "bill@cqu.edu.cn",
		Locale:      "zh-CN",
		Filename:    "重庆大学_20261224163840.pdf",
		ContentType: "application/pdf",
		FileContent: []byte("%PDF-1.4"),
	})
	if err != nil {
		t.Fatalf("SendOrderInvoice failed: %v", err)
	}
	if !strings.Contains(capturedBody, "135.19 CNY") {
		t.Fatalf("expected combined paid amount in resend payload, got: %s", capturedBody)
	}
	if strings.Contains(capturedBody, "开票税额") || strings.Contains(capturedBody, "1.34 CNY") {
		t.Fatalf("resend payload should not contain invoice tax/fee row: %s", capturedBody)
	}
	if !strings.Contains(capturedBody, "https://shop.99999911.xyz/uploads/site/logo.png") {
		t.Fatalf("resend payload missing site logo: %s", capturedBody)
	}
	if orderStore.gotID != 401 || orderStore.gotUpdates["invoice_sent_email"] != "bill@cqu.edu.cn" || orderStore.gotUpdates["invoice_file_name"] != "重庆大学_20261224163840.pdf" {
		t.Fatalf("expected MarkInvoiceSent update, got id=%d updates=%+v", orderStore.gotID, orderStore.gotUpdates)
	}
	if res.SentAt.IsZero() || res.SentEmail != "bill@cqu.edu.cn" || res.FileName != "重庆大学_20261224163840.pdf" {
		t.Fatalf("unexpected result: %+v", res)
	}
}
