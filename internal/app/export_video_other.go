//go:build !windows

package app

import "os"

// Link creates the final name exclusively. The caller removes the temp name.
func publishExport(temp, dst string) error { return os.Link(temp, dst) }
