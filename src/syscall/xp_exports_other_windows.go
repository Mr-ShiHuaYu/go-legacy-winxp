// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Windows XP is 32-bit only, so the export shims in xp_exports_windows.go
// are compiled for 386 alone. Nothing outside Windows XP needs them: every
// export in their table is present on the Windows versions amd64 supports.
// These stand-ins keep dll_windows.go, which is shared, free of build tags.

//go:build !386

package syscall

// xpExportFallback returns the shim address for an export this version of
// Windows lacks. There is no such export here.
func xpExportFallback(handle uintptr, procname *uint8) uintptr { return 0 }

// xpLogMiss reports an export that could not be resolved. Nothing is missing
// to report.
func xpLogMiss(handle uintptr, procname *uint8) {}

// xpShimCall hands a call to a shimmed export to the shim. There are no
// shims, so the call goes to the real export.
//
// syscalln, which is nosplit, calls this, so it must be nosplit too.
//
//go:nosplit
//go:uintptrkeepalive
func xpShimCall(fn, n uintptr, args []uintptr) (r1, r2 uintptr, err Errno, ok bool) {
	return 0, 0, 0, false
}
