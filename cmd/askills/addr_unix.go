//go:build !windows

package main

import "syscall"

// errAddrInUse is the platform error raised when a port is occupied.
var errAddrInUse = syscall.EADDRINUSE
