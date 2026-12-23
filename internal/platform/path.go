// Copied from github.com/tetratelabs/wazero v1.12.0 and changed by copy.go: see UPSTREAM.

//go:build !windows

package platform

// ToPosixPath returns the input, as only windows might return backslashes.
func ToPosixPath(in string) string { return in }
