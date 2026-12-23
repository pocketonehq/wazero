// Copied from github.com/tetratelabs/wazero v1.12.0 and changed by copy.go: see UPSTREAM.

//go:build !windows

package sys

func errorToErrno(err error) Errno {
	if errno, ok := err.(Errno); ok {
		return errno
	}
	if errno, ok := syscallToErrno(err); ok {
		return errno
	}
	return EIO
}
