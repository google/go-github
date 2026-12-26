// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"testing/synctest"
	"time"
)

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestRetryTransport(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name         string
		statuses     []int // The last one repeats.
		wantStatus   int
		wantRequests int
		wantWait     time.Duration
	}{
		{name: "success", statuses: []int{200}, wantStatus: 200, wantRequests: 1},
		{name: "temporary failures", statuses: []int{503, 429, 502, 504, 200}, wantStatus: 200, wantRequests: 5, wantWait: 30 * time.Second},
		{name: "retries run out", statuses: []int{503}, wantStatus: 503, wantRequests: 5, wantWait: 30 * time.Second},
		{name: "permanent failure", statuses: []int{404}, wantStatus: 404, wantRequests: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				var requests int
				transport := &retryTransport{base: roundTripperFunc(func(*http.Request) (*http.Response, error) {
					status := tt.statuses[min(requests, len(tt.statuses)-1)]
					requests++
					return &http.Response{StatusCode: status, Body: http.NoBody}, nil
				})}
				req, err := http.NewRequestWithContext(t.Context(), "GET", "https://example.com", nil)
				if err != nil {
					t.Fatal(err)
				}

				start := time.Now()
				resp, err := transport.RoundTrip(req)
				if err != nil {
					t.Fatalf("RoundTrip returned error: %v", err)
				}
				defer resp.Body.Close()
				if resp.StatusCode != tt.wantStatus {
					t.Errorf("RoundTrip returned status %v, want %v", resp.StatusCode, tt.wantStatus)
				}
				if requests != tt.wantRequests {
					t.Errorf("RoundTrip sent %v requests, want %v", requests, tt.wantRequests)
				}
				if got := time.Since(start); got != tt.wantWait {
					t.Errorf("RoundTrip waited %v, want %v", got, tt.wantWait)
				}
			})
		})
	}
}

func TestRetryTransport_canceled(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		transport := &retryTransport{base: roundTripperFunc(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusServiceUnavailable, Body: http.NoBody}, nil
		})}
		req, err := http.NewRequestWithContext(ctx, "GET", "https://example.com", nil)
		if err != nil {
			t.Fatal(err)
		}

		resp, err := transport.RoundTrip(req)
		if resp != nil {
			resp.Body.Close()
		}
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("RoundTrip returned error %v, want %v", err, context.DeadlineExceeded)
		}
	})
}
