//go:build !windows

package safefile

import (
	"os"
	"syscall"
)

// Nonblocking prevents a concurrently substituted FIFO from hanging a run.
func Open(root *os.Root, name string) (*os.File, error) {
	return root.OpenFile(name, os.O_RDONLY|syscall.O_NONBLOCK, 0)
}
