package publicconfigwiring

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/dujiao-next/internal/constants"
	paymentapp "github.com/dujiao-next/internal/modules/payment/application"
	paymentdomain "github.com/dujiao-next/internal/modules/payment/domain"
	paymentgormstore "github.com/dujiao-next/internal/modules/payment/infrastructure/gormstore"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
	settingsstore "github.com/dujiao-next/internal/modules/settings/infrastructure/gormstore"
	"github.com/dujiao-next/internal/shared/jsonslice"
	"github.com/dujiao-next/internal/shared/money"
	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

func TestPublicConfigPaymentAdapterFooterProjection(t *testing.T) {
	dsn := fmt.Sprintf("file:public_config_footer_%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	if err := db.AutoMigrate(&paymentdomain.PaymentChannel{}, &settingsstore.SettingRecord{}); err != nil {
		t.Fatalf("migrate failed: %v", err)
	}

	crypto := paymentdomain.PaymentChannel{
		Name:            "USDT.BSC",
		Icon:            "/uploads/common/crypto.png",
		ProviderType:    "bepusdt",
		ChannelType:     "bepusdt",
		InteractionMode: constants.PaymentInteractionQR,
		FeeRate:         money.FromDecimal(decimal.RequireFromString("1.50")),
		FixedFee:        money.FromDecimal(decimal.Zero),
		MinAmount:       money.FromDecimal(decimal.RequireFromString("10.00")),
		MaxAmount:       money.FromDecimal(decimal.RequireFromString("5000.00")),
		PaymentRoles:    jsonslice.Strings{constants.PaymentRoleMember},
		IsActive:        true,
		SortOrder:       10,
	}
	alipay := paymentdomain.PaymentChannel{
		Name:            "支付宝(5%)",
		ProviderType:    "mola",
		ChannelType:     "alipay",
		InteractionMode: constants.PaymentInteractionRedirect,
		FeeRate:         money.FromDecimal(decimal.RequireFromString("5.00")),
		FixedFee:        money.FromDecimal(decimal.Zero),
		MinAmount:       money.FromDecimal(decimal.Zero),
		MaxAmount:       money.FromDecimal(decimal.Zero),
		PaymentTypes:    jsonslice.Strings{constants.PaymentTypeOrder},
		IsActive:        true,
		SortOrder:       10,
	}
	if err := db.Create(&crypto).Error; err != nil {
		t.Fatalf("create crypto channel failed: %v", err)
	}
	if err := db.Create(&alipay).Error; err != nil {
		t.Fatalf("create alipay channel failed: %v", err)
	}

	settingService := settingsapp.NewService(settingsstore.New(db))
	paymentService := paymentapp.NewPaymentService(paymentapp.PaymentServiceOptions{
		ChannelStore:   paymentgormstore.NewChannelStore(db),
		SettingService: settingService,
	})
	adapter := publicConfigPaymentAdapter{payments: paymentService}

	guestChannels, err := adapter.GetOrderPaymentChannels()
	if err != nil {
		t.Fatalf("GetOrderPaymentChannels failed: %v", err)
	}
	if len(guestChannels) != 1 || guestChannels[0]["id"] != alipay.ID {
		t.Fatalf("expected guest payment_channels to exclude member-only channel, got %+v", guestChannels)
	}

	footerChannels, err := adapter.GetFooterPaymentChannels()
	if err != nil {
		t.Fatalf("GetFooterPaymentChannels failed: %v", err)
	}
	want := []map[string]interface{}{
		{
			"id":            crypto.ID,
			"name":          "USDT.BSC",
			"provider_type": "bepusdt",
			"channel_type":  "bepusdt",
			"icon":          "/uploads/common/crypto.png",
		},
		{
			"id":            alipay.ID,
			"name":          "支付宝(5%)",
			"provider_type": "mola",
			"channel_type":  "alipay",
		},
	}
	if !reflect.DeepEqual(footerChannels, want) {
		t.Fatalf("footerChannels mismatch:\ngot:  %#v\nwant: %#v", footerChannels, want)
	}
}
