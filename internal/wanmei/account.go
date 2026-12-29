package wanmei

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"cs2-highlight-tool-v2/internal/download"
)

var errAuthBusy = errors.New("正在处理完美登录，请稍后重试")

type challenge struct{ phone, device string }
type savedLogin struct {
	Token     string
	SteamID   string
	LoginTime int64
	DeviceID  string
}

// Account belongs to one workspace. Only interactive operations contend for
// auth. Readers take an immutable snapshot, never a lock across network I/O.
type Account struct {
	auth               sync.Mutex
	file               sync.Mutex
	pending            challenge
	resendAfter        time.Time
	http               *http.Client
	path               string
	protect, unprotect func([]byte) ([]byte, error)
}

func NewAccount(root string) *Account {
	return &Account{
		path:      filepath.Join(root, "wanmei-login.dat"),
		protect:   protectLogin,
		unprotect: unprotectLogin,
		http:      &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}
}

func (a *Account) save(ctx context.Context, s savedLogin) error {
	data, _ := json.Marshal(s)
	encrypted, err := a.protect(data)
	if err != nil {
		return errors.New("无法使用 Windows 账户加密完美登录信息")
	}
	a.file.Lock()
	defer a.file.Unlock()
	if err := download.CopyReaderAtomic(ctx, bytes.NewReader(encrypted), a.path); err != nil {
		return errors.New("无法保存完美登录信息，请检查工作目录权限")
	}
	return nil
}

func (a *Account) Logout() error {
	if !a.auth.TryLock() {
		return errAuthBusy
	}
	defer a.auth.Unlock()
	a.file.Lock()
	defer a.file.Unlock()
	info, err := os.Lstat(a.path)
	if err == nil && info.Mode().IsRegular() {
		err = os.Remove(a.path)
	} else if err == nil {
		return errors.New("完美登录缓存路径异常")
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return errors.New("无法清除完美登录信息")
	}
	a.pending = challenge{}
	return nil
}

// A zero snapshot selects the existing client flow. Unreadable credentials
// must never silently switch to a potentially different desktop account.
type Session struct {
	login    *localLoginInfo
	deviceID string
	invalid  bool
}

func (a *Account) Snapshot() Session {
	if a == nil {
		return Session{}
	}
	a.file.Lock()
	defer a.file.Unlock()
	info, err := os.Lstat(a.path)
	if errors.Is(err, os.ErrNotExist) {
		return Session{}
	}
	invalid := Session{invalid: true}
	if err != nil || !info.Mode().IsRegular() || info.Size() > 65536 {
		return invalid
	}
	blob, err := os.ReadFile(a.path)
	if err != nil || len(blob) == 0 {
		return invalid
	}
	raw, err := a.unprotect(blob)
	if err != nil {
		return invalid
	}
	var s savedLogin
	if json.Unmarshal(raw, &s) != nil || s.Token == "" || len(s.SteamID) != 17 || s.LoginTime <= 0 || s.DeviceID == "" {
		return invalid
	}
	return Session{login: &localLoginInfo{Token: s.Token, SteamID: s.SteamID, ServerTime: strconv.FormatInt(s.LoginTime, 10)}, deviceID: s.DeviceID}
}

// HasPhoneLogin reports the selected source even if a saved login is
// unreadable. Validation happens when the caller lists matches.
func (a *Account) HasPhoneLogin() bool {
	a.file.Lock()
	defer a.file.Unlock()
	_, err := os.Lstat(a.path)
	return !errors.Is(err, os.ErrNotExist)
}

func (s Session) credentials(ctx context.Context) (*localLoginInfo, ClientStatus, error) {
	if s.invalid {
		return nil, PhoneExpired, nil
	}
	if s.login != nil {
		return s.login, ClientReady, nil
	}
	return fetchLocalLoginInfoContext(ctx)
}
