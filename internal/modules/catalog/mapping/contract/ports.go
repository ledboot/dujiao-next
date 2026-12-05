package contract

import (
	"context"
	"time"

	categoryapp "github.com/dujiao-next/internal/modules/catalog/category/application"
	categorydomain "github.com/dujiao-next/internal/modules/catalog/category/domain"
	settingsintegration "github.com/dujiao-next/internal/modules/settings/schema/integration"
	siteconnectiondomain "github.com/dujiao-next/internal/modules/siteconnection/domain"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/upstream"
)

// ConnectionProvider 隔离连接读取与上游协议适配器构造。
type ConnectionProvider interface {
	GetByID(id uint) (*siteconnectiondomain.Connection, error)
	GetAdapter(conn *siteconnectiondomain.Connection) (upstream.Adapter, error)
}

// MediaRecorder 记录导入后落盘的上游媒体。
type MediaRecorder interface {
	RecordLocalFile(ctx context.Context, localPath, scene string)
}

// CategoryCreator 自动创建导入商品所需分类。
type CategoryCreator interface {
	Create(input categoryapp.UpsertInput) (*categorydomain.Category, error)
}

// SettingsProvider 提供上游同步动态配置。
type SettingsProvider interface {
	GetUpstreamSyncConfig(fallbackInterval string) (settingsintegration.UpstreamSyncConfig, error)
	GetUpstreamSyncInterval(fallbackInterval string) (time.Duration, error)
}

// DeactivatedSKUAlertItem 描述因上游状态或成本倒挂自动下架的单个规格明细。
type DeactivatedSKUAlertItem struct {
	SKUID          uint
	SKUCode        string
	SpecValuesJSON jsonmap.JSON
	LocalCost      string
	LocalPrice     string
	ReasonCode     string
}

// ProductDeactivatedAlertInput 描述商品或规格自动下架通知上下文。
type ProductDeactivatedAlertInput struct {
	MappingID          uint
	LocalProductID     uint
	UpstreamProductID  uint
	ConnectionID       uint
	ConnectionName     string
	ProductTitleJSON   jsonmap.JSON
	Currency           string
	ProductDeactivated bool
	ReasonCode         string
	SKUItems           []DeactivatedSKUAlertItem
}

// DeactivationNotifier 在商品或规格发生自动下架时投递管理员通知。
type DeactivationNotifier interface {
	NotifyProductDeactivated(input ProductDeactivatedAlertInput) error
}
