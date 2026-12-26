package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Stage once in the destination directory. Publication itself must fail on
// collision, including a name created by another export during the copy.
func exportVideo(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return fmt.Errorf("视频文件为空或不是普通文件")
	}
	out, err := os.CreateTemp(filepath.Dir(dst), ".export-*.tmp")
	if err != nil {
		return err
	}
	temp := out.Name()
	defer os.Remove(temp)
	n, copyErr := io.Copy(out, in)
	if err := errors.Join(copyErr, out.Close()); err != nil {
		return err
	}
	if n != info.Size() {
		return fmt.Errorf("复制期间视频大小发生变化")
	}
	ext := filepath.Ext(dst)
	stem := strings.TrimSuffix(dst, ext)
	for i := 0; i < 10000; i++ {
		name := dst
		if i > 0 {
			name = fmt.Sprintf("%s_%02d%s", stem, i, ext)
		}
		if err := publishExport(temp, name); !errors.Is(err, os.ErrExist) {
			return err
		}
	}
	return fmt.Errorf("无法分配导出文件名: %s", dst)
}
