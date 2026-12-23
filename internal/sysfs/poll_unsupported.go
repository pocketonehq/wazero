// Copied from github.com/tetratelabs/wazero v1.12.0 and changed by copy.go: see UPSTREAM.

//go:build !(linux || darwin || windows)

package sysfs

import (
	"pocketone.dev/wazero/experimental/sys"
)

// poll implements `Poll` as documented on sys.File via a file descriptor.
func poll(uintptr, sys.Pflag, int32) (bool, sys.Errno) {
	return false, sys.ENOSYS
}
