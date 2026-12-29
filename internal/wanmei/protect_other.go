//go:build !windows

package wanmei

import "errors"

func protectLogin([]byte) ([]byte, error) {
	return nil, errors.New("完美手机号登录仅支持 Windows")
}
func unprotectLogin(data []byte) ([]byte, error) { return protectLogin(data) }
