package kiwoom

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"time"
)

const rateLimitRetryDelay = time.Second

var rateLimitCodePattern = regexp.MustCompile(`(^|[^0-9])170[012]([^0-9]|$)`)

// WithMinRequestInterval spaces every Kiwoom call made through the client,
// including token issuance, at least interval apart.
func WithMinRequestInterval(interval time.Duration) ClientOption {
	return func(c *Client) {
		c.minRequestInterval = interval
	}
}

func WithSleep(sleep func(context.Context, time.Duration) error) ClientOption {
	return func(c *Client) {
		if sleep != nil {
			c.sleep = sleep
		}
	}
}

func (c *Client) pace(ctx context.Context) error {
	if c.minRequestInterval > 0 && !c.lastRequestAt.IsZero() {
		if wait := c.minRequestInterval - c.now().Sub(c.lastRequestAt); wait > 0 {
			if err := c.sleep(ctx, wait); err != nil {
				return err
			}
		}
	}
	c.lastRequestAt = c.now()
	return nil
}

// retryOnRateLimit retries call once after rateLimitRetryDelay when Kiwoom
// reports a rate limit (1700 per API, 1701 total, 1702 group). Only idempotent
// query requests may use it; order requests must never be retried.
func (c *Client) retryOnRateLimit(ctx context.Context, call func() error) error {
	err := call()
	if !isRateLimitError(err) {
		return err
	}
	if err := c.sleep(ctx, rateLimitRetryDelay); err != nil {
		return err
	}
	return call()
}

func isRateLimitError(err error) bool {
	var returnErr *returnCodeError
	if errors.As(err, &returnErr) {
		return rateLimitCodePattern.MatchString(returnErr.returnMsg)
	}
	var statusErr *httpStatusError
	if errors.As(err, &statusErr) {
		return statusErr.status == http.StatusTooManyRequests || rateLimitCodePattern.MatchString(statusErr.summary)
	}
	return false
}

func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
