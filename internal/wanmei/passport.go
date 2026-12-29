package wanmei

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	passportBase = "https://passport.pwesports.cn"
	appVersion   = "4.2.2"
	CaptchaURL   = "https://cstatic.games.wanmei.com/captchas/ai-html/index.html"
	CaptchaAppID = "20041"
)

type CaptchaFunc func(context.Context, string) (string, error)

var (
	phoneNumber = regexp.MustCompile(`^[0-9]{7,15}$`)
	smsCode     = regexp.MustCompile(`^[0-9]{4,8}$`)
)

type passportResponse struct {
	Code   *int            `json:"code"`
	Ticket string          `json:"capTicket"`
	URL    string          `json:"url"`
	Result json.RawMessage `json:"result"`
}

type loginPayload struct {
	LoginResult *struct {
		AccountInfo passportUser `json:"accountInfo"`
	} `json:"loginResult"`
	AccountInfo *passportUser `json:"accountInfo"`
	passportUser
}

type passportUser struct {
	Token   string      `json:"token"`
	SteamID json.Number `json:"steamId"`
}

func newDeviceID() string {
	var id [16]byte
	rand.Read(id[:])
	id[6] = (id[6] & 15) | 64
	id[8] = (id[8] & 63) | 128
	return hex.EncodeToString(id[:])
}

// Do not propagate request URLs, raw responses or transport errors. The SMS
// endpoint includes the phone number and the verification proof in its query.
func (a *Account) request(ctx context.Context, path, device string, body []byte) (*passportResponse, error) {
	method := http.MethodGet
	if body != nil {
		method = http.MethodPost
	}
	req, err := http.NewRequestWithContext(ctx, method, passportBase+path, bytes.NewReader(body))
	if err != nil {
		return nil, errors.New("创建完美登录请求失败")
	}
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")
	req.Header.Set("User-Agent", "esport-app/"+appVersion+" (iPhone; iOS 17.4; Scale/3.00)")
	req.Header.Set("appId", "2")
	req.Header.Set("appversion", appVersion)
	req.Header.Set("platform", "iOS")
	req.Header.Set("deviceId", device)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := a.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errors.New("连接完美登录服务失败，请检查网络后重试")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("完美登录服务 HTTP %d", resp.StatusCode)
	}
	var result passportResponse
	if err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result); err != nil || result.Code == nil {
		return nil, errors.New("完美登录响应格式异常")
	}
	switch *result.Code {
	case 0:
		return &result, nil
	case 1015:
		return nil, errors.New("手机号格式或号段无效")
	case 1026:
		return nil, errors.New("人机验证失败，请重新验证")
	case 20001:
		return nil, errors.New("短信验证码错误或已过期")
	case 90001:
		return nil, errors.New("完美登录服务繁忙，请稍后重试")
	default:
		return nil, fmt.Errorf("完美登录请求失败（错误码 %d）", *result.Code)
	}
}

func (a *Account) SendSMS(ctx context.Context, phone string, verify CaptchaFunc) error {
	if !a.auth.TryLock() {
		return errAuthBusy
	}
	defer a.auth.Unlock()
	if !phoneNumber.MatchString(phone) {
		return errors.New("请输入有效的手机号")
	}
	if left := time.Until(a.resendAfter); left > 0 {
		return fmt.Errorf("请在 %d 秒后再获取验证码", int(left.Seconds())+1)
	}
	device := a.Snapshot().deviceID
	if device == "" {
		device = newDeviceID()
	}
	init, err := a.request(ctx, "/initcaptcha", device, nil)
	if err != nil {
		return err
	}
	if init.URL != "" && init.URL != CaptchaURL || init.Ticket == "" || len(init.Ticket) > 256 {
		return errors.New("完美人机验证页面或票据异常")
	}
	verifyCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	proof, err := verify(verifyCtx, init.Ticket)
	if err != nil {
		return err
	}
	if verifyCtx.Err() != nil || strings.TrimSpace(proof) == "" {
		return errors.New("人机验证未完成，请重试")
	}
	q := url.Values{"mobilePhone": {phone}, "reason": {"1"}, "capTicket": {init.Ticket}, "secCode": {proof}}
	if _, err = a.request(ctx, "/securitycode?"+q.Encode(), device, nil); err != nil {
		return err
	}
	a.resendAfter = time.Now().Add(time.Minute)
	a.pending = challenge{phone, device}
	return nil
}

func (a *Account) Login(ctx context.Context, phone, code string) error {
	if !a.auth.TryLock() {
		return errAuthBusy
	}
	defer a.auth.Unlock()
	if !phoneNumber.MatchString(phone) || a.pending.phone != phone {
		return errors.New("请先为当前手机号获取验证码")
	}
	if !smsCode.MatchString(code) {
		return errors.New("请输入正确的短信验证码")
	}
	body, _ := json.Marshal(map[string]any{"appId": 2, "mobilePhone": phone, "securityCode": code})
	res, err := a.request(ctx, "/account/login", a.pending.device, body)
	if err != nil {
		return err
	}
	var result loginPayload
	if json.Unmarshal(res.Result, &result) != nil {
		return errors.New("完美登录响应缺少有效账号信息")
	}
	// Select one complete account object. Never fill missing fields from a
	// different account in a legacy response path.
	user := result.passportUser
	if result.LoginResult != nil {
		user = result.LoginResult.AccountInfo
	} else if result.AccountInfo != nil {
		user = *result.AccountInfo
	}
	// Keep SteamID64 exact even when the server returns a JSON number.
	id := user.SteamID.String()
	if _, err := strconv.ParseUint(id, 10, 64); err != nil || len(id) != 17 {
		return errors.New("完美登录响应中缺少有效的 SteamID")
	}
	if strings.TrimSpace(user.Token) == "" || strings.ContainsAny(user.Token, "\r\n") {
		return errors.New("完美登录响应缺少有效凭据")
	}
	// The mobile response has no serverTime. Capture the successful login
	// instant once, in Unix seconds, and retain it across restarts.
	saved := savedLogin{Token: user.Token, SteamID: id, LoginTime: time.Now().Unix(), DeviceID: a.pending.device}
	if err := a.save(ctx, saved); err != nil {
		return err
	}
	a.pending = challenge{}
	return nil
}
