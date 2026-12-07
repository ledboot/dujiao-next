package application

import (
	"context"
	"strings"
	"time"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/modules/notification/application/format"
	"github.com/dujiao-next/internal/modules/notification/contract"
	"github.com/dujiao-next/internal/queue"
)

// Service 通知中心服务。
type Service struct {
	settingService    contract.SettingsReader
	emailService      contract.EmailSender
	queueClient       contract.DispatchQueue
	dashboardSvc      contract.DashboardAlertReader
	logService        *LogService
	telegramSender    contract.TelegramSender
	feishuSender      contract.FeishuSender
	discordSender     contract.DiscordSender
	procurementReader contract.ProcurementOrderReader
}

// SetProcurementReader 注入采购单查询接口，用于在订单支付成功通知中补齐上游采购订单号。
func (s *Service) SetProcurementReader(reader contract.ProcurementOrderReader) {
	if s == nil {
		return
	}
	s.procurementReader = reader
}

// NewService 创建通知中心服务。
func NewService(
	settingService contract.SettingsReader,
	emailService contract.EmailSender,
	queueClient contract.DispatchQueue,
	dashboardSvc contract.DashboardAlertReader,
	logService *LogService,
	telegramSender contract.TelegramSender,
	feishuSender contract.FeishuSender,
	discordSender contract.DiscordSender,
) *Service {
	return &Service{
		settingService: settingService,
		emailService:   emailService,
		queueClient:    queueClient,
		dashboardSvc:   dashboardSvc,
		logService:     logService,
		telegramSender: telegramSender,
		feishuSender:   feishuSender,
		discordSender:  discordSender,
	}
}

// Enqueue 入队通知任务
func (s *Service) Enqueue(input contract.EnqueueInput) error {
	eventType := strings.ToLower(strings.TrimSpace(input.EventType))
	if !isNotificationEventSupported(eventType) {
		return contract.ErrEventInvalid
	}
	if s == nil || s.queueClient == nil {
		return nil
	}

	payload := queue.NotificationDispatchPayload{
		EventType: eventType,
		BizType:   strings.TrimSpace(input.BizType),
		BizID:     input.BizID,
		Locale:    strings.TrimSpace(input.Locale),
		Force:     input.Force,
		Data:      format.JSONToMap(input.Data),
	}
	if eventType == constants.NotificationEventOrderPaidSuccess && shouldAwaitOrderPaidProcurement(payload.Data) {
		if delayedQueue, ok := s.queueClient.(contract.DelayedDispatchQueue); ok && delayedQueue != nil {
			return delayedQueue.EnqueueNotificationDispatchAfter(payload, 5, 2*time.Second)
		}
	}
	return s.queueClient.EnqueueNotificationDispatch(payload, 5)
}

// Dispatch 处理通知分发任务
func (s *Service) Dispatch(ctx context.Context, payload queue.NotificationDispatchPayload) error {
	if s == nil {
		return nil
	}
	eventType := strings.ToLower(strings.TrimSpace(payload.EventType))
	if !isNotificationEventSupported(eventType) {
		return contract.ErrEventInvalid
	}

	setting, err := s.settingService.GetNotificationCenterSetting()
	if err != nil {
		return err
	}
	if !setting.Scenes.IsSceneEnabled(eventType) {
		return nil
	}

	if eventType == constants.NotificationEventExceptionAlertCheck {
		return s.dispatchExceptionAlertCheck(ctx, setting, payload)
	}
	return s.dispatchSingleEvent(ctx, setting, payload)
}
