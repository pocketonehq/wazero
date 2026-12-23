// Copied from github.com/tetratelabs/wazero v1.12.0 and changed by copy.go: see UPSTREAM.

package expctxkeys

// ImportResolverKey is a context.Context Value key.
// Its associated value should be an ImportResolver.
// See issue 2294.
type ImportResolverKey struct{}
