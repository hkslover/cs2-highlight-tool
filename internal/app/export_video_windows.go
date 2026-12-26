package app

import "golang.org/x/sys/windows"

// MoveFile never replaces a destination and also works on exFAT.
func publishExport(temp, dst string) error {
	from, err := windows.UTF16PtrFromString(temp)
	if err != nil {
		return err
	}
	to, err := windows.UTF16PtrFromString(dst)
	if err != nil {
		return err
	}
	return windows.MoveFile(from, to)
}
