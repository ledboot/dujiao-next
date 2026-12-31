package contract

import (
	"context"
	"time"

	dashboardcontract "github.com/dujiao-next/internal/modules/dashboard/contract"
	"github.com/dujiao-next/internal/modules/notification/domain"
	settingsmessaging "github.com/dujiao-next/internal/modules/settings/schema/messaging"
	settingsstorefront "github.com/dujiao-next/internal/modules/settings/schema/storefront"
	"github.com/dujiao-next/internal/queue"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/shared/mailbrand"
	"github.com/dujiao-next/internal/shared/money"
)

type SettingsReader interface {
	GetNotificationCenterSetting() (settingsmessaging.NotificationCenterSetting, error)
	GetDashboardSetting() (settingsstorefront.DashboardSetting, error)
}

type EmailSender interface {
	SendCustomEmail(toEmail, subject, body string) error
}

// OrderStatusEmailInput carries the order facts required to render an email.
type OrderStatusEmailInput struct {
	OrderNo           string
	Status            string
	Amount            money.Amount
	RefundAmount      money.Amount
	RefundReason      string
	Currency          string
	SiteName          string
	SiteURL           string
	FulfillmentInfo   string
	Instructions      string
	IsGuest           bool
	AttachmentName    string
	AttachmentContent string
	MailBrand         mailbrand.Brand
}

// EmailAttachment represents an in-memory email attachment.
type EmailAttachment struct {
	Filename    string
	ContentType string
	Content     []byte
}

// InvoiceEmailInput carries the order and invoice facts required to render an invoice email.
type InvoiceEmailInput struct {
	OrderNo      string
	InvoiceType  string
	InvoiceTitle string
	InvoiceTaxNo string
	InvoiceEmail string
	OrderAmount  money.Amount
	TaxAmount    money.Amount
	Currency     string
	PaidAt       *time.Time
	Remark       string
	SiteName     string
	SiteURL      string
	SiteLogo     string
	MailBrand    mailbrand.Brand
	Attachment   EmailAttachment
}

type DispatchQueue interface {
	EnqueueNotificationDispatch(payload queue.NotificationDispatchPayload, maxRetry int) error
}

type DelayedDispatchQueue interface {
	DispatchQueue
	EnqueueNotificationDispatchAfter(payload queue.NotificationDispatchPayload, maxRetry int, delay time.Duration) error
}

// ProcurementOrderSummary 描述订单关联的上游采购单摘要。
type ProcurementOrderSummary struct {
	ID              uint
	LocalOrderID    uint
	LocalOrderNo    string
	UpstreamOrderNo string
	Status          string
}

type ProcurementOrderReader interface {
	ListByLocalOrderIDs(localOrderIDs []uint) ([]ProcurementOrderSummary, error)
}

type DashboardAlertReader interface {
	LoadDashboardAlertSetting() settingsstorefront.DashboardAlertSetting
	GetInventoryAlertItems(ctx context.Context, lowStockThreshold int64) ([]dashboardcontract.InventoryAlertRow, error)
	GetPaymentOrderAlertCounts(ctx context.Context, startAt, endAt time.Time) (dashboardcontract.PaymentOrderAlertCountsRow, error)
}

type TelegramSender interface {
	SendMessage(ctx context.Context, chatID, message string) error
}

type FeishuSender interface {
	SendMessage(ctx context.Context, appID, appSecret, receiveIDType, receiveID, message string) error
}

// DiscordMessage 描述待发送的 Discord 通知载荷。
type DiscordMessage struct {
	EventType      string
	AlertLevel     string
	Locale         string
	Title          string
	Body           string
	MentionUserIDs []string
}

type DiscordSender interface {
	SendMessage(ctx context.Context, botToken, target string, message DiscordMessage) error
}

type LogRepository interface {
	Create(log *domain.NotificationLog) error
	ListAdmin(filter LogListFilter) ([]domain.NotificationLog, int64, error)
}

type LogListFilter struct {
	Page        int
	PageSize    int
	Channel     string
	Status      string
	EventType   string
	IsTest      *bool
	CreatedFrom *time.Time
	CreatedTo   *time.Time
}

// EnqueueInput 描述一个待投递的业务通知事件。
type EnqueueInput struct {
	EventType string
	BizType   string
	BizID     uint
	Locale    string
	Force     bool
	Data      jsonmap.JSON
}

type NotificationEnqueuer interface {
	Enqueue(input EnqueueInput) error
}

// TestSendInput 描述后台通知中心的一次测试发送。
type TestSendInput struct {
	Channel   string
	Target    string
	Scene     string
	Locale    string
	Variables map[string]interface{}
}

type TestSender interface {
	SendTest(context.Context, TestSendInput) error
}
