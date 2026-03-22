package gohttp

import (
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"time"
)

// RetryConfig holds retry settings.
type RetryConfig struct {
	MaxAttempts  int
	InitialDelay time.Duration
	MaxDelay     time.Duration
	Multiplier   float64
	Jitter       bool
	RetryIf      func(resp *http.Response, err error) bool
	OnRetry      func(attempt int, err error, delay time.Duration)
}

// defaultRetryConfig returns sensible retry defaults.
func defaultRetryConfig() *RetryConfig {
	return &RetryConfig{
		MaxAttempts:  3,
		InitialDelay: 100 * time.Millisecond,
		MaxDelay:     10 * time.Second,
		Multiplier:   2.0,
		Jitter:       true,
		RetryIf:      defaultRetryIf,
	}
}

// defaultRetryIf retries on network errors and 5xx status codes.
func defaultRetryIf(resp *http.Response, err error) bool {
	if err != nil {
		return true // network error
	}
	return resp.StatusCode >= 500 || resp.StatusCode == 429
}

// RetryOption configures retry behavior.
type RetryOption func(*RetryConfig)

// RetryMaxAttempts sets the maximum number of attempts.
func RetryMaxAttempts(n int) RetryOption {
	return func(c *RetryConfig) { c.MaxAttempts = n }
}

// RetryInitialDelay sets the initial delay before the first retry.
func RetryInitialDelay(d time.Duration) RetryOption {
	return func(c *RetryConfig) { c.InitialDelay = d }
}

// RetryMaxDelay sets the maximum delay between retries.
func RetryMaxDelay(d time.Duration) RetryOption {
	return func(c *RetryConfig) { c.MaxDelay = d }
}

// RetryMultiplier sets the backoff multiplier.
func RetryMultiplier(m float64) RetryOption {
	return func(c *RetryConfig) { c.Multiplier = m }
}

// RetryWithJitter enables/disables jitter on retry delays.
func RetryWithJitter(enabled bool) RetryOption {
	return func(c *RetryConfig) { c.Jitter = enabled }
}

// RetryIf sets a custom function to determine if a retry should happen.
func RetryIf(fn func(resp *http.Response, err error) bool) RetryOption {
	return func(c *RetryConfig) { c.RetryIf = fn }
}

// RetryOnRetry sets a callback invoked before each retry.
func RetryOnRetry(fn func(attempt int, err error, delay time.Duration)) RetryOption {
	return func(c *RetryConfig) { c.OnRetry = fn }
}

// executeWithRetry executes a function with retry logic.
func executeWithRetry(cfg *RetryConfig, fn func() (*http.Response, error)) (*http.Response, error) {
	var lastErr error
	var lastResp *http.Response

	for attempt := 0; attempt < cfg.MaxAttempts; attempt++ {
		resp, err := fn()

		// Check if we should retry
		if attempt < cfg.MaxAttempts-1 && cfg.RetryIf(resp, err) {
			lastErr = err
			lastResp = resp

			// Calculate delay
			delay := calculateDelay(cfg, attempt)

			if cfg.OnRetry != nil {
				retryErr := err
				if retryErr == nil && resp != nil {
					retryErr = fmt.Errorf("HTTP %d", resp.StatusCode)
				}
				cfg.OnRetry(attempt+1, retryErr, delay)
			}

			time.Sleep(delay)
			continue
		}

		return resp, err
	}

	if lastErr != nil {
		return lastResp, fmt.Errorf("after %d attempts: %w", cfg.MaxAttempts, lastErr)
	}
	return lastResp, fmt.Errorf("after %d attempts: HTTP %d", cfg.MaxAttempts, lastResp.StatusCode)
}

// calculateDelay computes the backoff delay for a given attempt.
func calculateDelay(cfg *RetryConfig, attempt int) time.Duration {
	delay := float64(cfg.InitialDelay) * math.Pow(cfg.Multiplier, float64(attempt))

	if delay > float64(cfg.MaxDelay) {
		delay = float64(cfg.MaxDelay)
	}

	if cfg.Jitter {
		delay = delay * (0.5 + rand.Float64()*0.5) // 50-100% of calculated delay
	}

	return time.Duration(delay)
}
