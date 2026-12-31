package application

import (
	"context"
	"reflect"
	"testing"
	"time"

	dashboardcontract "github.com/dujiao-next/internal/modules/dashboard/contract"
	reportingdomain "github.com/dujiao-next/internal/modules/reporting/domain"
	settingsstorefront "github.com/dujiao-next/internal/modules/settings/schema/storefront"
)

type dashboardServiceRepoStub struct {
	overview       dashboardcontract.OverviewRow
	profitOverview dashboardcontract.ProfitOverviewRow
	profitTrends   []dashboardcontract.ProfitTrendRow
	stock          dashboardcontract.StockStatsRow
}

func (s dashboardServiceRepoStub) GetOverview(startAt, endAt time.Time) (dashboardcontract.OverviewRow, error) {
	return s.overview, nil
}

func (s dashboardServiceRepoStub) GetPaymentOrderAlertCounts(startAt, endAt time.Time) (dashboardcontract.PaymentOrderAlertCountsRow, error) {
	return dashboardcontract.PaymentOrderAlertCountsRow{}, nil
}

func (s dashboardServiceRepoStub) GetOrderTrends(startAt, endAt time.Time) ([]dashboardcontract.OrderTrendRow, error) {
	return []dashboardcontract.OrderTrendRow{}, nil
}

func (s dashboardServiceRepoStub) GetPaymentTrends(startAt, endAt time.Time) ([]dashboardcontract.PaymentTrendRow, error) {
	return []dashboardcontract.PaymentTrendRow{}, nil
}

func (s dashboardServiceRepoStub) GetStockStats(lowStockThreshold int64) (dashboardcontract.StockStatsRow, error) {
	return s.stock, nil
}

func (s dashboardServiceRepoStub) GetInventoryAlertItems(lowStockThreshold int64) ([]dashboardcontract.InventoryAlertRow, error) {
	return []dashboardcontract.InventoryAlertRow{}, nil
}

func (s dashboardServiceRepoStub) GetTopProducts(startAt, endAt time.Time, limit int) ([]dashboardcontract.ProductRankingRow, error) {
	return []dashboardcontract.ProductRankingRow{}, nil
}

func (s dashboardServiceRepoStub) GetProfitOverview(startAt, endAt time.Time) (dashboardcontract.ProfitOverviewRow, error) {
	return s.profitOverview, nil
}

func (s dashboardServiceRepoStub) GetProfitTrends(startAt, endAt time.Time) ([]dashboardcontract.ProfitTrendRow, error) {
	return s.profitTrends, nil
}

func (s dashboardServiceRepoStub) GetTopChannels(startAt, endAt time.Time, limit int) ([]dashboardcontract.ChannelRankingRow, error) {
	return []dashboardcontract.ChannelRankingRow{}, nil
}

func (s dashboardServiceRepoStub) GetTotalUserBalance() (float64, error) {
	return 0, nil
}

type dashboardSettingReaderStub struct {
	setting settingsstorefront.DashboardSetting
}

func (s dashboardSettingReaderStub) GetDashboardSetting() (settingsstorefront.DashboardSetting, error) {
	return s.setting, nil
}

func TestDashboardOverviewUsesPaidOrdersForPaymentConversionRate(t *testing.T) {
	service := NewService(dashboardServiceRepoStub{
		overview: dashboardcontract.OverviewRow{
			OrdersTotal:     10,
			PaidOrders:      6,
			CompletedOrders: 3,
			PaymentsTotal:   5,
			PaymentsSuccess: 4,
			Currency:        "cny",
			GMVPaid:         120,
		},
		stock: dashboardcontract.StockStatsRow{},
	}, nil)

	response, err := service.GetOverview(context.Background(), reportingdomain.Query{
		Range:    "today",
		Timezone: "Asia/Shanghai",
	})
	if err != nil {
		t.Fatalf("get overview failed: %v", err)
	}
	if response.Currency != "CNY" {
		t.Fatalf("currency want CNY got %s", response.Currency)
	}
	if response.Funnel.PaymentConversionRate != "60.00" {
		t.Fatalf("payment conversion rate want 60.00 got %s", response.Funnel.PaymentConversionRate)
	}
	if response.KPI.PaymentSuccessRate != "80.00" {
		t.Fatalf("payment success rate want 80.00 got %s", response.KPI.PaymentSuccessRate)
	}
}

func TestDashboardOverviewBuildsInventoryAlertsFromStockStats(t *testing.T) {
	service := NewService(dashboardServiceRepoStub{
		overview: dashboardcontract.OverviewRow{
			PendingPaymentOrders: 25,
			PaymentsFailed:       12,
		},
		stock: dashboardcontract.StockStatsRow{
			OutOfStockProducts: 2,
			LowStockProducts:   1,
		},
	}, nil)

	response, err := service.GetOverview(context.Background(), reportingdomain.Query{
		Range:    "today",
		Timezone: "Asia/Shanghai",
	})
	if err != nil {
		t.Fatalf("get overview failed: %v", err)
	}
	if len(response.Alerts) != 4 {
		t.Fatalf("alerts len want 4 got %d", len(response.Alerts))
	}
	if response.Alerts[0].Type != "out_of_stock_products" || response.Alerts[0].Value != 2 {
		t.Fatalf("unexpected first alert: %+v", response.Alerts[0])
	}
}

func TestDashboardOverviewAppliesRefundCostPolicy(t *testing.T) {
	repo := dashboardServiceRepoStub{
		profitOverview: dashboardcontract.ProfitOverviewRow{
			TotalRevenue: 0,
			TotalCost:    3,
			RefundedCost: 3,
		},
	}
	query := reportingdomain.Query{
		Range:        "today",
		Timezone:     "Asia/Shanghai",
		ForceRefresh: true,
	}

	withoutReversal, err := NewService(repo, nil).GetOverview(context.Background(), query)
	if err != nil {
		t.Fatalf("get overview without cost reversal failed: %v", err)
	}
	if withoutReversal.KPI.TotalCost != "3.00" || withoutReversal.KPI.TotalProfit != "-3.00" {
		t.Fatalf("unexpected metrics without cost reversal: %+v", withoutReversal.KPI)
	}

	setting := settingsstorefront.DefaultDashboardSetting()
	setting.Accounting.RefundReversesCost = true
	withReversal, err := NewService(repo, dashboardSettingReaderStub{setting: setting}).GetOverview(context.Background(), query)
	if err != nil {
		t.Fatalf("get overview with cost reversal failed: %v", err)
	}
	if withReversal.KPI.TotalCost != "0.00" || withReversal.KPI.TotalProfit != "0.00" {
		t.Fatalf("unexpected metrics with cost reversal: %+v", withReversal.KPI)
	}
}

func TestEffectiveDashboardCostSupportsCrossPeriodRefundAdjustment(t *testing.T) {
	if got := effectiveDashboardCost(20, 12, 0, false); got != 20 {
		t.Fatalf("disabled cost reversal want 20 got %.2f", got)
	}
	if got := effectiveDashboardCost(20, 12, 0, true); got != 8 {
		t.Fatalf("enabled cost reversal want 8 got %.2f", got)
	}
	if got := effectiveDashboardCost(0, 12, 0, true); got != -12 {
		t.Fatalf("cross-period cost reversal want -12 got %.2f", got)
	}
	if got := effectiveDashboardCost(20, 5, 10, false); got != 10 {
		t.Fatalf("procurement refund must apply even when switch disabled, want 10 got %.2f", got)
	}
	if got := effectiveDashboardCost(20, 5, 10, true); got != 5 {
		t.Fatalf("procurement refund plus non-procurement reversal want 5 got %.2f", got)
	}
}

func TestDashboardAlwaysDeductsProcurementRefundedCostInOverviewAndTrends(t *testing.T) {
	today := time.Now().UTC().Format("2006-01-02")
	repo := dashboardServiceRepoStub{
		overview: dashboardcontract.OverviewRow{Currency: "CNY"},
		profitOverview: dashboardcontract.ProfitOverviewRow{
			TotalRevenue:            70,
			TotalCost:               330,
			RefundedCost:            25,
			ProcurementRefundedCost: 280,
		},
		profitTrends: []dashboardcontract.ProfitTrendRow{
			{
				Day:                     today,
				Revenue:                 70,
				Cost:                    330,
				RefundedCost:            25,
				ProcurementRefundedCost: 280,
			},
		},
	}
	query := reportingdomain.Query{
		Range:        "today",
		Timezone:     "UTC",
		ForceRefresh: true,
	}

	withoutSwitch, err := NewService(repo, nil).GetOverview(context.Background(), query)
	if err != nil {
		t.Fatalf("GetOverview without switch: %v", err)
	}
	if withoutSwitch.KPI.TotalCost != "50.00" || withoutSwitch.KPI.TotalProfit != "20.00" {
		t.Fatalf("unexpected overview without switch: %+v", withoutSwitch.KPI)
	}
	trendWithoutSwitch, err := NewService(repo, nil).GetTrends(context.Background(), query)
	if err != nil {
		t.Fatalf("GetTrends without switch: %v", err)
	}
	if len(trendWithoutSwitch.Points) != 1 || trendWithoutSwitch.Points[0].Profit != "20.00" {
		t.Fatalf("unexpected trends without switch: %+v", trendWithoutSwitch.Points)
	}

	setting := settingsstorefront.DefaultDashboardSetting()
	setting.Accounting.RefundReversesCost = true
	withSwitch, err := NewService(repo, dashboardSettingReaderStub{setting: setting}).GetOverview(context.Background(), query)
	if err != nil {
		t.Fatalf("GetOverview with switch: %v", err)
	}
	if withSwitch.KPI.TotalCost != "25.00" || withSwitch.KPI.TotalProfit != "45.00" {
		t.Fatalf("unexpected overview with switch: %+v", withSwitch.KPI)
	}
	trendWithSwitch, err := NewService(repo, dashboardSettingReaderStub{setting: setting}).GetTrends(context.Background(), query)
	if err != nil {
		t.Fatalf("GetTrends with switch: %v", err)
	}
	if len(trendWithSwitch.Points) != 1 || trendWithSwitch.Points[0].Profit != "45.00" {
		t.Fatalf("unexpected trends with switch: %+v", trendWithSwitch.Points)
	}
}

func TestDashboardProfitDeductsPaymentFees(t *testing.T) {
	service := NewService(dashboardServiceRepoStub{
		overview: dashboardcontract.OverviewRow{Currency: "CNY"},
		profitOverview: dashboardcontract.ProfitOverviewRow{
			TotalRevenue: 100,
			TotalCost:    40,
			PaymentFee:   3,
		},
	}, nil)

	response, err := service.GetOverview(context.Background(), reportingdomain.Query{
		Range:    "today",
		Timezone: "Asia/Shanghai",
	})
	if err != nil {
		t.Fatalf("get overview failed: %v", err)
	}
	if response.KPI.TotalCost != "43.00" || response.KPI.PaymentFee != "3.00" || response.KPI.TotalProfit != "57.00" || response.KPI.ProfitMargin != "57.00" {
		t.Fatalf("unexpected profit KPI: %+v", response.KPI)
	}
}

func TestDashboardProfitCombinesRefundCostReversalAndPaymentFees(t *testing.T) {
	setting := settingsstorefront.DefaultDashboardSetting()
	setting.Accounting.RefundReversesCost = true
	service := NewService(dashboardServiceRepoStub{
		overview: dashboardcontract.OverviewRow{Currency: "CNY"},
		profitOverview: dashboardcontract.ProfitOverviewRow{
			TotalRevenue: 100,
			TotalCost:    40,
			RefundedCost: 10,
			PaymentFee:   3,
		},
	}, dashboardSettingReaderStub{setting: setting})

	response, err := service.GetOverview(context.Background(), reportingdomain.Query{
		Range:    "today",
		Timezone: "Asia/Shanghai",
	})
	if err != nil {
		t.Fatalf("get overview failed: %v", err)
	}
	if response.KPI.TotalCost != "33.00" || response.KPI.PaymentFee != "3.00" || response.KPI.TotalProfit != "67.00" || response.KPI.ProfitMargin != "67.00" {
		t.Fatalf("unexpected combined profit KPI: %+v", response.KPI)
	}
}

type dashboardScopingRepoStub struct {
	dashboardServiceRepoStub
	scopedEmails *[][]string
}

func (s dashboardScopingRepoStub) WithExcludedUserEmails(emails []string) dashboardcontract.Repository {
	if s.scopedEmails != nil {
		copied := append([]string(nil), emails...)
		*s.scopedEmails = append(*s.scopedEmails, copied)
	}
	return s
}

func TestDashboardServiceScopesRepoWithExcludedUserEmails(t *testing.T) {
	recorded := make([][]string, 0, 4)
	repo := dashboardScopingRepoStub{
		scopedEmails: &recorded,
	}
	setting := settingsstorefront.DefaultDashboardSetting()
	setting.Accounting.ExcludedUserEmails = []string{"  Excluded.User@Example.com ", "excluded.user@example.com"}

	service := NewService(repo, dashboardSettingReaderStub{setting: setting})
	query := reportingdomain.Query{
		Range:        "today",
		Timezone:     "UTC",
		ForceRefresh: true,
	}
	now := time.Now().UTC()

	if _, err := service.GetOverview(context.Background(), query); err != nil {
		t.Fatalf("GetOverview failed: %v", err)
	}
	if _, err := service.GetTrends(context.Background(), query); err != nil {
		t.Fatalf("GetTrends failed: %v", err)
	}
	if _, err := service.GetRankings(context.Background(), query); err != nil {
		t.Fatalf("GetRankings failed: %v", err)
	}
	if _, err := service.GetPaymentOrderAlertCounts(context.Background(), now.Add(-time.Hour), now.Add(time.Hour)); err != nil {
		t.Fatalf("GetPaymentOrderAlertCounts failed: %v", err)
	}

	expected := []string{"excluded.user@example.com"}
	if len(recorded) != 4 {
		t.Fatalf("expected 4 scoped repo calls, got %d (%#v)", len(recorded), recorded)
	}
	for i, got := range recorded {
		if !reflect.DeepEqual(got, expected) {
			t.Fatalf("call %d excluded emails want %#v got %#v", i, expected, got)
		}
	}
}

var _ dashboardcontract.Repository = dashboardServiceRepoStub{}
var _ dashboardcontract.SettingReader = dashboardSettingReaderStub{}
