package wazero_test

import (
	"context"
	"errors"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"pocketone.dev/wazero"
	"pocketone.dev/wazero/sys"
)

// module is a WASM module with one exported function, run, whose code is body.
func module(body ...byte) []byte {
	code := []byte{0, 'a', 's', 'm', 1, 0, 0, 0, // header
		1, 5, 1, 0x60, 0, 1, 0x7f, // type: () -> i32
		3, 2, 1, 0, // one function
		7, 7, 1, 3, 'r', 'u', 'n', 0, 0, // exported
		10, byte(len(body) + 4), 1, byte(len(body) + 2), 0} // its code, with no locals
	return append(append(code, body...), 0x0b)
}

// TestRun runs compiled code, compiled and then from the cache folder. Upstream's own tests, and the patches', run with
// go run copy.go -test; these check that the renamed copy works on each platform.
func TestRun(t *testing.T) {
	ctx, dir := context.Background(), t.TempDir()
	for range 2 {
		cache, err := wazero.NewCompilationCacheWithDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		rt := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfig().WithCloseOnContextDone(true).WithCompilationCache(cache))
		m, err := rt.Instantiate(ctx, module(0x41, 42)) // i32.const 42
		if err != nil {
			t.Fatal(err)
		}
		if got, err := m.ExportedFunction("run").Call(ctx); err != nil || len(got) != 1 || got[0] != 42 {
			t.Fatal(got, err)
		}
		rt.Close(ctx)
		cache.Close(ctx)
	}
	if e, err := os.ReadDir(dir); err != nil || len(e) != 1 || !strings.HasPrefix(e[0].Name(), "wazero-") {
		t.Fatal(e, err)
	}
}

// TestStops: code that never ends stops when its context does.
func TestStops(t *testing.T) {
	for name, body := range map[string][]byte{
		"loop":         {0x03, 0x40, 0x0c, 0, 0x0b, 0x41, 0},                                                             // loop; br 0; end; i32.const 0
		"nested loops": {0x41, 0, 0x04, 0x7f, 0x41, 0, 0x05, 0x03, 0x7f, 0x03, 0x40, 0x0c, 1, 0x0b, 0x41, 0, 0x0b, 0x0b}, // nested loops in an else
	} {
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		rt := wazero.NewRuntimeWithConfig(context.Background(), wazero.NewRuntimeConfig().WithCloseOnContextDone(true))
		m, err := rt.Instantiate(context.Background(), module(body...))
		if err != nil {
			t.Fatal(name, err)
		}
		start := time.Now()
		_, err = m.ExportedFunction("run").Call(ctx)
		var exit *sys.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != sys.ExitCodeDeadlineExceeded || time.Since(start) > time.Second {
			t.Fatalf("%s: %v after %v", name, err, time.Since(start))
		}
		cancel()
		rt.Close(context.Background())
	}
}

// TestStackLimit: a function that calls itself without end overflows a small stack, and leaves a working module.
func TestStackLimit(t *testing.T) {
	ctx := context.Background()
	rt := wazero.NewRuntime(ctx)
	defer rt.Close(ctx)
	m, err := rt.Instantiate(ctx, module(0x10, 0)) // call 0
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		_, err := m.ExportedFunction("run").Call(ctx)
		runtime.ReadMemStats(&after)
		if err == nil || !strings.Contains(err.Error(), "stack overflow") {
			t.Fatal(err)
		}
		if n := (after.TotalAlloc - before.TotalAlloc) >> 20; n > 16 { // every size it grew through
			t.Fatalf("took %d MB", n)
		}
	}
}
