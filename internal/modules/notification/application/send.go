package application

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/logger"
	"github.com/dujiao-next/internal/modules/notification/application/format"
	"github.com/dujiao-next/internal/modules/notification/contract"
	settingsmessaging "github.com/dujiao-next/internal/modules/settings/schema/messaging"
	"github.com/dujiao-next/internal/queue"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/shared/outboundctx"
)

func detachOutboundRequestContext(parent context.Context) (context.Context, context.CancelFunc) {
	return outboundctx.Detach(parent, outboundctx.DefaultTimeout)
}

// SendTest 测试发送通知
func (s *Service) SendTest(ctx context.Context, input contract.TestSendInput) error {
	if s == nil {
		return contract.ErrSendFailed
	}
	channel := strings.ToLower(strings.TrimSpace(input.Channel))
	target := strings.TrimSpace(input.Target)
	if channel == "" || target == "" {
		return contract.ErrConfigInvalid
	}

	setting, err := s.settingService.GetNotificationCenterSetting()
	if err != nil {
		return err
	}
	scene := strings.ToLower(strings.TrimSpace(input.Scene))
	if scene == "" {
		scene = constants.NotificationEventExceptionAlert
	}
	template := setting.Templates.TemplateByEvent(scene).ResolveLocaleTemplate(format.ResolveLocale(input.Locale, setting.DefaultLocale))
	variables := format.CloneVariables(input.Variables)
	if variables == nil {
		variables = map[string]interface{}{}
	}
	locale := format.ResolveLocale(input.Locale, setting.DefaultLocale)
	format.ApplyTestVariables(variables, format.BuildTestVariables(scene, locale))
	variables["event_type"] = scene
	variables["message"] = format.PickMessage(variables["message"], "test message")
	title := format.RenderTemplate(template.Title, variables)
	body := format.RenderTemplate(template.Body, variables)
	if scene == constants.NotificationEventOrderPaidSuccess {
		body = format.PrependOrderUserIDIfMissing(template.Body, body, locale, variables)
		body = format.InsertOrderCouponDiscountIfMissing(template.Body, body, locale, variables)
		body = format.AppendInvoiceSummaryIfMissing(template.Body, body, variables)
	}
	if strings.TrimSpace(body) == "" {
		body = title
	}
	if strings.TrimSpace(title) == "" {
		title = "Notification Test"
	}

	switch channel {
	case constants.NotificationChannelEmail:
		sendErr := contract.ErrSendFailed
		if s.emailService != nil {
			sendErr = s.emailService.SendCustomEmail(target, title, body)
		}
		s.recordSendAttempt(notificationSendAttempt{
			eventType: scene,
			channel:   channel,
			recipient: target,
			locale:    locale,
			title:     title,
			body:      body,
			variables: variables,
			isTest:    true,
			sendErr:   sendErr,
		})
		return sendErr
	case constants.NotificationChannelTelegram:
		sendErr := contract.ErrSendFailed
		gatewayCtx, cancel := detachOutboundRequestContext(ctx)
		defer cancel()
		if s.telegramSender != nil {
			sendErr = s.telegramSender.SendMessage(gatewayCtx, target, format.ComposePlainTextMessage(title, body))
		}
		s.recordSendAttempt(notificationSendAttempt{
			eventType: scene,
			channel:   channel,
			recipient: target,
			locale:    locale,
			title:     title,
			body:      body,
			variables: variables,
			isTest:    true,
			sendErr:   sendErr,
		})
		return sendErr
	case constants.NotificationChannelFeishu:
		sendErr := contract.ErrSendFailed
		gatewayCtx, cancel := detachOutboundRequestContext(ctx)
		defer cancel()
		if s.feishuSender != nil {
			feishu := setting.Channels.Feishu
			sendErr = s.feishuSender.SendMessage(
				gatewayCtx,
				feishu.AppID,
				feishu.AppSecret,
				feishu.ReceiveIDType,
				target,
				format.ComposePlainTextMessage(title, body),
			)
		}
		s.recordSendAttempt(notificationSendAttempt{
			eventType: scene,
			channel:   channel,
			recipient: target,
			locale:    locale,
			title:     title,
			body:      body,
			variables: variables,
			isTest:    true,
			sendErr:   sendErr,
		})
		return sendErr
	case constants.NotificationChannelDiscord:
		sendErr := contract.ErrSendFailed
		gatewayCtx, cancel := detachOutboundRequestContext(ctx)
		defer cancel()
		if s.discordSender != nil {
			sendErr = s.discordSender.SendMessage(
				gatewayCtx,
				setting.Channels.Discord.BotToken,
				target,
				contract.DiscordMessage{
					EventType:      scene,
					AlertLevel:     format.PickMessage(variables["alert_level"], ""),
					Locale:         locale,
					Title:          title,
					Body:           body,
					MentionUserIDs: setting.Channels.Discord.MentionUserIDs,
				},
			)
		}
		s.recordSendAttempt(notificationSendAttempt{
			eventType: scene,
			channel:   channel,
			recipient: settingsmessaging.RedactDiscordRecipient(target),
			locale:    locale,
			title:     title,
			body:      body,
			variables: variables,
			isTest:    true,
			sendErr:   sendErr,
		})
		return sendErr
	default:
		return contract.ErrConfigInvalid
	}
}

func (s *Service) dispatchSingleEvent(ctx context.Context, setting settingsmessaging.NotificationCenterSetting, payload queue.NotificationDispatchPayload) error {
	locale := format.ResolveLocale(payload.Locale, setting.DefaultLocale)
	if strings.EqualFold(strings.TrimSpace(payload.EventType), constants.NotificationEventOrderPaidSuccess) {
		requeued, err := s.resolveOrderPaidProcurement(&payload, locale)
		if err != nil {
			return err
		}
		if requeued {
			return nil
		}
	}

	if !payload.Force {
		ok, err := acquireNotificationDedupe(ctx, setting.DedupeTTLSeconds, payload)
		if err != nil {
			logger.Warnw("notification_dedupe_failed", "event_type", payload.EventType, "error", err)
		}
		if err == nil && !ok {
			return nil
		}
	}

	template := setting.Templates.TemplateByEvent(payload.EventType).ResolveLocaleTemplate(locale)
	variables := format.BuildTemplateVariablesForLocale(payload, locale)
	title := format.RenderTemplate(template.Title, variables)
	body := format.RenderTemplate(template.Body, variables)
	if strings.EqualFold(strings.TrimSpace(payload.EventType), constants.NotificationEventOrderPaidSuccess) {
		body = format.PrependOrderUserIDIfMissing(template.Body, body, locale, variables)
		body = format.InsertOrderCouponDiscountIfMissing(template.Body, body, locale, variables)
		body = format.AppendInvoiceSummaryIfMissing(template.Body, body, variables)
	}
	if strings.TrimSpace(body) == "" {
		body = title
	}
	if strings.TrimSpace(title) == "" {
		title = "Notification"
	}

	var firstErr error
	if setting.Channels.Email.Enabled && len(setting.Channels.Email.Recipients) > 0 {
		for _, recipient := range setting.Channels.Email.Recipients {
			var sendErr error
			if s.emailService == nil {
				sendErr = contract.ErrSendFailed
			} else {
				sendErr = s.emailService.SendCustomEmail(recipient, title, body)
			}
			s.recordSendAttempt(notificationSendAttempt{
				eventType: payload.EventType,
				bizType:   payload.BizType,
				bizID:     payload.BizID,
				channel:   constants.NotificationChannelEmail,
				recipient: recipient,
				locale:    locale,
				title:     title,
				body:      body,
				variables: variables,
				sendErr:   sendErr,
			})
			if sendErr != nil {
				logger.Warnw("notification_email_send_failed",
					"event_type", payload.EventType,
					"biz_type", payload.BizType,
					"biz_id", payload.BizID,
					"recipient", recipient,
					"error", sendErr,
				)
				if firstErr == nil {
					firstErr = sendErr
				}
			}
		}
	}
	if setting.Channels.Telegram.Enabled && len(setting.Channels.Telegram.Recipients) > 0 {
		message := format.ComposePlainTextMessage(title, body)
		for _, recipient := range setting.Channels.Telegram.Recipients {
			var sendErr error
			if s.telegramSender == nil {
				sendErr = contract.ErrSendFailed
			} else {
				sendErr = s.telegramSender.SendMessage(ctx, recipient, message)
			}
			s.recordSendAttempt(notificationSendAttempt{
				eventType: payload.EventType,
				bizType:   payload.BizType,
				bizID:     payload.BizID,
				channel:   constants.NotificationChannelTelegram,
				recipient: recipient,
				locale:    locale,
				title:     title,
				body:      body,
				variables: variables,
				sendErr:   sendErr,
			})
			if sendErr != nil {
				logger.Warnw("notification_telegram_send_failed",
					"event_type", payload.EventType,
					"biz_type", payload.BizType,
					"biz_id", payload.BizID,
					"recipient", recipient,
					"error", sendErr,
				)
				if firstErr == nil {
					firstErr = sendErr
				}
			}
		}
	}
	if setting.Channels.Feishu.Enabled && len(setting.Channels.Feishu.Recipients) > 0 {
		message := format.ComposePlainTextMessage(title, body)
		for _, recipient := range setting.Channels.Feishu.Recipients {
			var sendErr error
			if s.feishuSender == nil {
				sendErr = contract.ErrSendFailed
			} else {
				sendErr = s.feishuSender.SendMessage(
					ctx,
					setting.Channels.Feishu.AppID,
					setting.Channels.Feishu.AppSecret,
					setting.Channels.Feishu.ReceiveIDType,
					recipient,
					message,
				)
			}
			s.recordSendAttempt(notificationSendAttempt{
				eventType: payload.EventType,
				bizType:   payload.BizType,
				bizID:     payload.BizID,
				channel:   constants.NotificationChannelFeishu,
				recipient: recipient,
				locale:    locale,
				title:     title,
				body:      body,
				variables: variables,
				sendErr:   sendErr,
			})
			if sendErr != nil {
				logger.Warnw("notification_feishu_send_failed",
					"event_type", payload.EventType,
					"biz_type", payload.BizType,
					"biz_id", payload.BizID,
					"recipient", recipient,
					"error", sendErr,
				)
				if firstErr == nil {
					firstErr = sendErr
				}
			}
		}
	}
	if setting.Channels.Discord.Enabled && len(setting.Channels.Discord.Recipients) > 0 {
		discordMsg := contract.DiscordMessage{
			EventType:      payload.EventType,
			AlertLevel:     format.PickMessage(variables["alert_level"], ""),
			Locale:         locale,
			Title:          title,
			Body:           body,
			MentionUserIDs: setting.Channels.Discord.MentionUserIDs,
		}
		for _, recipient := range setting.Channels.Discord.Recipients {
			var sendErr error
			if s.discordSender == nil {
				sendErr = contract.ErrSendFailed
			} else {
				sendErr = s.discordSender.SendMessage(
					ctx,
					setting.Channels.Discord.BotToken,
					recipient,
					discordMsg,
				)
			}
			redactedRecipient := settingsmessaging.RedactDiscordRecipient(recipient)
			s.recordSendAttempt(notificationSendAttempt{
				eventType: payload.EventType,
				bizType:   payload.BizType,
				bizID:     payload.BizID,
				channel:   constants.NotificationChannelDiscord,
				recipient: redactedRecipient,
				locale:    locale,
				title:     title,
				body:      body,
				variables: variables,
				sendErr:   sendErr,
			})
			if sendErr != nil {
				logger.Warnw("notification_discord_send_failed",
					"event_type", payload.EventType,
					"biz_type", payload.BizType,
					"biz_id", payload.BizID,
					"recipient", redactedRecipient,
					"error", sendErr,
				)
				if firstErr == nil {
					firstErr = sendErr
				}
			}
		}
	}
	if firstErr != nil {
		return fmt.Errorf("%w: %v", contract.ErrSendFailed, firstErr)
	}
	return nil
}

type notificationSendAttempt struct {
	eventType string
	bizType   string
	bizID     uint
	channel   string
	recipient string
	locale    string
	title     string
	body      string
	variables map[string]interface{}
	isTest    bool
	sendErr   error
}

func (s *Service) recordSendAttempt(attempt notificationSendAttempt) {
	if s == nil || s.logService == nil {
		return
	}
	status := notificationLogStatusSuccess
	errMessage := ""
	if attempt.sendErr != nil {
		status = notificationLogStatusFailed
		errMessage = attempt.sendErr.Error()
	}
	if err := s.logService.Record(LogRecordInput{
		EventType:    attempt.eventType,
		BizType:      attempt.bizType,
		BizID:        attempt.bizID,
		Channel:      attempt.channel,
		Recipient:    attempt.recipient,
		Locale:       attempt.locale,
		Title:        attempt.title,
		Body:         attempt.body,
		Status:       status,
		ErrorMessage: errMessage,
		IsTest:       attempt.isTest,
		Variables:    notificationVariablesToJSON(attempt.variables),
	}); err != nil {
		logger.Warnw("notification_log_record_failed",
			"event_type", attempt.eventType,
			"biz_type", attempt.bizType,
			"biz_id", attempt.bizID,
			"channel", attempt.channel,
			"recipient", attempt.recipient,
			"error", err,
		)
	}
}

func notificationVariablesToJSON(data map[string]interface{}) jsonmap.JSON {
	if len(data) == 0 {
		return jsonmap.JSON{}
	}
	result := make(jsonmap.JSON, len(data))
	for key, value := range data {
		result[key] = value
	}
	return result
}

var orderPaidProcurementWaitDelays = []time.Duration{
	2 * time.Second,
	2 * time.Second,
	3 * time.Second,
	3 * time.Second,
	4 * time.Second,
}

func shouldAwaitOrderPaidProcurement(data map[string]interface{}) bool {
	if len(data) == 0 {
		return false
	}
	if format.PickMessage(data["upstream_order_no"], "") != "" {
		return false
	}
	return expectedOrderProcurementCount(data) > 0
}

func expectedOrderProcurementCount(data map[string]interface{}) int {
	if count := parsePositiveNotificationInt(data["expected_procurement_count"]); count > 0 {
		return count
	}
	if parsePositiveNotificationInt(data["upstream_item_count"]) > 0 {
		return 1
	}
	return 0
}

func parsePositiveNotificationInt(raw interface{}) int {
	text := format.PickMessage(raw, "")
	if text == "" {
		return 0
	}
	val, err := strconv.Atoi(text)
	if err != nil || val <= 0 {
		return 0
	}
	return val
}

func parseNotificationLocalOrderIDs(raw interface{}, fallbackBizID uint) []uint {
	seen := make(map[uint]struct{})
	result := make([]uint, 0, 2)
	addID := func(id uint) {
		if id == 0 {
			return
		}
		if _, exists := seen[id]; exists {
			return
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}

	for _, part := range strings.Split(format.PickMessage(raw, ""), ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if parsed, err := strconv.ParseUint(part, 10, 64); err == nil && parsed > 0 {
			addID(uint(parsed))
		}
	}
	if len(result) == 0 && fallbackBizID > 0 {
		addID(fallbackBizID)
	}
	return result
}

func (s *Service) resolveOrderPaidProcurement(payload *queue.NotificationDispatchPayload, locale string) (bool, error) {
	if s == nil || s.procurementReader == nil || payload == nil {
		return false, nil
	}
	if !shouldAwaitOrderPaidProcurement(payload.Data) {
		return false, nil
	}
	expectedCount := expectedOrderProcurementCount(payload.Data)
	localOrderIDs := parseNotificationLocalOrderIDs(payload.Data["local_order_ids"], payload.BizID)
	if len(localOrderIDs) == 0 {
		return false, nil
	}

	procs, err := s.procurementReader.ListByLocalOrderIDs(localOrderIDs)
	if err != nil {
		logger.Warnw("notification_lookup_order_procurements_failed",
			"order_id", payload.BizID,
			"local_order_ids", localOrderIDs,
			"error", err,
		)
	}

	sort.Slice(procs, func(i, j int) bool {
		return procs[i].ID < procs[j].ID
	})

	allSettled := err == nil && len(procs) >= expectedCount
	for _, item := range procs {
		status := strings.ToLower(strings.TrimSpace(item.Status))
		if strings.TrimSpace(item.UpstreamOrderNo) == "" && (status == "" || status == constants.ProcurementStatusPending) {
			allSettled = false
			break
		}
	}

	if !allSettled {
		waitAttempt := parsePositiveNotificationInt(payload.Data["_proc_wait_attempt"])
		if waitAttempt < len(orderPaidProcurementWaitDelays) {
			if delayedQueue, ok := s.queueClient.(contract.DelayedDispatchQueue); ok && delayedQueue != nil {
				nextData := format.CloneVariables(payload.Data)
				if nextData == nil {
					nextData = map[string]interface{}{}
				}
				nextData["_proc_wait_attempt"] = fmt.Sprintf("%d", waitAttempt+1)
				nextPayload := *payload
				nextPayload.Data = nextData
				if enqueueErr := delayedQueue.EnqueueNotificationDispatchAfter(nextPayload, 5, orderPaidProcurementWaitDelays[waitAttempt]); enqueueErr == nil {
					return true, nil
				} else {
					logger.Warnw("notification_requeue_order_paid_procurement_failed",
						"order_id", payload.BizID,
						"attempt", waitAttempt+1,
						"error", enqueueErr,
					)
				}
			}
		}
	}

	if len(procs) == 0 {
		return false, nil
	}

	upstreamOrderNos := make([]string, 0, len(procs))
	procurementIDs := make([]string, 0, len(procs))
	for _, item := range procs {
		procurementIDs = append(procurementIDs, fmt.Sprintf("#%d", item.ID))
		if upstreamNo := strings.TrimSpace(item.UpstreamOrderNo); upstreamNo != "" {
			upstreamOrderNos = append(upstreamOrderNos, upstreamNo)
			continue
		}
		status := strings.ToLower(strings.TrimSpace(item.Status))
		failed := status == constants.ProcurementStatusFailed || status == constants.ProcurementStatusRejected
		upstreamOrderNos = append(upstreamOrderNos, formatProcurementOrderFallback(locale, item.ID, failed))
	}

	if payload.Data == nil {
		payload.Data = map[string]interface{}{}
	}
	payload.Data["upstream_order_no"] = strings.Join(upstreamOrderNos, ", ")
	payload.Data["procurement_order_id"] = strings.Join(procurementIDs, ", ")
	return false, nil
}

func formatProcurementOrderFallback(locale string, procurementID uint, failed bool) string {
	switch locale {
	case constants.LocaleZhTW:
		if failed {
			return fmt.Sprintf("#%d（下單失敗）", procurementID)
		}
		return fmt.Sprintf("#%d（提交中）", procurementID)
	case constants.LocaleEnUS:
		if failed {
			return fmt.Sprintf("#%d (Failed)", procurementID)
		}
		return fmt.Sprintf("#%d (Submitting)", procurementID)
	default:
		if failed {
			return fmt.Sprintf("#%d（下单失败）", procurementID)
		}
		return fmt.Sprintf("#%d（提交中）", procurementID)
	}
}
