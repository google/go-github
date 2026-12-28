// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build unix

package retry

import (
	"fmt"
	"syscall"
	"testing"
)

func TestConnectionReset(t *testing.T) {
	t.Parallel()
	if !isTransientError(fmt.Errorf("read failed: %w", syscall.ECONNRESET)) {
		t.Error("wrapped connection reset should be retried")
	}
}
