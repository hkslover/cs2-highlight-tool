package wanmei

import (
	"bytes"
	"testing"
)

func TestWindowsLoginProtection(t *testing.T) {
	data := []byte("test-login-data")
	blob, err := protectLogin(data)
	if err != nil || bytes.Contains(blob, data) {
		t.Fatal("DPAPI protection failed", err)
	}
	restored, err := unprotectLogin(blob)
	if err != nil || !bytes.Equal(restored, data) {
		t.Fatal("DPAPI round trip failed", err)
	}
}
