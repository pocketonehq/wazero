//go:build ignore

// Copies wazero into this module, applying our patches and changing the package paths.
//
//	go run copy.go          write the copy
//	go run copy.go -check   fail if the copy differs from what this script writes
//	go run copy.go -test    run wazero's own tests, and the patches', on the patched upstream source
//
// To upgrade: change version below, run it, fix a patch that no longer applies, then run -test and go test.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
)

const (
	upstream = "github.com/tetratelabs/wazero"
	version  = "v1.12.0"
	module   = "pocketone.dev/wazero"
)

// Applied in this order.
var patches = []string{"exit-check.patch", "stack-limit.patch"}

// The packages PocketOne uses. The packages they import come along.
var packages = []string{".", "./api", "./sys", "./imports/wasi_snapshot_preview1"}

// Between them these reach every package that only some platforms import.
var targets = []string{"darwin/arm64", "linux/amd64", "linux/riscv64", "windows/amd64"}

// Files at the top of this repo that are ours, not copied.
var ours = map[string]bool{"copy.go": true, "wazero_test.go": true}

// Copied besides the code.
var notices = []string{"LICENSE", "NOTICE"}

// Upstream tests that exercise what the patches change. One integration test is left out: it fails on this wazero
// release without the patches too.
var tests = [][]string{
	{".", "./internal/engine/...", "./imports/wasi_snapshot_preview1", "./internal/integration_test/spectest/..."},
	{"-skip", "/before_listener_stack_iterator_offsets$", "./internal/integration_test/engine", "./internal/integration_test/filecache"},
}

func main() {
	check := flag.Bool("check", false, "compare instead of writing")
	test := flag.Bool("test", false, "test the patched upstream source instead of writing")
	flag.Parse()
	if err := run(*check, *test); err != nil {
		fmt.Fprintln(os.Stderr, "copy:", err)
		os.Exit(1)
	}
}

func run(check, test bool) error {
	if b, err := os.ReadFile("go.mod"); err != nil || !bytes.Contains(b, []byte("module "+module)) {
		return errors.New("run it from the root of " + module)
	}
	tmp, err := os.MkdirTemp("", "wazero-copy")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	src, err := patched(tmp)
	if err != nil {
		return err
	}
	if test {
		for _, args := range tests {
			cmd := exec.Command("go", append([]string{"test"}, args...)...)
			cmd.Dir, cmd.Env, cmd.Stdout, cmd.Stderr = src, env(), os.Stdout, os.Stderr
			if err := cmd.Run(); err != nil {
				return err
			}
		}
		return nil
	}

	files, err := collect(src)
	if err != nil {
		return err
	}
	have, err := existing()
	if err != nil {
		return err
	}
	if check {
		return compare(files, have)
	}
	for _, name := range have {
		if _, ok := files[name]; !ok {
			if err := os.Remove(name); err != nil {
				return err
			}
		}
	}
	for name, b := range files {
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(name, b, 0o644); err != nil {
			return err
		}
	}
	if _, err := goCmd(".", nil, "mod", "tidy"); err != nil {
		return err
	}
	fmt.Printf("wrote %d files\n", len(files))
	return nil
}

// patched downloads the upstream release (Go verifies it) and returns a copy of it with our patches applied.
func patched(tmp string) (string, error) {
	out, err := goCmd(tmp, nil, "mod", "download", "-json", upstream+"@"+version)
	if err != nil {
		return "", err
	}
	var mod struct{ Dir string }
	if err := json.Unmarshal(out, &mod); err != nil {
		return "", err
	}
	src := filepath.Join(tmp, "src")
	err = filepath.WalkDir(mod.Dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(mod.Dir, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(src, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(src, rel), b, 0o644)
	})
	if err != nil {
		return "", err
	}
	for _, patch := range patches {
		abs, err := filepath.Abs(patch)
		if err != nil {
			return "", err
		}
		cmd := exec.Command("git", "apply", "--whitespace=nowarn", abs)
		cmd.Dir, cmd.Stderr = src, os.Stderr
		// Not in a repo of its own, git would look for one above it and apply nothing.
		cmd.Env = append(os.Environ(), "GIT_CEILING_DIRECTORIES="+tmp)
		if err := cmd.Run(); err != nil {
			return "", fmt.Errorf("%s doesn't apply to %s %s: %w", patch, upstream, version, err)
		}
	}
	return src, nil
}

// collect returns the files of the copy, by their path in this repo: every platform's code, without tests.
func collect(src string) (map[string][]byte, error) {
	dirs := map[string]bool{}
	for _, t := range targets {
		goos, goarch, _ := strings.Cut(t, "/")
		out, err := goCmd(src, []string{"GOOS=" + goos, "GOARCH=" + goarch, "CGO_ENABLED=0"},
			append([]string{"list", "-deps", "-f", "{{.ImportPath}}"}, packages...)...)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", t, err)
		}
		for _, p := range strings.Fields(string(out)) {
			if p == upstream || strings.HasPrefix(p, upstream+"/") {
				dirs[path.Join(".", strings.TrimPrefix(p, upstream))] = true
			}
		}
	}
	files := map[string][]byte{}
	for dir := range dirs {
		entries, err := os.ReadDir(filepath.Join(src, dir))
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			ext := path.Ext(e.Name())
			if e.IsDir() || strings.HasSuffix(e.Name(), "_test.go") || (ext != ".go" && ext != ".s" && ext != ".h") {
				continue
			}
			b, err := os.ReadFile(filepath.Join(src, dir, e.Name()))
			if err != nil {
				return nil, err
			}
			b = bytes.ReplaceAll(b, []byte(`"`+upstream+`"`), []byte(`"`+module+`"`))
			b = bytes.ReplaceAll(b, []byte(`"`+upstream+`/`), []byte(`"`+module+`/`))
			for _, name := range []string{"entrypoint", "afterGoFunctionCallEntrypoint"} { // assembly functions
				link := "//go:linkname " + name + " "
				b = bytes.ReplaceAll(b, []byte(link+upstream+"/"), []byte(link+module+"/"))
			}
			head := fmt.Sprintf("// Copied from %s %s and changed by copy.go: see UPSTREAM.\n\n", upstream, version)
			files[path.Join(dir, e.Name())] = append([]byte(head), b...)
		}
	}
	for _, name := range notices {
		b, err := os.ReadFile(filepath.Join(src, name))
		if err != nil {
			return nil, err
		}
		files[name] = b
	}
	files["UPSTREAM"] = fmt.Appendf(nil, "Copied by copy.go, with the package paths changed and %s applied:\n\n%s %s -> %s\n", strings.Join(patches, " and "), upstream, version, module)
	return files, nil
}

// existing lists the copied files that are here now.
func existing() ([]string, error) {
	var out []string
	err := filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		p = filepath.ToSlash(p)
		if d.IsDir() {
			if p == ".git" || p == ".github" {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.Contains(p, "/") {
			copied := p == "UPSTREAM" || path.Ext(p) == ".go" || path.Ext(p) == ".s"
			for _, n := range notices {
				copied = copied || p == n
			}
			if ours[p] || !copied {
				return nil
			}
		}
		out = append(out, p)
		return nil
	})
	return out, err
}

func compare(files map[string][]byte, have []string) error {
	bad := 0
	for _, name := range have {
		if _, ok := files[name]; !ok {
			fmt.Println("not from upstream or the patches:", name)
			bad++
		}
	}
	for name, want := range files {
		if got, err := os.ReadFile(name); err != nil || !bytes.Equal(got, want) {
			fmt.Println("differs from upstream plus the patches:", name)
			bad++
		}
	}
	if bad > 0 {
		return fmt.Errorf("%d files differ; change a patch, not the copy, then run go run copy.go", bad)
	}
	fmt.Printf("all %d files match upstream plus the patches\n", len(files))
	return nil
}

func env(more ...string) []string {
	return append(append(os.Environ(), "GOWORK=off", "GOFLAGS="), more...)
}

func goCmd(dir string, extra []string, args ...string) ([]byte, error) {
	cmd := exec.Command("go", args...)
	cmd.Dir, cmd.Env, cmd.Stderr = dir, env(extra...), os.Stderr
	return cmd.Output()
}
