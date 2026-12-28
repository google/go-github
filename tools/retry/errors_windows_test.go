// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package retry

import (
	"fmt"
	"testing"
)

func TestConnectionReset(t *testing.T) {
	t.Parallel()
	if !isTransientError(fmt.Errorf("read failed: %w", wsaConnReset)) {
		t.Error("wrapped connection reset should be retried")
	}
}
