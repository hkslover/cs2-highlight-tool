//go:build !windows

package app

import "os"

func isStorageReparsePoint(os.FileInfo) bool { return false }
