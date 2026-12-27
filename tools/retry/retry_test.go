// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package retry

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

type trackingBody struct {
	io.Reader
	closed bool
}

func (b *trackingBody) Close() error { b.closed = true; return nil }

type result struct {
	status     int
	err        error
	retryAfter string
	dateOffset time.Duration
}

func TestRetryTransport(t *testing.T) {
	t.Parallel()
	permanentErr := errors.New("permanent transport error")
	resetErr := fmt.Errorf("read failed: %w", io.ErrUnexpectedEOF)
	dnsErr := &net.DNSError{IsNotFound: true}
	tlsErr := &tls.RecordHeaderError{Msg: "invalid TLS record"}
	tests := []struct {
		name         string
		method       string
		body         bool
		noBody       bool
		results      []*result // The last one repeats.
		wantStatus   int
		wantErr      error
		wantRequests int
		minWait      time.Duration
		maxWait      time.Duration
	}{
		{name: "success", results: []*result{{status: 200}}, wantStatus: 200, wantRequests: 1},
		{name: "temporary failures", results: []*result{{status: 503}, {status: 429}, {status: 502}, {status: 504}, {status: 200}}, wantStatus: 200, wantRequests: 5, minWait: 30 * time.Second, maxWait: 37500 * time.Millisecond},
		{name: "retries run out", results: []*result{{status: 503}}, wantStatus: 503, wantRequests: 5, minWait: 30 * time.Second, maxWait: 37500 * time.Millisecond},
		{name: "permanent failure", results: []*result{{status: 404}}, wantStatus: 404, wantRequests: 1},
		{name: "retry after seconds", results: []*result{{status: 429, retryAfter: "10"}, {status: 200}}, wantStatus: 200, wantRequests: 2, minWait: 10 * time.Second, maxWait: 12500 * time.Millisecond},
		{name: "retry after date", results: []*result{{status: 503, dateOffset: 20 * time.Second}, {status: 200}}, wantStatus: 200, wantRequests: 2, minWait: 20 * time.Second, maxWait: 25 * time.Second},
		{name: "retry after invalid", results: []*result{{status: 503, retryAfter: "invalid"}, {status: 200}}, wantStatus: 200, wantRequests: 2, minWait: 2 * time.Second, maxWait: 2500 * time.Millisecond},
		{name: "retry after past", results: []*result{{status: 429, dateOffset: -10 * time.Second}, {status: 200}}, wantStatus: 200, wantRequests: 2, minWait: 2 * time.Second, maxWait: 2500 * time.Millisecond},
		{name: "retry after zero", results: []*result{{status: 429, retryAfter: "0"}, {status: 200}}, wantStatus: 200, wantRequests: 2, minWait: 2 * time.Second, maxWait: 2500 * time.Millisecond},
		{name: "retry after cap", results: []*result{{status: 503, retryAfter: "60"}, {status: 200}}, wantStatus: 200, wantRequests: 2, minWait: time.Minute, maxWait: time.Minute},
		{name: "retry after beyond cap", results: []*result{{status: 429, retryAfter: "61"}}, wantStatus: 429, wantRequests: 1},
		{name: "retry after future date beyond cap", results: []*result{{status: 503, dateOffset: 61 * time.Second}}, wantStatus: 503, wantRequests: 1},
		{name: "retry after overflow", results: []*result{{status: 429, retryAfter: "9999999999999999999999999"}}, wantStatus: 429, wantRequests: 1},
		{name: "retry after unrelated status", results: []*result{{status: 502, retryAfter: "61"}, {status: 200}}, wantStatus: 200, wantRequests: 2, minWait: 2 * time.Second, maxWait: 2500 * time.Millisecond},
		{name: "request with body", body: true, results: []*result{{status: 503}}, wantStatus: 503, wantRequests: 1},
		{name: "unsafe method without body", method: "POST", results: []*result{{status: 503}}, wantStatus: 503, wantRequests: 1},
		{name: "HEAD with NoBody", method: "HEAD", noBody: true, results: []*result{{status: 503}, {status: 200}}, wantStatus: 200, wantRequests: 2, minWait: 2 * time.Second, maxWait: 2500 * time.Millisecond},
		{name: "transient error", results: []*result{{err: resetErr}, {status: 200}}, wantStatus: 200, wantRequests: 2, minWait: 2 * time.Second, maxWait: 2500 * time.Millisecond},
		{name: "transient error exhausts retries", results: []*result{{err: resetErr}}, wantErr: resetErr, wantRequests: 5, minWait: 30 * time.Second, maxWait: 37500 * time.Millisecond},
		{name: "DNS timeout", results: []*result{{err: &net.DNSError{IsTimeout: true}}, {status: 200}}, wantStatus: 200, wantRequests: 2, minWait: 2 * time.Second, maxWait: 2500 * time.Millisecond},
		{name: "temporary DNS error", results: []*result{{err: &net.DNSError{IsTemporary: true}}, {status: 200}}, wantStatus: 200, wantRequests: 2, minWait: 2 * time.Second, maxWait: 2500 * time.Millisecond},
		{name: "permanent DNS error", results: []*result{{err: dnsErr}}, wantErr: dnsErr, wantRequests: 1},
		{name: "permanent TLS error", results: []*result{{err: tlsErr}}, wantErr: tlsErr, wantRequests: 1},
		{name: "permanent transport error", results: []*result{{err: permanentErr}}, wantErr: permanentErr, wantRequests: 1},
		{name: "canceled error", results: []*result{{err: context.Canceled}}, wantErr: context.Canceled, wantRequests: 1},
		{name: "deadline exceeded error", results: []*result{{err: context.DeadlineExceeded}}, wantErr: context.DeadlineExceeded, wantRequests: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				var requests int
				var bodies []*trackingBody
				transport := NewTransport(roundTripperFunc(func(req *http.Request) (*http.Response, error) {
					if req.Body != nil {
						req.Body.Close()
					}
					step := tt.results[min(requests, len(tt.results)-1)]
					requests++
					if step.err != nil {
						return nil, step.err
					}
					body := &trackingBody{Reader: strings.NewReader("")}
					bodies = append(bodies, body)
					header := make(http.Header)
					if step.dateOffset != 0 {
						header.Set("Retry-After", time.Now().Add(step.dateOffset).UTC().Format(http.TimeFormat))
					} else if step.retryAfter != "" {
						header.Set("Retry-After", step.retryAfter)
					}
					return &http.Response{StatusCode: step.status, Header: header, Body: body}, nil
				}))
				method := tt.method
				if method == "" {
					method = "GET"
				}
				var body io.Reader
				if tt.body {
					body = strings.NewReader("request body")
				} else if tt.noBody {
					body = http.NoBody
				}
				req, err := http.NewRequestWithContext(t.Context(), method, "https://example.com", body)
				if err != nil {
					t.Fatal(err)
				}
				start := time.Now()
				resp, err := transport.RoundTrip(req)
				if resp != nil {
					defer resp.Body.Close()
				}
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("RoundTrip returned error %v, want %v", err, tt.wantErr)
				}
				if tt.wantStatus == 0 {
					if resp != nil {
						t.Errorf("RoundTrip returned response %v, want nil", resp)
					}
				} else if resp == nil || resp.StatusCode != tt.wantStatus {
					t.Errorf("RoundTrip returned response %v, want status %v", resp, tt.wantStatus)
				}
				if requests != tt.wantRequests {
					t.Errorf("RoundTrip sent %v requests, want %v", requests, tt.wantRequests)
				}
				if got := time.Since(start); got < tt.minWait || got > tt.maxWait {
					t.Errorf("RoundTrip waited %v, want between %v and %v", got, tt.minWait, tt.maxWait)
				}
				for i, body := range bodies {
					wantClosed := resp == nil || resp.Body != body
					if body.closed != wantClosed {
						t.Errorf("response body %v closed = %v, want %v", i, body.closed, wantClosed)
					}
				}
			})
		})
	}
}

func TestRetryTransport_canceled(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name string
		err  error
	}{
		{name: "HTTP error"},
		{name: "network error", err: io.EOF},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), time.Second)
				defer cancel()
				var requests int
				body := &trackingBody{Reader: strings.NewReader("")}
				transport := NewTransport(roundTripperFunc(func(*http.Request) (*http.Response, error) {
					requests++
					if tt.err != nil {
						return nil, tt.err
					}
					return &http.Response{StatusCode: http.StatusServiceUnavailable, Body: body}, nil
				}))
				req, err := http.NewRequestWithContext(ctx, "GET", "https://example.com", nil)
				if err != nil {
					t.Fatal(err)
				}
				resp, err := transport.RoundTrip(req)
				if resp != nil {
					resp.Body.Close()
					t.Errorf("RoundTrip returned response %v, want nil", resp)
				}
				if !errors.Is(err, context.DeadlineExceeded) {
					t.Errorf("RoundTrip returned error %v, want %v", err, context.DeadlineExceeded)
				}
				if requests != 1 {
					t.Errorf("RoundTrip sent %v requests, want 1", requests)
				}
				if tt.err == nil && !body.closed {
					t.Error("discarded response body was not closed")
				}
			})
		})
	}
}

func TestRetryTransport_alreadyCanceled(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	transport := NewTransport(roundTripperFunc(func(*http.Request) (*http.Response, error) {
		t.Fatal("RoundTrip called with canceled context")
		return nil, nil
	}))
	req, err := http.NewRequestWithContext(ctx, "GET", "https://example.com", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := transport.RoundTrip(req)
	if resp != nil || !errors.Is(err, context.Canceled) {
		t.Errorf("RoundTrip returned (%v, %v), want (nil, %v)", resp, err, context.Canceled)
	}
}
