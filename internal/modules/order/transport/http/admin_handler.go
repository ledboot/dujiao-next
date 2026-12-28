package orderhttp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	paymentdomain "github.com/dujiao-next/internal/modules/payment/domain"

	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	orderpresenter "github.com/dujiao-next/internal/modules/order/transport/presenter"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/shared/money"
	"github.com/dujiao-next/internal/telegramidentity"

	coupondomain "github.com/dujiao-next/internal/modules/coupon/domain"

	promotiondomain "github.com/dujiao-next/internal/modules/promotion/domain"

	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"

	"github.com/dujiao-next/internal/platform/http/ginutil"
	"github.com/dujiao-next/internal/platform/http/response"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

var (
	ErrOrderNotFound                    = errors.New("order not found")
	ErrOrderStatusInvalid               = errors.New("order status invalid")
	ErrGuestOrderNotFound               = errors.New("guest order not found")
	ErrOrderCancelNotAllowed            = errors.New("order cancel not allowed")
	ErrOrderInvoiceNotAllowed           = errors.New("order invoice not allowed")
	ErrInvoiceFileRequired              = errors.New("invoice file required")
	ErrInvoiceFileTooLarge              = errors.New("invoice file too large")
	ErrInvoiceFileTypeInvalid           = errors.New("invoice file type invalid")
	ErrInvoiceEmailServiceNotConfigured = errors.New("invoice email service not configured")
	ErrInvoiceEmailServiceDisabled      = errors.New("invoice email service disabled")
	ErrInvoiceEmailRecipientRejected    = errors.New("invoice email recipient rejected")
	ErrInvoiceSendFailed                = errors.New("invoice send failed")
)

const (
	maxInvoiceFileBytes    = 10 << 20 // 10 MB
	maxInvoiceRemarkRunes  = 500
	maxOrderAdminMetaRunes = 2000
)

var allowedInvoiceFileContentTypes = map[string]string{
	".pdf":  "application/pdf",
	".ofd":  "application/ofd",
	".xml":  "application/xml",
	".zip":  "application/zip",
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
}

// SendOrderInvoiceInput 描述管理员手动发送电子发票邮件的输入。
type SendOrderInvoiceInput struct {
	Order       *orderdomain.Order
	ToEmail     string
	Locale      string
	Remark      string
	Filename    string
	ContentType string
	FileContent []byte
}

// SendOrderInvoiceResult 描述电子发票邮件发送结果。
type SendOrderInvoiceResult struct {
	SentAt    time.Time
	SentEmail string
	FileName  string
}

// OrderInvoiceSender 发送电子发票邮件并记录发送状态。
type OrderInvoiceSender interface {
	SendOrderInvoice(ctx context.Context, input SendOrderInvoiceInput) (SendOrderInvoiceResult, error)
}

// OrderListFilter 管理端订单列表过滤。
type OrderListFilter struct {
	Page           int
	PageSize       int
	UserID         uint
	UserKeyword    string
	Status         string
	OrderNo        string
	GuestEmail     string
	ProductKeyword string
	CreatedFrom    *time.Time
	CreatedTo      *time.Time
	SortBy         string
	SortOrder      string
}

// AdminOrderMetaInput 管理端更新订单内部备注与人工净成本覆写输入。
type AdminOrderMetaInput struct {
	AdminRemark        string
	ManualCostOverride *money.Amount
}

// OrderQuery 管理端订单查询与状态更新端口。
type OrderQuery interface {
	ListOrdersForAdmin(filter OrderListFilter) ([]orderdomain.Order, int64, error)
	GetOrderForAdmin(orderID uint) (*orderdomain.Order, error)
	UpdateOrderStatus(orderID uint, status string) (*orderdomain.Order, error)
	UpdateOrderAdminMeta(orderID uint, input AdminOrderMetaInput) (*orderdomain.Order, error)
}

// UserDirectory 用户目录端口。
type UserDirectory interface {
	ListByIDs(ids []uint) ([]userdomain.User, error)
	GetByID(id uint) (*userdomain.User, error)
}

// CouponLookup 优惠券查询端口。
type CouponLookup interface {
	GetByID(id uint) (*coupondomain.Coupon, error)
}

// PromotionLookup 活动价查询端口。
type PromotionLookup interface {
	GetByID(id uint) (*promotiondomain.Promotion, error)
}

// PaymentDirectory 支付记录查询端口。
type PaymentDirectory interface {
	ListByOrderID(orderID uint) ([]paymentdomain.Payment, error)
}

// PaymentChannelDirectory 支付渠道查询端口。
type PaymentChannelDirectory interface {
	ListByIDs(ids []uint) ([]paymentdomain.PaymentChannel, error)
}

// AccountingPolicy 订单利润统计口径端口。
type AccountingPolicy interface {
	// RefundReversesCost 退款时是否按比例冲回成本，与仪表盘利润口径保持一致。
	RefundReversesCost() bool
}

// ProcurementDirectory 关联采购单查询端口。
type ProcurementDirectory interface {
	ListByLocalOrderIDs(localOrderIDs []uint) ([]AdminOrderProcurementItem, error)
}

// AdminOrderProcurementItem 管理端订单详情中的关联采购单摘要
type AdminOrderProcurementItem struct {
	ID                     uint         `json:"id"`
	ConnectionID           uint         `json:"connection_id"`
	ConnectionName         string       `json:"connection_name,omitempty"`
	ConnectionExchangeRate string       `json:"connection_exchange_rate,omitempty"`
	LocalOrderID           uint         `json:"local_order_id"`
	LocalOrderNo           string       `json:"local_order_no"`
	UpstreamOrderNo        string       `json:"upstream_order_no,omitempty"`
	Status                 string       `json:"status"`
	UpstreamAmount         money.Amount `json:"upstream_amount"`
	UpstreamCurrency       string       `json:"upstream_currency,omitempty"`
	UpstreamRefundedAmount string       `json:"upstream_refunded_amount,omitempty"`
	ErrorMessage           string       `json:"error_message,omitempty"`
}

// AdminHandler 处理后台订单 HTTP。
type AdminHandler struct {
	orders        OrderQuery
	users         UserDirectory
	coupons       CouponLookup
	promotions    PromotionLookup
	payments      PaymentDirectory
	channels      PaymentChannelDirectory
	accounting    AccountingPolicy
	procurements  ProcurementDirectory
	invoiceSender OrderInvoiceSender
}

// SetInvoiceSender 注入电子发票邮件发送器。
func (h *AdminHandler) SetInvoiceSender(sender OrderInvoiceSender) *AdminHandler {
	h.invoiceSender = sender
	return h
}

func NewAdminHandler(
	orders OrderQuery,
	users UserDirectory,
	coupons CouponLookup,
	promotions PromotionLookup,
	payments PaymentDirectory,
	channels PaymentChannelDirectory,
	accounting AccountingPolicy,
	procurements ...ProcurementDirectory,
) *AdminHandler {
	if orders == nil || users == nil || coupons == nil || promotions == nil || payments == nil || channels == nil || accounting == nil {
		panic("order admin handler: required dependency is nil")
	}
	var procurementDir ProcurementDirectory
	if len(procurements) > 0 {
		procurementDir = procurements[0]
	}
	return &AdminHandler{
		orders:       orders,
		users:        users,
		coupons:      coupons,
		promotions:   promotions,
		payments:     payments,
		channels:     channels,
		accounting:   accounting,
		procurements: procurementDir,
	}
}

// AdminOrderListItem 管理端订单列表返回
type AdminOrderListItem struct {
	orderdomain.Order
	UserEmail       string       `json:"user_email,omitempty"`
	UserDisplayName string       `json:"user_display_name,omitempty"`
	PayableAmount   money.Amount `json:"payable_amount"`
}

// AdminOrderPaymentItem 管理端订单详情中的支付项
type AdminOrderPaymentItem struct {
	paymentdomain.Payment
	ChannelName        string `json:"channel_name"`
	DisplayChannelType string `json:"display_channel_type,omitempty"`
}

// AdminOrderDetail 管理端订单详情返回
type AdminOrderDetail struct {
	orderdomain.Order
	UserEmail         string                      `json:"user_email,omitempty"`
	UserDisplayName   string                      `json:"user_display_name,omitempty"`
	CouponCode        string                      `json:"coupon_code,omitempty"`
	PromotionName     string                      `json:"promotion_name,omitempty"`
	Payments          []AdminOrderPaymentItem     `json:"payments,omitempty"`
	ProcurementOrders []AdminOrderProcurementItem `json:"procurement_orders,omitempty"`
	// RefundReversesCost 为 true 时，订单详情利润在退款时按比例冲回成本。
	RefundReversesCost bool `json:"refund_reverses_cost"`
}

// AdminListOrders 管理端订单列表
func (h *AdminHandler) AdminListOrders(c *gin.Context) {
	page, pageSize := ginutil.ParsePagination(c)

	status := strings.TrimSpace(c.Query("status"))
	userIDRaw := c.Query("user_id")
	userKeyword := strings.TrimSpace(c.Query("user_keyword"))
	orderNo := strings.TrimSpace(c.Query("order_no"))
	guestEmail := strings.TrimSpace(c.Query("guest_email"))

	createdFrom, createdTo, err := ginutil.ParseQueryTimeRange(c, "created_from", "created_to")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", err)
		return
	}
	var userID uint
	userID, _ = ginutil.ParseQueryUint(userIDRaw, false)

	productKeyword := strings.TrimSpace(c.Query("product_keyword"))
	sortBy := strings.TrimSpace(c.Query("sort_by"))
	sortOrder := strings.TrimSpace(c.Query("sort_order"))

	orders, total, err := h.orders.ListOrdersForAdmin(OrderListFilter{
		Page:           page,
		PageSize:       pageSize,
		UserID:         userID,
		UserKeyword:    userKeyword,
		Status:         status,
		OrderNo:        orderNo,
		GuestEmail:     guestEmail,
		ProductKeyword: productKeyword,
		CreatedFrom:    createdFrom,
		CreatedTo:      createdTo,
		SortBy:         sortBy,
		SortOrder:      sortOrder,
	})
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
		return
	}

	pagination := response.BuildPagination(page, pageSize, total)
	userMap := map[uint]userdomain.User{}
	userIDs := make([]uint, 0, len(orders))
	seen := map[uint]struct{}{}
	for _, order := range orders {
		if order.UserID == 0 {
			continue
		}
		if _, ok := seen[order.UserID]; ok {
			continue
		}
		seen[order.UserID] = struct{}{}
		userIDs = append(userIDs, order.UserID)
	}
	if len(userIDs) > 0 {
		users, err := h.users.ListByIDs(userIDs)
		if err != nil {
			ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
			return
		}
		for _, user := range users {
			userMap[user.ID] = user
		}
	}

	items := make([]AdminOrderListItem, 0, len(orders))
	for _, order := range orders {
		var email, displayName string
		if user, ok := userMap[order.UserID]; ok {
			email = user.Email
			displayName = user.DisplayName
		}
		items = append(items, AdminOrderListItem{
			Order:           order,
			UserEmail:       email,
			UserDisplayName: displayName,
			PayableAmount:   orderpresenter.PayableAmount(&order),
		})
	}

	response.SuccessWithPage(c, items, pagination)
}

// AdminGetOrder 管理端订单详情
func (h *AdminHandler) AdminGetOrder(c *gin.Context) {
	orderID, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.order_item_invalid", nil)
		return
	}

	order, err := h.orders.GetOrderForAdmin(orderID)
	if err != nil {
		switch {
		case errors.Is(err, ErrOrderNotFound):
			ginutil.RespondError(c, response.CodeNotFound, "error.order_not_found", nil)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
		}
		return
	}
	var email, displayName string
	if order.UserID != 0 {
		user, err := h.users.GetByID(order.UserID)
		if err != nil {
			ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
			return
		}
		if user != nil {
			email = user.Email
			displayName = user.DisplayName
		}
	}

	var couponCode string
	if order.CouponID != nil && *order.CouponID > 0 {
		coupon, err := h.coupons.GetByID(*order.CouponID)
		if err != nil {
			ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
			return
		}
		if coupon != nil {
			couponCode = coupon.Code
		}
	}

	var promotionName string
	if order.PromotionID != nil && *order.PromotionID > 0 {
		promotion, err := h.promotions.GetByID(*order.PromotionID)
		if err != nil {
			ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
			return
		}
		if promotion != nil {
			promotionName = promotion.Name
		}
	}

	promotionNameMap := make(map[uint]string)
	for i := range order.Items {
		item := order.Items[i]
		if item.PromotionID == nil || *item.PromotionID == 0 {
			continue
		}
		promotionID := *item.PromotionID
		if _, ok := promotionNameMap[promotionID]; ok {
			continue
		}
		promotion, err := h.promotions.GetByID(promotionID)
		if err != nil {
			ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
			return
		}
		if promotion != nil {
			promotionNameMap[promotionID] = promotion.Name
		} else {
			promotionNameMap[promotionID] = ""
		}
	}
	for i := range order.Children {
		for _, item := range order.Children[i].Items {
			if item.PromotionID == nil || *item.PromotionID == 0 {
				continue
			}
			promotionID := *item.PromotionID
			if _, ok := promotionNameMap[promotionID]; ok {
				continue
			}
			promotion, err := h.promotions.GetByID(promotionID)
			if err != nil {
				ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
				return
			}
			if promotion != nil {
				promotionNameMap[promotionID] = promotion.Name
			} else {
				promotionNameMap[promotionID] = ""
			}
		}
	}
	for i := range order.Items {
		item := &order.Items[i]
		if item.PromotionID == nil || *item.PromotionID == 0 {
			continue
		}
		item.PromotionName = promotionNameMap[*item.PromotionID]
	}
	for i := range order.Children {
		for j := range order.Children[i].Items {
			item := &order.Children[i].Items[j]
			if item.PromotionID == nil || *item.PromotionID == 0 {
				continue
			}
			item.PromotionName = promotionNameMap[*item.PromotionID]
		}
	}

	payments, err := h.payments.ListByOrderID(order.ID)
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
		return
	}
	channelNameMap, err := h.resolvePaymentChannelNames(payments)
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
		return
	}
	paymentItems := make([]AdminOrderPaymentItem, 0, len(payments))
	for _, payment := range payments {
		paymentItems = append(paymentItems, AdminOrderPaymentItem{
			Payment:            payment,
			ChannelName:        channelNameMap[payment.ChannelID],
			DisplayChannelType: paymentDisplayChannelType(payment),
		})
	}

	var procurementItems []AdminOrderProcurementItem
	if h.procurements != nil {
		localOrderIDs := make([]uint, 0, 1+len(order.Children))
		if order.ID > 0 {
			localOrderIDs = append(localOrderIDs, order.ID)
		}
		for i := range order.Children {
			if order.Children[i].ID > 0 {
				localOrderIDs = append(localOrderIDs, order.Children[i].ID)
			}
		}
		var procErr error
		procurementItems, procErr = h.procurements.ListByLocalOrderIDs(localOrderIDs)
		if procErr != nil {
			ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", procErr)
			return
		}
	}

	order.TruncateFulfillmentPayload()
	response.Success(c, AdminOrderDetail{
		Order:             *order,
		UserEmail:         email,
		UserDisplayName:   displayName,
		CouponCode:        couponCode,
		PromotionName:     promotionName,
		Payments:          paymentItems,
		ProcurementOrders: procurementItems,

		RefundReversesCost: h.accounting.RefundReversesCost(),
	})
}

func (h *AdminHandler) resolvePaymentChannelNames(payments []paymentdomain.Payment) (map[uint]string, error) {
	channelIDs := make([]uint, 0, len(payments))
	seen := make(map[uint]struct{})
	for _, payment := range payments {
		if payment.ChannelID == 0 {
			continue
		}
		if _, ok := seen[payment.ChannelID]; ok {
			continue
		}
		seen[payment.ChannelID] = struct{}{}
		channelIDs = append(channelIDs, payment.ChannelID)
	}
	result := make(map[uint]string)
	if len(channelIDs) == 0 {
		return result, nil
	}
	channels, err := h.channels.ListByIDs(channelIDs)
	if err != nil {
		return nil, err
	}
	for _, channel := range channels {
		result[channel.ID] = channel.Name
	}
	return result, nil
}

func paymentDisplayChannelType(payment paymentdomain.Payment) string {
	if displayChannelType := strings.TrimSpace(payment.DisplayChannelType); displayChannelType != "" {
		return displayChannelType
	}
	value, ok := payment.ProviderPayload["display_channel_type"]
	if !ok || value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}

// AdminUpdateOrderStatusRequest 管理端更新订单状态请求
type AdminUpdateOrderStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

// AdminUpdateOrderStatus 管理端更新订单状态
func (h *AdminHandler) AdminUpdateOrderStatus(c *gin.Context) {
	orderID, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.order_item_invalid", nil)
		return
	}

	var req AdminUpdateOrderStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}

	order, err := h.orders.UpdateOrderStatus(orderID, req.Status)
	if err != nil {
		switch {
		case errors.Is(err, ErrOrderNotFound):
			ginutil.RespondError(c, response.CodeNotFound, "error.order_not_found", nil)
		case errors.Is(err, ErrOrderStatusInvalid):
			ginutil.RespondError(c, response.CodeBadRequest, "error.order_status_invalid", nil)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.order_update_failed", err)
		}
		return
	}

	response.Success(c, order)
}

// AdminUpdateOrderAdminMetaRequest 管理端更新订单内部备注与人工净成本覆写请求。
type AdminUpdateOrderAdminMetaRequest struct {
	AdminRemark        string  `json:"admin_remark"`
	ManualCostOverride *string `json:"manual_cost_override"`
}

// AdminUpdateOrderAdminMeta 管理端更新顶层订单内部备注与人工净成本覆写。
func (h *AdminHandler) AdminUpdateOrderAdminMeta(c *gin.Context) {
	orderID, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.order_item_invalid", nil)
		return
	}

	var req AdminUpdateOrderAdminMetaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}

	remark := strings.TrimSpace(req.AdminRemark)
	if utf8.RuneCountInString(remark) > maxOrderAdminMetaRunes {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		return
	}

	var override *money.Amount
	if req.ManualCostOverride != nil {
		raw := strings.TrimSpace(*req.ManualCostOverride)
		if raw != "" {
			parsed, parseErr := decimal.NewFromString(raw)
			if parseErr != nil || parsed.IsNegative() {
				ginutil.RespondError(c, response.CodeBadRequest, "error.order_amount_invalid", nil)
				return
			}
			amt := money.FromDecimal(parsed)
			override = &amt
		}
	}

	order, err := h.orders.UpdateOrderAdminMeta(orderID, AdminOrderMetaInput{
		AdminRemark:        remark,
		ManualCostOverride: override,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrOrderNotFound):
			ginutil.RespondError(c, response.CodeNotFound, "error.order_not_found", nil)
		case errors.Is(err, ErrOrderStatusInvalid):
			ginutil.RespondError(c, response.CodeBadRequest, "error.order_status_invalid", nil)
		case errors.Is(err, ErrInvalidOrderAmount):
			ginutil.RespondError(c, response.CodeBadRequest, "error.order_amount_invalid", nil)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.order_update_failed", err)
		}
		return
	}

	response.Success(c, order)
}

func sanitizeInvoiceFilename(raw, orderNo, ext string) string {
	normalized := strings.ReplaceAll(strings.TrimSpace(raw), "\\", "/")
	base := filepath.Base(normalized)
	var cleaned strings.Builder
	cleaned.Grow(len(base))
	for _, r := range base {
		if r < 0x20 || r == 0x7f || r == '"' {
			continue
		}
		cleaned.WriteRune(r)
	}
	name := strings.TrimSpace(cleaned.String())
	if name == "" || name == "." || name == ".." || strings.ToLower(filepath.Ext(name)) != ext {
		return fmt.Sprintf("invoice_%s%s", strings.TrimSpace(orderNo), ext)
	}
	return name
}

// AdminSendOrderInvoice 上传电子发票附件并通过邮件发送给用户。
func (h *AdminHandler) AdminSendOrderInvoice(c *gin.Context) {
	orderID, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.order_item_invalid", nil)
		return
	}

	order, err := h.orders.GetOrderForAdmin(orderID)
	if err != nil {
		switch {
		case errors.Is(err, ErrOrderNotFound):
			ginutil.RespondError(c, response.CodeNotFound, "error.order_not_found", nil)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
		}
		return
	}
	if order.ParentID != nil || order.Status == constants.OrderStatusPendingPayment || order.Status == constants.OrderStatusCanceled {
		ginutil.RespondError(c, response.CodeBadRequest, "error.order_invoice_not_allowed", nil)
		return
	}
	if h.invoiceSender == nil {
		ginutil.RespondError(c, response.CodeInternal, "error.invoice_send_failed", nil)
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxInvoiceFileBytes+(1<<20))
	if err := c.Request.ParseMultipartForm(maxInvoiceFileBytes); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			ginutil.RespondError(c, response.CodeBadRequest, "error.invoice_file_too_large", nil)
			return
		}
		ginutil.RespondError(c, response.CodeBadRequest, "error.invoice_file_required", err)
		return
	}
	if c.Request.MultipartForm != nil {
		defer c.Request.MultipartForm.RemoveAll()
	}

	fileHeader, err := c.FormFile("file")
	if err != nil || fileHeader == nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.invoice_file_required", nil)
		return
	}
	if fileHeader.Size <= 0 {
		ginutil.RespondError(c, response.CodeBadRequest, "error.invoice_file_required", nil)
		return
	}
	if fileHeader.Size > maxInvoiceFileBytes {
		ginutil.RespondError(c, response.CodeBadRequest, "error.invoice_file_too_large", nil)
		return
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	contentType, ok := allowedInvoiceFileContentTypes[ext]
	if !ok {
		ginutil.RespondError(c, response.CodeBadRequest, "error.invoice_file_type_invalid", nil)
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.invoice_file_required", err)
		return
	}
	defer file.Close()

	content, err := io.ReadAll(io.LimitReader(file, maxInvoiceFileBytes+1))
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.invoice_file_required", err)
		return
	}
	if len(content) == 0 {
		ginutil.RespondError(c, response.CodeBadRequest, "error.invoice_file_required", nil)
		return
	}
	if len(content) > maxInvoiceFileBytes {
		ginutil.RespondError(c, response.CodeBadRequest, "error.invoice_file_too_large", nil)
		return
	}

	toEmail := strings.TrimSpace(c.PostForm("to_email"))
	if toEmail == "" {
		toEmail = strings.TrimSpace(order.InvoiceEmail)
	}
	parsedAddr, err := mail.ParseAddress(toEmail)
	if err != nil || strings.TrimSpace(parsedAddr.Address) == "" || telegramidentity.IsPlaceholderEmail(parsedAddr.Address) {
		ginutil.RespondError(c, response.CodeBadRequest, "error.email_invalid", nil)
		return
	}
	toEmail = strings.TrimSpace(parsedAddr.Address)

	remark := strings.TrimSpace(c.PostForm("remark"))
	if utf8.RuneCountInString(remark) > maxInvoiceRemarkRunes {
		remark = string([]rune(remark)[:maxInvoiceRemarkRunes])
	}

	locale := ""
	if order.UserID != 0 {
		user, err := h.users.GetByID(order.UserID)
		if err != nil {
			ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
			return
		}
		if user != nil {
			locale = strings.TrimSpace(user.Locale)
		}
	} else {
		locale = strings.TrimSpace(order.GuestLocale)
	}

	filename := sanitizeInvoiceFilename(fileHeader.Filename, order.OrderNo, ext)
	result, err := h.invoiceSender.SendOrderInvoice(c.Request.Context(), SendOrderInvoiceInput{
		Order:       order,
		ToEmail:     toEmail,
		Locale:      locale,
		Remark:      remark,
		Filename:    filename,
		ContentType: contentType,
		FileContent: content,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrInvoiceEmailServiceDisabled),
			errors.Is(err, ErrInvoiceEmailServiceNotConfigured):
			ginutil.RespondError(c, response.CodeBadRequest, "error.email_service_not_configured", err)
		case errors.Is(err, ErrInvalidEmail):
			ginutil.RespondError(c, response.CodeBadRequest, "error.email_invalid", nil)
		case errors.Is(err, ErrInvoiceEmailRecipientRejected):
			ginutil.RespondError(c, response.CodeBadRequest, "error.email_recipient_not_found", nil)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.invoice_send_failed", err)
		}
		return
	}

	response.Success(c, gin.H{
		"sent":               true,
		"invoice_sent_at":    result.SentAt,
		"invoice_sent_email": result.SentEmail,
		"invoice_file_name":  result.FileName,
	})
}
