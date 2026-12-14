//go:build windows

package main

import "syscall"

// errAddrInUse is the platform error raised when a port is occupied.
// syscall.EADDRINUSE is not portable to Windows, WSAEADDRINUSE (10048)
// is.
var errAddrInUse = syscall.Errno(10048)
