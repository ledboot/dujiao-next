package application

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/modules/notification/contract"
	"github.com/dujiao-next/internal/modules/notification/domain"
	settingsmessaging "github.com/dujiao-next/internal/modules/settings/schema/messaging"
	settingsstorefront "github.com/dujiao-next/internal/modules/settings/schema/storefront"
	"github.com/dujiao-next/internal/queue"
)

type notificationSettingsStub struct {
	notification settingsmessaging.NotificationCenterSetting
	dashboard    settingsstorefront.DashboardSetting
}

func (s notificationSettingsStub) GetNotificationCenterSetting() (settingsmessaging.NotificationCenterSetting, error) {
	return s.notification, nil
}

func (s notificationSettingsStub) GetDashboardSetting() (settingsstorefront.DashboardSetting, error) {
	return s.dashboard, nil
}

type notificationEmailStub struct{}

func (notificationEmailStub) SendCustomEmail(recipient, _, _ string) error {
	if strings.Contains(recipient, "failure") {
		return errors.New("simulated email failure")
	}
	return nil
}

type notificationFeishuCall struct {
	appID         string
	appSecret     string
	receiveIDType string
	receiveID     string
	message       string
}

type notificationFeishuStub struct {
	calls []notificationFeishuCall
}

func (s *notificationFeishuStub) SendMessage(_ context.Context, appID, appSecret, receiveIDType, receiveID, message string) error {
	s.calls = append(s.calls, notificationFeishuCall{
		appID:         appID,
		appSecret:     appSecret,
		receiveIDType: receiveIDType,
		receiveID:     receiveID,
		message:       message,
	})
	if strings.Contains(receiveID, "failure") {
		return errors.New("simulated feishu failure")
	}
	return nil
}

type notificationDiscordCall struct {
	botToken string
	target   string
	message  contract.DiscordMessage
}

type notificationDiscordStub struct {
	calls []notificationDiscordCall
}

func (s *notificationDiscordStub) SendMessage(_ context.Context, botToken, target string, message contract.DiscordMessage) error {
	s.calls = append(s.calls, notificationDiscordCall{
		botToken: botToken,
		target:   target,
		message:  message,
	})
	if strings.Contains(target, "failure") {
		return errors.New("simulated discord failure")
	}
	return nil
}

type notificationLogRepositoryStub struct {
	items []domain.NotificationLog
}

func (r *notificationLogRepositoryStub) Create(item *domain.NotificationLog) error {
	if item != nil {
		copy := *item
		copy.ID = uint(len(r.items) + 1)
		r.items = append(r.items, copy)
	}
	return nil
}

func (r *notificationLogRepositoryStub) ListAdmin(filter contract.LogListFilter) ([]domain.NotificationLog, int64, error) {
	result := make([]domain.NotificationLog, 0, len(r.items))
	for _, item := range r.items {
		if filter.EventType != "" && item.EventType != filter.EventType {
			continue
		}
		if filter.IsTest != nil && item.IsTest != *filter.IsTest {
			continue
		}
		result = append(result, item)
	}
	return result, int64(len(result)), nil
}

func setupLogService(t *testing.T) (*Service, *LogService) {
	t.Helper()
	logService := NewLogService(&notificationLogRepositoryStub{})
	setting := settingsmessaging.NotificationCenterSetting{
		DefaultLocale: constants.LocaleEnUS,
		Scenes: settingsmessaging.NotificationSceneSetting{
			OrderPaidSuccess: true,
			ExceptionAlert:   true,
		},
		Channels: settingsmessaging.NotificationChannelsSetting{
			Email: settingsmessaging.NotificationChannelSetting{
				Enabled:    true,
				Recipients: []string{"success@example.com", "failure@example.com"},
			},
		},
		Templates: settingsmessaging.NotificationTemplatesSetting{
			OrderPaidSuccess: settingsmessaging.NotificationSceneTemplate{
				ENUS: settingsmessaging.NotificationLocalizedTemplate{
					Title: "Order {{order_no}}",
					Body:  "Customer {{customer_email}}",
				},
			},
			ExceptionAlert: settingsmessaging.NotificationSceneTemplate{
				ENUS: settingsmessaging.NotificationLocalizedTemplate{
					Title: "Alert {{message}}",
					Body:  "{{message}}",
				},
			},
		},
	}
	service := NewService(notificationSettingsStub{notification: setting}, notificationEmailStub{}, nil, nil, logService, nil, nil, nil)
	return service, logService
}

func TestServiceSendTestRecordsSuccessLog(t *testing.T) {
	service, logService := setupLogService(t)
	if err := service.SendTest(context.Background(), contract.TestSendInput{
		Channel: "email",
		Target:  "success@example.com",
		Scene:   constants.NotificationEventOrderPaidSuccess,
		Locale:  constants.LocaleEnUS,
	}); err != nil {
		t.Fatalf("SendTest failed: %v", err)
	}

	isTest := true
	items, total, err := logService.ListForAdmin(contract.LogListFilter{
		Page: 1, PageSize: 10, EventType: constants.NotificationEventOrderPaidSuccess, IsTest: &isTest,
	})
	if err != nil {
		t.Fatalf("list notification logs failed: %v", err)
	}
	if total != 1 || len(items) != 1 {
		t.Fatalf("expected 1 test log, total=%d len=%d", total, len(items))
	}
	if items[0].Status != notificationLogStatusSuccess || !items[0].IsTest {
		t.Fatalf("unexpected log: %#v", items[0])
	}
	if !strings.Contains(items[0].Title, "DJ202603230001") {
		t.Fatalf("title should include sample order no, got %s", items[0].Title)
	}
}

func TestServiceDispatchSingleEventRecordsPerRecipientResult(t *testing.T) {
	service, logService := setupLogService(t)
	setting, err := service.settingService.GetNotificationCenterSetting()
	if err != nil {
		t.Fatalf("get notification center setting failed: %v", err)
	}
	dispatchErr := service.dispatchSingleEvent(context.Background(), setting, queue.NotificationDispatchPayload{
		EventType: constants.NotificationEventOrderPaidSuccess,
		BizType:   constants.NotificationBizTypeOrder,
		BizID:     88,
		Locale:    constants.LocaleEnUS,
		Force:     true,
		Data: map[string]interface{}{
			"order_no":       "DJ-LOG-88",
			"customer_email": "member@example.com",
		},
	})
	if !errors.Is(dispatchErr, contract.ErrSendFailed) {
		t.Fatalf("expected send failure, got %v", dispatchErr)
	}

	items, total, err := logService.ListForAdmin(contract.LogListFilter{Page: 1, PageSize: 10, EventType: constants.NotificationEventOrderPaidSuccess})
	if err != nil {
		t.Fatalf("list notification logs failed: %v", err)
	}
	if total != 2 || len(items) != 2 {
		t.Fatalf("expected 2 recipient logs, total=%d len=%d", total, len(items))
	}
	statuses := map[string]string{}
	for _, item := range items {
		statuses[item.Recipient] = item.Status
	}
	if statuses["success@example.com"] != notificationLogStatusSuccess {
		t.Fatalf("success recipient status mismatch: %v", statuses)
	}
	if statuses["failure@example.com"] != notificationLogStatusFailed {
		t.Fatalf("failure recipient status mismatch: %v", statuses)
	}
}

func TestServiceDispatchSingleEventSendsFeishuAndRecordsEachRecipient(t *testing.T) {
	logService := NewLogService(&notificationLogRepositoryStub{})
	feishuSender := &notificationFeishuStub{}
	setting := settingsmessaging.NotificationCenterDefaultSetting()
	setting.DefaultLocale = constants.LocaleZhCN
	setting.Channels.Feishu = settingsmessaging.FeishuNotificationChannelSetting{
		Enabled:       true,
		AppID:         "cli_demo",
		AppSecret:     "secret",
		ReceiveIDType: settingsmessaging.FeishuReceiveIDTypeChatID,
		Recipients:    []string{"oc_success", "oc_failure"},
	}
	service := NewService(notificationSettingsStub{notification: setting}, nil, nil, nil, logService, nil, feishuSender, nil)

	err := service.dispatchSingleEvent(context.Background(), setting, queue.NotificationDispatchPayload{
		EventType: constants.NotificationEventOrderPaidSuccess,
		BizType:   constants.NotificationBizTypeOrder,
		BizID:     99,
		Locale:    constants.LocaleZhCN,
		Force:     true,
		Data: map[string]interface{}{
			"order_no":       "DJ-FEISHU-99",
			"customer_email": "member@example.com",
		},
	})
	if !errors.Is(err, contract.ErrSendFailed) {
		t.Fatalf("expected one feishu failure, got %v", err)
	}
	if len(feishuSender.calls) != 2 {
		t.Fatalf("expected two feishu calls, got %d", len(feishuSender.calls))
	}
	firstCall := feishuSender.calls[0]
	if firstCall.appID != "cli_demo" || firstCall.appSecret != "secret" || firstCall.receiveIDType != settingsmessaging.FeishuReceiveIDTypeChatID {
		t.Fatalf("unexpected feishu credentials or id type: %#v", firstCall)
	}
	if !strings.Contains(firstCall.message, "DJ-FEISHU-99") {
		t.Fatalf("rendered feishu message missing order number: %q", firstCall.message)
	}

	items, total, listErr := logService.ListForAdmin(contract.LogListFilter{
		Page: 1, PageSize: 10, Channel: constants.NotificationChannelFeishu,
	})
	if listErr != nil {
		t.Fatalf("list feishu notification logs: %v", listErr)
	}
	if total != 2 || len(items) != 2 {
		t.Fatalf("expected two feishu logs, total=%d len=%d", total, len(items))
	}
	statuses := map[string]string{}
	for _, item := range items {
		statuses[item.Recipient] = item.Status
	}
	if statuses["oc_success"] != notificationLogStatusSuccess || statuses["oc_failure"] != notificationLogStatusFailed {
		t.Fatalf("unexpected feishu log statuses: %#v", statuses)
	}
}

func TestServiceDispatchSingleEventSendsDiscordAndRedactsWebhookInLogs(t *testing.T) {
	logService := NewLogService(&notificationLogRepositoryStub{})
	discordSender := &notificationDiscordStub{}
	setting := settingsmessaging.NotificationCenterDefaultSetting()
	setting.DefaultLocale = constants.LocaleZhCN
	setting.Channels.Discord = settingsmessaging.DiscordNotificationChannelSetting{
		Enabled:  true,
		BotToken: "discord-bot-token",
		Recipients: []string{
			"https://discord.com/api/webhooks/123456789012345678/secretTokenOK",
			"1234567890123456789",
		},
	}
	service := NewService(notificationSettingsStub{notification: setting}, nil, nil, nil, logService, nil, nil, discordSender)

	err := service.dispatchSingleEvent(context.Background(), setting, queue.NotificationDispatchPayload{
		EventType: constants.NotificationEventProductAutoDeactivated,
		BizType:   constants.NotificationBizTypeProductMapping,
		BizID:     34,
		Locale:    constants.LocaleZhCN,
		Force:     true,
		Data: map[string]interface{}{
			"product_id":          uint(34),
			"product_title_json":  map[string]interface{}{"zh-CN": "Claude Pro", "en-US": "Claude Pro"},
			"connection_name":     "主站货源",
			"product_deactivated": true,
			"reason_code":         "cost_exceeds_price",
			"currency":            "CNY",
			"sku_items": []map[string]interface{}{
				{
					"sku_id":           uint(38),
					"sku_code":         "US-PRO",
					"spec_values_json": map[string]interface{}{"zh-CN": "美区成品号"},
					"local_cost":       "135.00",
					"local_price":      "120.00",
					"reason_code":      "cost_exceeds_price",
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("dispatch discord notification failed: %v", err)
	}
	if len(discordSender.calls) != 2 {
		t.Fatalf("expected 2 discord calls, got %d", len(discordSender.calls))
	}
	gotMsg := discordSender.calls[0].message
	if gotMsg.EventType != constants.NotificationEventProductAutoDeactivated ||
		gotMsg.Title != "商品自动下架通知" ||
		!strings.Contains(gotMsg.Body, "Claude Pro (#34)") ||
		!strings.Contains(gotMsg.Body, "拿货成本 135.00 CNY > 本地售价 120.00 CNY") {
		t.Fatalf("unexpected rendered discord card message: %+v", gotMsg)
	}

	items, total, listErr := logService.ListForAdmin(contract.LogListFilter{Page: 1, PageSize: 10})
	if listErr != nil || total != 2 || len(items) != 2 {
		t.Fatalf("unexpected discord logs: total=%d len=%d err=%v", total, len(items), listErr)
	}
	if items[0].Recipient != "https://discord.com/api/webhooks/123456789012345678/***" {
		t.Fatalf("webhook token must be redacted in logs, got %q", items[0].Recipient)
	}
}

type delayedDispatchQueueStub struct {
	calls []struct {
		payload queue.NotificationDispatchPayload
		delay   time.Duration
	}
}

func (q *delayedDispatchQueueStub) EnqueueNotificationDispatch(payload queue.NotificationDispatchPayload, maxRetry int) error {
	return q.EnqueueNotificationDispatchAfter(payload, maxRetry, 0)
}

func (q *delayedDispatchQueueStub) EnqueueNotificationDispatchAfter(payload queue.NotificationDispatchPayload, _ int, delay time.Duration) error {
	q.calls = append(q.calls, struct {
		payload queue.NotificationDispatchPayload
		delay   time.Duration
	}{payload: payload, delay: delay})
	return nil
}

type procurementReaderStub struct {
	items []contract.ProcurementOrderSummary
}

func (r *procurementReaderStub) ListByLocalOrderIDs(_ []uint) ([]contract.ProcurementOrderSummary, error) {
	return r.items, nil
}

func TestOrderPaidNotificationAwaitsAndRendersUpstreamOrderNoOnlyWhenUpstream(t *testing.T) {
	logService := NewLogService(&notificationLogRepositoryStub{})
	discordSender := &notificationDiscordStub{}
	queueStub := &delayedDispatchQueueStub{}
	procStub := &procurementReaderStub{
		items: []contract.ProcurementOrderSummary{
			{ID: 53, LocalOrderID: 327, LocalOrderNo: "DJ20261207161729352109-01", Status: constants.ProcurementStatusPending},
		},
	}

	setting := settingsmessaging.NotificationCenterDefaultSetting()
	setting.DefaultLocale = constants.LocaleZhCN
	setting.Channels.Discord = settingsmessaging.DiscordNotificationChannelSetting{
		Enabled:    true,
		Recipients: []string{"https://discord.com/api/webhooks/123456789012345678/secretTokenOK"},
	}

	service := NewService(notificationSettingsStub{notification: setting}, nil, queueStub, nil, logService, nil, nil, discordSender)
	service.SetProcurementReader(procStub)

	upstreamPayload := queue.NotificationDispatchPayload{
		EventType: constants.NotificationEventOrderPaidSuccess,
		BizType:   constants.NotificationBizTypeOrder,
		BizID:     326,
		Locale:    constants.LocaleZhCN,
		Force:     true,
		Data: map[string]interface{}{
			"customer_label":             "761618485 <761618485@qq.com>",
			"customer_email":             "761618485@qq.com",
			"order_no":                   "DJ20261207161729352109",
			"local_order_ids":            "326,327",
			"expected_procurement_count": "1",
			"upstream_item_count":        "1",
			"amount":                     "125.00",
			"cost_amount":                "112.00",
			"profit_amount":              "+13.00",
			"currency":                   "CNY",
			"payment_channel":            "502v2/alipay",
			"order_time":                 "2026-12-07 16:17:29",
			"items_summary":              "1. ChatGPT Plus 官方直充（1个月） / DEFAULT x1 [上游交付]",
			"delivery_summary":           "共1项，自动交付0项，人工交付0项，上游交付1项",
		},
	}

	// Attempt 0: procurement is still pending -> re-enqueued with delay, no Discord send yet.
	if err := service.dispatchSingleEvent(context.Background(), setting, upstreamPayload); err != nil {
		t.Fatalf("dispatch pending upstream order failed: %v", err)
	}
	if len(discordSender.calls) != 0 {
		t.Fatalf("expected 0 discord sends while procurement pending, got %d", len(discordSender.calls))
	}
	if len(queueStub.calls) != 1 || queueStub.calls[0].delay != 2*time.Second {
		t.Fatalf("expected 1 delayed requeue (2s), got %+v", queueStub.calls)
	}

	// Attempt 1: upstream submission accepted with upstream_order_no -> sends Discord card with upstream_order_no.
	procStub.items[0].Status = constants.ProcurementStatusAccepted
	procStub.items[0].UpstreamOrderNo = "DJ20261207161757473481"
	if err := service.dispatchSingleEvent(context.Background(), setting, queueStub.calls[0].payload); err != nil {
		t.Fatalf("dispatch settled upstream order failed: %v", err)
	}
	if len(discordSender.calls) != 1 {
		t.Fatalf("expected 1 discord send after procurement settled, got %d", len(discordSender.calls))
	}
	upstreamBody := discordSender.calls[0].message.Body
	if !strings.Contains(upstreamBody, "上游采购订单号：DJ20261207161757473481") {
		t.Fatalf("expected upstream order no in body, got:\n%s", upstreamBody)
	}

	// Non-upstream order: sends immediately and completely omits the upstream order no line.
	localPayload := queue.NotificationDispatchPayload{
		EventType: constants.NotificationEventOrderPaidSuccess,
		BizType:   constants.NotificationBizTypeOrder,
		BizID:     400,
		Locale:    constants.LocaleZhCN,
		Force:     true,
		Data: map[string]interface{}{
			"customer_label":             "本地用户 <local@example.com>",
			"customer_email":             "local@example.com",
			"order_no":                   "DJ20261207163000000001",
			"local_order_ids":            "400",
			"expected_procurement_count": "0",
			"upstream_item_count":        "0",
			"amount":                     "50.00",
			"cost_amount":                "20.00",
			"profit_amount":              "+30.00",
			"currency":                   "CNY",
			"payment_channel":            "epay/alipay",
			"order_time":                 "2026-12-07 16:30:00",
			"items_summary":              "1. 本地卡密 x1 [自动交付]",
			"delivery_summary":           "共1项，自动交付1项，人工交付0项，上游交付0项",
		},
	}
	if err := service.dispatchSingleEvent(context.Background(), setting, localPayload); err != nil {
		t.Fatalf("dispatch local order failed: %v", err)
	}
	if len(discordSender.calls) != 2 {
		t.Fatalf("expected 2nd discord send for local order, got %d", len(discordSender.calls))
	}
	localBody := discordSender.calls[1].message.Body
	if strings.Contains(localBody, "上游采购订单号") {
		t.Fatalf("non-upstream order body must omit upstream order no line, got:\n%s", localBody)
	}
}

func TestProcurementSucceededRendersGreenDiscordCard(t *testing.T) {
	logService := NewLogService(&notificationLogRepositoryStub{})
	discordSender := &notificationDiscordStub{}
	setting := settingsmessaging.NotificationCenterDefaultSetting()
	setting.DefaultLocale = constants.LocaleZhCN
	setting.Channels.Discord = settingsmessaging.DiscordNotificationChannelSetting{
		Enabled:    true,
		Recipients: []string{"https://discord.com/api/webhooks/123456789012345678/secretTokenOK"},
	}

	service := NewService(notificationSettingsStub{notification: setting}, nil, nil, nil, logService, nil, nil, discordSender)
	err := service.dispatchSingleEvent(context.Background(), setting, queue.NotificationDispatchPayload{
		EventType: constants.NotificationEventProcurementSucceeded,
		BizType:   constants.NotificationBizTypeProcurement,
		BizID:     57,
		Locale:    constants.LocaleZhCN,
		Force:     true,
		Data: map[string]interface{}{
			"procurement_order_id": uint(57),
			"local_order_no":       "DJ20261210113452398656-01",
			"upstream_order_no":    "DJ20261210113759053672",
			"connection_name":      "aileaderme",
			"order_amount":         "370.00",
			"cost_amount":          "280.00",
			"profit_amount":        "+90.00",
			"currency":             "CNY",
			"order_time":           "2026-12-10 11:37:59",
			"items_raw": []map[string]interface{}{
				{
					"title_json":        map[string]interface{}{"zh-CN": "Claude 成品号续费"},
					"sku_snapshot_json": map[string]interface{}{"spec_values": map[string]interface{}{"zh-CN": "Claude Pro 美区"}},
					"quantity":          1,
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("dispatch procurement_succeeded failed: %v", err)
	}
	if len(discordSender.calls) != 1 {
		t.Fatalf("expected 1 discord call, got %d", len(discordSender.calls))
	}
	msg := discordSender.calls[0].message
	if msg.EventType != constants.NotificationEventProcurementSucceeded || msg.Title != "上游采购重新下单成功通知" {
		t.Fatalf("unexpected discord message header: %+v", msg)
	}
	for _, want := range []string{
		"本地订单号：DJ20261210113452398656-01",
		"采购单ID：#57",
		"上游采购订单号：DJ20261210113759053672",
		"采购成本：280.00 CNY",
		"订单利润：+90.00 CNY",
		"Claude 成品号续费 / Claude Pro 美区 x1",
	} {
		if !strings.Contains(msg.Body, want) {
			t.Fatalf("discord body missing %q, got:\n%s", want, msg.Body)
		}
	}
}

func TestOrderPaidDiscordIncludesInvoiceForDefaultAndLegacyTemplatesAndOmitsWithoutInvoice(t *testing.T) {
	invoiceSummary := strings.Join([]string{
		"开票类型：普票（3%）",
		"开票抬头：重庆大学",
		"开票税号：12100000400002697C",
		"发票邮箱：17636239185@163.com",
		"开票税额：3.94 CNY",
	}, "\n")

	t.Run("default template with invoice renders once", func(t *testing.T) {
		logService := NewLogService(&notificationLogRepositoryStub{})
		discordSender := &notificationDiscordStub{}
		setting := settingsmessaging.NotificationCenterDefaultSetting()
		setting.DefaultLocale = constants.LocaleZhCN
		setting.Channels.Discord = settingsmessaging.DiscordNotificationChannelSetting{
			Enabled:    true,
			Recipients: []string{"https://discord.com/api/webhooks/123456789012345678/secretTokenOK"},
		}
		service := NewService(notificationSettingsStub{notification: setting}, nil, nil, nil, logService, nil, nil, discordSender)

		err := service.dispatchSingleEvent(context.Background(), setting, queue.NotificationDispatchPayload{
			EventType: constants.NotificationEventOrderPaidSuccess,
			BizType:   constants.NotificationBizTypeOrder,
			BizID:     358,
			Locale:    constants.LocaleZhCN,
			Force:     true,
			Data: map[string]interface{}{
				"order_no":        "DJ20261223214543026108",
				"amount":          "135.19",
				"currency":        "CNY",
				"invoice_summary": invoiceSummary,
			},
		})
		if err != nil {
			t.Fatalf("dispatch failed: %v", err)
		}
		body := discordSender.calls[0].message.Body
		if strings.Count(body, "开票抬头：重庆大学") != 1 {
			t.Fatalf("expected invoice summary exactly once, got:\n%s", body)
		}
		if !strings.Contains(body, "订单金额：135.19 CNY") {
			t.Fatalf("expected actual paid amount in body, got:\n%s", body)
		}
	})

	t.Run("legacy saved template without invoice placeholder auto-appends", func(t *testing.T) {
		logService := NewLogService(&notificationLogRepositoryStub{})
		discordSender := &notificationDiscordStub{}
		setting := settingsmessaging.NotificationCenterDefaultSetting()
		setting.DefaultLocale = constants.LocaleZhCN
		setting.Templates.OrderPaidSuccess.ZHCN.Body = "订单号：{{order_no}}\n订单金额：{{amount}} {{currency}}"
		setting.Channels.Discord = settingsmessaging.DiscordNotificationChannelSetting{
			Enabled:    true,
			Recipients: []string{"https://discord.com/api/webhooks/123456789012345678/secretTokenOK"},
		}
		service := NewService(notificationSettingsStub{notification: setting}, nil, nil, nil, logService, nil, nil, discordSender)

		err := service.dispatchSingleEvent(context.Background(), setting, queue.NotificationDispatchPayload{
			EventType: constants.NotificationEventOrderPaidSuccess,
			BizType:   constants.NotificationBizTypeOrder,
			BizID:     358,
			Locale:    constants.LocaleZhCN,
			Force:     true,
			Data: map[string]interface{}{
				"order_no":        "DJ20261223214543026108",
				"amount":          "135.19",
				"currency":        "CNY",
				"invoice_summary": invoiceSummary,
			},
		})
		if err != nil {
			t.Fatalf("dispatch failed: %v", err)
		}
		body := discordSender.calls[0].message.Body
		if strings.Count(body, "开票抬头：重庆大学") != 1 || !strings.Contains(body, "开票税额：3.94 CNY") {
			t.Fatalf("expected auto-appended invoice summary once, got:\n%s", body)
		}
	})

	t.Run("default template without invoice omits invoice lines", func(t *testing.T) {
		logService := NewLogService(&notificationLogRepositoryStub{})
		discordSender := &notificationDiscordStub{}
		setting := settingsmessaging.NotificationCenterDefaultSetting()
		setting.DefaultLocale = constants.LocaleZhCN
		setting.Channels.Discord = settingsmessaging.DiscordNotificationChannelSetting{
			Enabled:    true,
			Recipients: []string{"https://discord.com/api/webhooks/123456789012345678/secretTokenOK"},
		}
		service := NewService(notificationSettingsStub{notification: setting}, nil, nil, nil, logService, nil, nil, discordSender)

		err := service.dispatchSingleEvent(context.Background(), setting, queue.NotificationDispatchPayload{
			EventType: constants.NotificationEventOrderPaidSuccess,
			BizType:   constants.NotificationBizTypeOrder,
			BizID:     356,
			Locale:    constants.LocaleZhCN,
			Force:     true,
			Data: map[string]interface{}{
				"order_no": "DJ20261221122454115037",
				"amount":   "126.88",
				"currency": "CNY",
			},
		})
		if err != nil {
			t.Fatalf("dispatch failed: %v", err)
		}
		body := discordSender.calls[0].message.Body
		if strings.Contains(body, "开票") || strings.Contains(body, "发票") {
			t.Fatalf("expected no invoice lines when not requested, got:\n%s", body)
		}
	})
}

func TestOrderPaidDiscordPrependsUserIDOnFirstLine(t *testing.T) {
	t.Run("default zh-CN template renders user_id once on line 1", func(t *testing.T) {
		logService := NewLogService(&notificationLogRepositoryStub{})
		discordSender := &notificationDiscordStub{}
		setting := settingsmessaging.NotificationCenterDefaultSetting()
		setting.DefaultLocale = constants.LocaleZhCN
		setting.Channels.Discord = settingsmessaging.DiscordNotificationChannelSetting{
			Enabled:    true,
			Recipients: []string{"https://discord.com/api/webhooks/123456789012345678/secretTokenOK"},
		}
		service := NewService(notificationSettingsStub{notification: setting}, nil, nil, nil, logService, nil, nil, discordSender)

		err := service.dispatchSingleEvent(context.Background(), setting, queue.NotificationDispatchPayload{
			EventType: constants.NotificationEventOrderPaidSuccess,
			BizType:   constants.NotificationBizTypeOrder,
			BizID:     380,
			Locale:    constants.LocaleZhCN,
			Force:     true,
			Data: map[string]interface{}{
				"user_id":        "14",
				"customer_label": "liminglin2602 <liminglin2602@163.com>",
				"order_no":       "DJ20261228084437012464",
				"amount":         "126.88",
				"currency":       "CNY",
			},
		})
		if err != nil {
			t.Fatalf("dispatch failed: %v", err)
		}
		body := discordSender.calls[0].message.Body
		if !strings.HasPrefix(body, "用户ID：14\n购买人：") {
			t.Fatalf("expected user_id on first line before customer, got:\n%s", body)
		}
		if strings.Count(body, "用户ID：14") != 1 {
			t.Fatalf("expected user_id exactly once, got:\n%s", body)
		}
	})

	t.Run("legacy saved template without user_id placeholder auto-prepends", func(t *testing.T) {
		logService := NewLogService(&notificationLogRepositoryStub{})
		discordSender := &notificationDiscordStub{}
		setting := settingsmessaging.NotificationCenterDefaultSetting()
		setting.DefaultLocale = constants.LocaleZhCN
		setting.Templates.OrderPaidSuccess.ZHCN.Body = "购买人：{{customer_label}}\n订单号：{{order_no}}"
		setting.Channels.Discord = settingsmessaging.DiscordNotificationChannelSetting{
			Enabled:    true,
			Recipients: []string{"https://discord.com/api/webhooks/123456789012345678/secretTokenOK"},
		}
		service := NewService(notificationSettingsStub{notification: setting}, nil, nil, nil, logService, nil, nil, discordSender)

		err := service.dispatchSingleEvent(context.Background(), setting, queue.NotificationDispatchPayload{
			EventType: constants.NotificationEventOrderPaidSuccess,
			BizType:   constants.NotificationBizTypeOrder,
			BizID:     380,
			Locale:    constants.LocaleZhCN,
			Force:     true,
			Data: map[string]interface{}{
				"user_id":        "14",
				"customer_label": "liminglin2602 <liminglin2602@163.com>",
				"order_no":       "DJ20261228084437012464",
			},
		})
		if err != nil {
			t.Fatalf("dispatch failed: %v", err)
		}
		body := discordSender.calls[0].message.Body
		if !strings.HasPrefix(body, "用户ID：14\n购买人：") {
			t.Fatalf("expected auto-prepended user_id on first line, got:\n%s", body)
		}
	})

	t.Run("guest order maps user_id 0 to localized guest label", func(t *testing.T) {
		for _, tc := range []struct {
			locale string
			want   string
		}{
			{locale: constants.LocaleZhCN, want: "用户ID：游客\n"},
			{locale: constants.LocaleEnUS, want: "User ID: Guest\n"},
		} {
			logService := NewLogService(&notificationLogRepositoryStub{})
			discordSender := &notificationDiscordStub{}
			setting := settingsmessaging.NotificationCenterDefaultSetting()
			setting.DefaultLocale = tc.locale
			setting.Channels.Discord = settingsmessaging.DiscordNotificationChannelSetting{
				Enabled:    true,
				Recipients: []string{"https://discord.com/api/webhooks/123456789012345678/secretTokenOK"},
			}
			service := NewService(notificationSettingsStub{notification: setting}, nil, nil, nil, logService, nil, nil, discordSender)

			err := service.dispatchSingleEvent(context.Background(), setting, queue.NotificationDispatchPayload{
				EventType: constants.NotificationEventOrderPaidSuccess,
				BizType:   constants.NotificationBizTypeOrder,
				BizID:     381,
				Locale:    tc.locale,
				Force:     true,
				Data: map[string]interface{}{
					"user_id":        "0",
					"customer_type":  "guest",
					"customer_label": "guest@example.com",
					"order_no":       "DJ20261228090000000001",
				},
			})
			if err != nil {
				t.Fatalf("dispatch %s failed: %v", tc.locale, err)
			}
			body := discordSender.calls[0].message.Body
			if !strings.HasPrefix(body, tc.want) {
				t.Fatalf("locale %s: expected prefix %q, got:\n%s", tc.locale, tc.want, body)
			}
		}
	})

	t.Run("SendTest renders user_id 1001 on first line", func(t *testing.T) {
		logService := NewLogService(&notificationLogRepositoryStub{})
		discordSender := &notificationDiscordStub{}
		setting := settingsmessaging.NotificationCenterDefaultSetting()
		setting.DefaultLocale = constants.LocaleZhCN
		setting.Channels.Discord = settingsmessaging.DiscordNotificationChannelSetting{
			Enabled:    true,
			Recipients: []string{"https://discord.com/api/webhooks/123456789012345678/secretTokenOK"},
		}
		service := NewService(notificationSettingsStub{notification: setting}, nil, nil, nil, logService, nil, nil, discordSender)

		err := service.SendTest(context.Background(), contract.TestSendInput{
			Channel: constants.NotificationChannelDiscord,
			Target:  "https://discord.com/api/webhooks/123456789012345678/secretTokenOK",
			Scene:   constants.NotificationEventOrderPaidSuccess,
			Locale:  constants.LocaleZhCN,
		})
		if err != nil {
			t.Fatalf("SendTest failed: %v", err)
		}
		body := discordSender.calls[0].message.Body
		if !strings.HasPrefix(body, "用户ID：1001\n购买人：") {
			t.Fatalf("expected SendTest user_id 1001 on first line, got:\n%s", body)
		}
	})
}

func TestOrderPaidDiscordIncludesCouponDiscountForDefaultAndLegacyTemplates(t *testing.T) {
	t.Run("default zh-CN template with coupon renders once after amount", func(t *testing.T) {
		logService := NewLogService(&notificationLogRepositoryStub{})
		discordSender := &notificationDiscordStub{}
		setting := settingsmessaging.NotificationCenterDefaultSetting()
		setting.DefaultLocale = constants.LocaleZhCN
		setting.Channels.Discord = settingsmessaging.DiscordNotificationChannelSetting{
			Enabled:    true,
			Recipients: []string{"https://discord.com/api/webhooks/123456789012345678/secretTokenOK"},
		}
		service := NewService(notificationSettingsStub{notification: setting}, nil, nil, nil, logService, nil, nil, discordSender)

		err := service.dispatchSingleEvent(context.Background(), setting, queue.NotificationDispatchPayload{
			EventType: constants.NotificationEventOrderPaidSuccess,
			BizType:   constants.NotificationBizTypeOrder,
			BizID:     382,
			Locale:    constants.LocaleZhCN,
			Force:     true,
			Data: map[string]interface{}{
				"user_id":                "15",
				"order_no":               "DJ20261229151949550439",
				"amount":                 "690.20",
				"currency":               "CNY",
				"coupon_used":            "true",
				"coupon_discount_amount": "10.00",
				"cost_amount":            "630.00",
				"profit_amount":          "+50.00",
			},
		})
		if err != nil {
			t.Fatalf("dispatch failed: %v", err)
		}
		body := discordSender.calls[0].message.Body
		if !strings.Contains(body, "订单金额：690.20 CNY\n优惠券抵扣：是（-10.00 CNY）") {
			t.Fatalf("expected coupon discount right after amount, got:\n%s", body)
		}
		if strings.Count(body, "优惠券抵扣：") != 1 {
			t.Fatalf("expected coupon discount line exactly once, got:\n%s", body)
		}
	})

	t.Run("default zh-CN template without coupon renders no", func(t *testing.T) {
		logService := NewLogService(&notificationLogRepositoryStub{})
		discordSender := &notificationDiscordStub{}
		setting := settingsmessaging.NotificationCenterDefaultSetting()
		setting.DefaultLocale = constants.LocaleZhCN
		setting.Channels.Discord = settingsmessaging.DiscordNotificationChannelSetting{
			Enabled:    true,
			Recipients: []string{"https://discord.com/api/webhooks/123456789012345678/secretTokenOK"},
		}
		service := NewService(notificationSettingsStub{notification: setting}, nil, nil, nil, logService, nil, nil, discordSender)

		err := service.dispatchSingleEvent(context.Background(), setting, queue.NotificationDispatchPayload{
			EventType: constants.NotificationEventOrderPaidSuccess,
			BizType:   constants.NotificationBizTypeOrder,
			BizID:     380,
			Locale:    constants.LocaleZhCN,
			Force:     true,
			Data: map[string]interface{}{
				"user_id":                "14",
				"order_no":               "DJ20261228084437012464",
				"amount":                 "126.88",
				"currency":               "CNY",
				"coupon_used":            "false",
				"coupon_discount_amount": "0.00",
			},
		})
		if err != nil {
			t.Fatalf("dispatch failed: %v", err)
		}
		body := discordSender.calls[0].message.Body
		if !strings.Contains(body, "订单金额：126.88 CNY\n优惠券抵扣：否") {
			t.Fatalf("expected coupon discount no right after amount, got:\n%s", body)
		}
	})

	t.Run("legacy saved template without coupon placeholder auto-inserts after amount", func(t *testing.T) {
		logService := NewLogService(&notificationLogRepositoryStub{})
		discordSender := &notificationDiscordStub{}
		setting := settingsmessaging.NotificationCenterDefaultSetting()
		setting.DefaultLocale = constants.LocaleZhCN
		setting.Templates.OrderPaidSuccess.ZHCN.Body = "用户ID：{{user_id}}\n订单号：{{order_no}}\n订单金额：{{amount}} {{currency}}\n订单利润：{{profit_amount}} {{currency}}"
		setting.Channels.Discord = settingsmessaging.DiscordNotificationChannelSetting{
			Enabled:    true,
			Recipients: []string{"https://discord.com/api/webhooks/123456789012345678/secretTokenOK"},
		}
		service := NewService(notificationSettingsStub{notification: setting}, nil, nil, nil, logService, nil, nil, discordSender)

		err := service.dispatchSingleEvent(context.Background(), setting, queue.NotificationDispatchPayload{
			EventType: constants.NotificationEventOrderPaidSuccess,
			BizType:   constants.NotificationBizTypeOrder,
			BizID:     382,
			Locale:    constants.LocaleZhCN,
			Force:     true,
			Data: map[string]interface{}{
				"user_id":                "15",
				"order_no":               "DJ20261229151949550439",
				"amount":                 "690.20",
				"currency":               "CNY",
				"coupon_used":            "true",
				"coupon_discount_amount": "10.00",
				"profit_amount":          "+50.00",
			},
		})
		if err != nil {
			t.Fatalf("dispatch failed: %v", err)
		}
		body := discordSender.calls[0].message.Body
		want := "用户ID：15\n订单号：DJ20261229151949550439\n订单金额：690.20 CNY\n优惠券抵扣：是（-10.00 CNY）\n订单利润：+50.00 CNY"
		if body != want {
			t.Fatalf("unexpected legacy template body:\ngot:\n%s\n\nwant:\n%s", body, want)
		}
	})
}

type recordingEmailCall struct {
	recipient string
	subject   string
	body      string
}

type recordingNotificationEmailStub struct {
	calls []recordingEmailCall
}

func (s *recordingNotificationEmailStub) SendCustomEmail(recipient, subject, body string) error {
	s.calls = append(s.calls, recordingEmailCall{
		recipient: recipient,
		subject:   subject,
		body:      body,
	})
	return nil
}

func TestDiscordMentionUserIDsDoNotAffectEmailTemplate(t *testing.T) {
	logService := NewLogService(&notificationLogRepositoryStub{})
	emailSender := &recordingNotificationEmailStub{}
	discordSender := &notificationDiscordStub{}
	setting := settingsmessaging.NotificationCenterDefaultSetting()
	setting.DefaultLocale = constants.LocaleZhCN
	setting.Channels.Email = settingsmessaging.NotificationChannelSetting{
		Enabled:    true,
		Recipients: []string{"admin@example.com"},
	}
	setting.Channels.Discord = settingsmessaging.DiscordNotificationChannelSetting{
		Enabled:        true,
		Recipients:     []string{"https://discord.com/api/webhooks/123456789012345678/secretTokenOK"},
		MentionUserIDs: []string{"123456789012345678"},
	}
	service := NewService(notificationSettingsStub{notification: setting}, emailSender, nil, nil, logService, nil, nil, discordSender)

	err := service.dispatchSingleEvent(context.Background(), setting, queue.NotificationDispatchPayload{
		EventType: constants.NotificationEventOrderPaidSuccess,
		BizType:   constants.NotificationBizTypeOrder,
		BizID:     390,
		Locale:    constants.LocaleZhCN,
		Force:     true,
		Data: map[string]interface{}{
			"user_id":  "15",
			"order_no": "DJ202612310002",
			"amount":   "100.00",
			"currency": "CNY",
		},
	})
	if err != nil {
		t.Fatalf("dispatch failed: %v", err)
	}
	if len(emailSender.calls) != 1 || len(discordSender.calls) != 1 {
		t.Fatalf("expected 1 email and 1 discord call, got email=%d discord=%d", len(emailSender.calls), len(discordSender.calls))
	}
	if !reflect.DeepEqual(discordSender.calls[0].message.MentionUserIDs, []string{"123456789012345678"}) {
		t.Fatalf("expected discord mention_user_ids forwarded, got %#v", discordSender.calls[0].message.MentionUserIDs)
	}
	if strings.Contains(discordSender.calls[0].message.Body, "123456789012345678") {
		t.Fatalf("discord message body must stay clean without mention id, got:\n%s", discordSender.calls[0].message.Body)
	}
	if strings.Contains(emailSender.calls[0].subject, "123456789012345678") || strings.Contains(emailSender.calls[0].body, "123456789012345678") {
		t.Fatalf("email notification must not contain discord mention id: subject=%q body=%q", emailSender.calls[0].subject, emailSender.calls[0].body)
	}

	if err := service.SendTest(context.Background(), contract.TestSendInput{
		Channel: constants.NotificationChannelDiscord,
		Target:  "https://discord.com/api/webhooks/123456789012345678/secretTokenOK",
		Scene:   constants.NotificationEventOrderPaidSuccess,
		Locale:  constants.LocaleZhCN,
	}); err != nil {
		t.Fatalf("SendTest discord failed: %v", err)
	}
	if len(discordSender.calls) != 2 {
		t.Fatalf("expected 2 discord calls after SendTest, got %d", len(discordSender.calls))
	}
	if !reflect.DeepEqual(discordSender.calls[1].message.MentionUserIDs, []string{"123456789012345678"}) {
		t.Fatalf("expected SendTest discord mention_user_ids forwarded, got %#v", discordSender.calls[1].message.MentionUserIDs)
	}
	if strings.Contains(discordSender.calls[1].message.Body, "123456789012345678") {
		t.Fatalf("SendTest discord body must stay clean without mention id, got:\n%s", discordSender.calls[1].message.Body)
	}
}
