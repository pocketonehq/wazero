// Copied from github.com/tetratelabs/wazero v1.12.0 and changed by copy.go: see UPSTREAM.

//go:build plan9 || aix

package sys

func syscallToErrno(err error) (Errno, bool) {
	return 0, false
}
