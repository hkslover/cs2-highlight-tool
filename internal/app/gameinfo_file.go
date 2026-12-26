package app

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"cs2-highlight-tool-v2/internal/producegame"
)

// Reject obvious truncation without parsing or rewriting unrelated KeyValues.
// Quoted strings and line comments can contain literal braces.
func usableGameInfo(data []byte) bool {
	if !producegame.HasSearchPath(string(data), "csgo") || bytes.IndexByte(data, 0) >= 0 {
		return false
	}
	depth := 0
	sawBlock := false
	for line := range strings.Lines(string(data)) {
		quoted := false
		for i := 0; i < len(line); i++ {
			c := line[i]
			if quoted && c == '\\' {
				i++
				continue
			}
			if c == '"' {
				quoted = !quoted
				continue
			}
			if quoted {
				continue
			}
			if c == '/' && i+1 < len(line) && line[i+1] == '/' {
				break
			}
			if c == '{' {
				sawBlock = true
				depth++
			}
			if c == '}' {
				depth--
				if depth < 0 {
					return false
				}
			}
		}
		if quoted {
			return false
		}
	}
	return sawBlock && depth == 0 && strings.Contains(strings.ToLower(string(data)), "searchpaths")
}

// Publish a fully written sibling without removing the live file first.
// Keep the session backup until the committed contents have been read back.
func writeGameInfo(path string, data []byte) error {
	if !usableGameInfo(data) {
		return fmt.Errorf("gameinfo.gi 内容不完整，已停止写入: %s", path)
	}
	mode := os.FileMode(0644)
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("不是普通文件: %s", path)
		}
		mode = info.Mode().Perm()
	} else if !os.IsNotExist(err) {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".gameinfo-*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err = os.Chmod(tmp, mode); err != nil {
		return err
	}
	if err = os.Rename(tmp, path); err != nil {
		return err
	}
	got, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !bytes.Equal(got, data) {
		return fmt.Errorf("gameinfo.gi 写入校验失败: %s", path)
	}
	return nil
}
