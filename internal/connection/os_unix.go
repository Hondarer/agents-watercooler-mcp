//go:build !windows

package connection

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"

	"github.com/hondarer/agents-watercooler-mcp/internal/ownerdir"
)

// defaultDir is $XDG_RUNTIME_DIR/agents-watercooler-mcp/connections. If XDG_RUNTIME_DIR is unset,
// it is agents-watercooler-mcp-UID/connections in the temporary directory, which on macOS is
// always /tmp and not $TMPDIR.
func defaultDir() (string, error) {
	var base string
	if xdg := os.Getenv("XDG_RUNTIME_DIR"); xdg != "" {
		base = filepath.Join(xdg, "agents-watercooler-mcp")
	} else {
		tmp := os.TempDir()
		if runtime.GOOS == "darwin" {
			tmp = "/tmp"
		}
		base = filepath.Join(tmp, fmt.Sprintf("agents-watercooler-mcp-%d", os.Getuid()))
	}
	dir := filepath.Join(base, "connections")
	for _, d := range []string{base, dir} {
		if err := ownerdir.Ensure(d); err != nil {
			return "", err
		}
	}
	return dir, nil
}

// tryLock takes an exclusive lock of f without waiting.
func tryLock(f *os.File) error {
	return syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
}
