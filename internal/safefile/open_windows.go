//go:build windows

package safefile

import "os"

func Open(root *os.Root, name string) (*os.File, error) { return root.Open(name) }
