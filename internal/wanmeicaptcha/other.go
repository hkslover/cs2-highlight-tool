//go:build !windows

package wanmeicaptcha

import (
	"context"
	"errors"
)

func RunHelper() bool { return false }
func Verify(context.Context, string) (string, error) {
	return "", errors.New("完美人机验证仅支持 Windows")
}
