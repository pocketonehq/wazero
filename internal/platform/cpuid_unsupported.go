// Copied from github.com/tetratelabs/wazero v1.12.0 and changed by copy.go: see UPSTREAM.

//go:build !(amd64 || arm64)

package platform

const CpuFeatures CpuFeatureFlags = 0
