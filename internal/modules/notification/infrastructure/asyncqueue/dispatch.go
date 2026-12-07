package asyncqueue

import (
	"time"

	"github.com/dujiao-next/internal/modules/notification/contract"
	"github.com/dujiao-next/internal/queue"

	"github.com/hibiken/asynq"
)

type Client struct {
	queue *queue.Client
}

func New(client *queue.Client) *Client {
	return &Client{queue: client}
}

func (c *Client) EnqueueNotificationDispatch(payload queue.NotificationDispatchPayload, maxRetry int) error {
	return c.EnqueueNotificationDispatchAfter(payload, maxRetry, 0)
}

func (c *Client) EnqueueNotificationDispatchAfter(payload queue.NotificationDispatchPayload, maxRetry int, delay time.Duration) error {
	if c == nil || c.queue == nil {
		return nil
	}
	if maxRetry < 0 {
		maxRetry = 0
	}
	opts := []asynq.Option{asynq.MaxRetry(maxRetry)}
	if delay > 0 {
		opts = append(opts, asynq.ProcessIn(delay))
	}
	return c.queue.EnqueueNotificationDispatch(payload, opts...)
}

var _ contract.DelayedDispatchQueue = (*Client)(nil)
