// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package retry provides a retrying HTTP transport for the repository tools.
package retry

import (
	"context"
	"errors"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	maxRetries     = 4
	firstRetryWait = 2 * time.Second
	maxRetryWait   = time.Minute
)

type transport struct {
	base http.RoundTripper
}

// NewTransport wraps base to retry bodyless GET and HEAD requests on transient failures.
func NewTransport(base http.RoundTripper) http.RoundTripper {
	return &transport{base: base}
}

func (t *transport) RoundTrip(req *http.Request) (*http.Response, error) {
	if (req.Method != "GET" && req.Method != "HEAD") || (req.Body != nil && req.Body != http.NoBody) {
		return t.base.RoundTrip(req)
	}

	wait := firstRetryWait
	for attempt := 0; ; attempt++ {
		if err := req.Context().Err(); err != nil {
			return nil, err
		}
		resp, err := t.base.RoundTrip(req)
		if attempt == maxRetries {
			return resp, err
		}
		delay := wait
		if err != nil {
			if !isTransientError(err) {
				return resp, err
			}
		} else {
			if resp == nil || !isTemporary(resp.StatusCode) {
				return resp, err
			}
			if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable {
				delay = max(delay, retryAfter(resp.Header.Get("Retry-After"), time.Now()))
			}
			// Do not retry sooner than the server allows, even when its requested wait exceeds our cap.
			if delay > maxRetryWait {
				return resp, nil
			}
		}
		if resp != nil && resp.Body != nil {
			resp.Body.Close()
		}
		select {
		case <-req.Context().Done():
			return nil, req.Context().Err()
		case <-time.After(withJitter(delay)):
		}
		wait *= 2
	}
}

func isTemporary(statusCode int) bool {
	switch statusCode {
	case http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	default:
		return false
	}
}

func isTransientError(err error) bool {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || isConnectionError(err) {
		return true
	}
	if netErr, ok := errors.AsType[net.Error](err); ok && netErr.Timeout() {
		return true
	}
	dnsErr, ok := errors.AsType[*net.DNSError](err)
	return ok && dnsErr.IsTemporary
}

// retryAfter returns the server's requested delay, or zero for an absent, invalid or past value.
func retryAfter(value string, now time.Time) time.Duration {
	value = strings.TrimSpace(value)
	seconds, err := strconv.ParseUint(value, 10, 64)
	if err == nil {
		if seconds > uint64(maxRetryWait/time.Second) {
			return maxRetryWait + 1
		}
		return time.Duration(seconds) * time.Second
	}
	if errors.Is(err, strconv.ErrRange) {
		return maxRetryWait + 1
	}
	when, err := http.ParseTime(value)
	if err != nil {
		return 0
	}
	return max(0, when.Sub(now))
}

// withJitter adds up to 25% to the wait without exceeding the cap or retrying before the requested delay.
func withJitter(wait time.Duration) time.Duration {
	extra := min(wait/4, maxRetryWait-wait)
	return wait + time.Duration(rand.Int64N(int64(extra)+1)) //nolint:gosec // Retry jitter does not require cryptographic randomness.
}
