// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package retry

import (
	"errors"
	"syscall"
)

// Winsock errors are not exported by the syscall package.
const (
	wsaConnAborted syscall.Errno = 10053
	wsaConnReset   syscall.Errno = 10054
)

func isConnectionError(err error) bool {
	return errors.Is(err, wsaConnReset) || errors.Is(err, wsaConnAborted) || errors.Is(err, syscall.ERROR_NETNAME_DELETED) || errors.Is(err, syscall.ERROR_BROKEN_PIPE)
}
