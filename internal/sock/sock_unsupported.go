// Copied from github.com/tetratelabs/wazero v1.12.0 and changed by copy.go: see UPSTREAM.

//go:build plan9 || js

package sock

// plan9/js doesn't declare these constants
const (
	SHUT_RD = 1 << iota
	SHUT_WR
	SHUT_RDWR = SHUT_RD | SHUT_WR
)
