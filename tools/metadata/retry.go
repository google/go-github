// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"net/http"
	"time"
)

const (
	maxRetries     = 4
	firstRetryWait = 2 * time.Second
)

// retryTransport is an http.RoundTripper that repeats a request when the server answers with a
// status that is likely to be temporary. The wait doubles after every attempt. It must only be
// used for requests without a body, because a body cannot be sent twice.
type retryTransport struct {
	base http.RoundTripper
}

// RoundTrip implements http.RoundTripper. When the retries run out, it returns the last response.
func (t *retryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	wait := firstRetryWait
	for retry := 0; ; retry++ {
		resp, err := t.base.RoundTrip(req)
		if err != nil || retry == maxRetries || !isTemporary(resp.StatusCode) {
			return resp, err
		}
		resp.Body.Close()

		select {
		case <-req.Context().Done():
			return nil, req.Context().Err()
		case <-time.After(wait):
		}
		wait *= 2
	}
}

// isTemporary reports whether a request that got the given status code is worth repeating.
func isTemporary(statusCode int) bool {
	switch statusCode {
	case http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	default:
		return false
	}
}
