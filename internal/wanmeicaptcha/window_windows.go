package wanmeicaptcha

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"runtime"
	"time"
	"unsafe"

	"cs2-highlight-tool-v2/internal/wanmei"
	"github.com/wailsapp/go-webview2/pkg/edge"
	"golang.org/x/sys/windows"
)

const helperFlag = "--wanmei-captcha"

var errWindow = errors.New("无法打开完美人机验证，请检查 WebView2 和网络连接")

// go-webview2 can exit the process on controller errors. Run the popup in
// our own executable with private pipes, before Wails/single-instance setup.
func Verify(ctx context.Context, ticket string) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", errWindow
	}
	profile, err := os.MkdirTemp("", "cs2-wanmei-webview-*")
	if err != nil {
		return "", errWindow
	}
	defer func() {
		// WebView2 may briefly hold profile files after controller shutdown.
		for range 10 {
			if os.RemoveAll(profile) == nil {
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
	}()
	cmd := exec.CommandContext(ctx, exe, helperFlag, profile)
	cmd.Stdin = bytes.NewBufferString(ticket)
	cmd.WaitDelay = 2 * time.Second
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return "", errors.New("人机验证已取消或超时，请重新获取验证码")
	}
	var result reply
	if err != nil || json.Unmarshal(out, &result) != nil {
		return "", errWindow
	}
	switch result.Status {
	case "ok":
		if result.Code != "" {
			return result.Code, nil
		}
	case "cancel":
		return "", errors.New("已取消人机验证")
	case "expired":
		return "", errors.New("人机验证票据已过期，请重新获取验证码")
	}
	return "", errWindow
}

func RunHelper() bool {
	if len(os.Args) != 3 || os.Args[1] != helperFlag {
		return false
	}
	ticket, err := io.ReadAll(io.LimitReader(os.Stdin, 257))
	if err == nil && len(ticket) > 0 && len(ticket) <= 256 {
		result := openWindow(os.Args[2], string(ticket))
		_ = json.NewEncoder(os.Stdout).Encode(result)
	}
	return true
}

type windowClass struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClassExtra, WindowExtra            int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Name                         *uint16
	SmallIcon                          uintptr
}
type message struct {
	Window         uintptr
	ID             uint32
	WParam, LParam uintptr
	Time           uint32
	X, Y           int32
	Private        uint32
}

func openWindow(profile, ticket string) reply {
	// edge initializes the main OS thread as a COM STA in its init function.
	runtime.LockOSThread()
	user := windows.NewLazySystemDLL("user32.dll")
	defProc := user.NewProc("DefWindowProcW")
	quit := user.NewProc("PostQuitMessage")
	getMessage := user.NewProc("GetMessageW")
	translate := user.NewProc("TranslateMessage")
	dispatch := user.NewProc("DispatchMessageW")
	var instance windows.Handle
	if windows.GetModuleHandleEx(windows.GET_MODULE_HANDLE_EX_FLAG_UNCHANGED_REFCOUNT, nil, &instance) != nil {
		return reply{}
	}
	var view *edge.Chromium
	name, _ := windows.UTF16PtrFromString("CS2WanmeiCaptcha")
	title, _ := windows.UTF16PtrFromString("完美世界电竞 · 人机验证")
	class := windowClass{Instance: uintptr(instance), Name: name, Background: 6}
	class.Size = uint32(unsafe.Sizeof(class))
	class.Proc = windows.NewCallback(func(hwnd uintptr, msg uint32, w, l uintptr) uintptr {
		switch msg {
		case 2: // WM_DESTROY
			quit.Call(0)
			return 0
		case 5: // WM_SIZE
			if view != nil {
				view.Resize()
			}
		case 7: // WM_SETFOCUS
			if view != nil {
				view.Focus()
			}
		}
		r, _, _ := defProc.Call(hwnd, uintptr(msg), w, l)
		return r
	})
	if atom, _, _ := user.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&class))); atom == 0 {
		return reply{}
	}
	metrics := user.NewProc("GetSystemMetrics")
	sw, _, _ := metrics.Call(0)
	sh, _, _ := metrics.Call(1)
	dpi := uintptr(96)
	if proc := user.NewProc("GetDpiForSystem"); proc.Find() == nil {
		dpi, _, _ = proc.Call()
	}
	width, height := min(sw, 460*dpi/96), min(sh*9/10, 680*dpi/96)
	const style = 0x00CF0000 | 0x02000000 // WS_OVERLAPPEDWINDOW | WS_CLIPCHILDREN
	hwnd, _, _ := user.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(title)), style, (sw-width)/2, (sh-height)/2, width, height, 0, 0, uintptr(instance), 0)
	if hwnd == 0 {
		return reply{}
	}
	defer user.NewProc("DestroyWindow").Call(hwnd)
	browser := edge.NewChromium()
	browser.DataPath = profile
	browser.SetGlobalPermission(edge.CoreWebView2PermissionStateDeny)
	browser.SetErrorCallback(func(error) { os.Exit(1) })
	if !browser.Embed(hwnd) {
		return reply{}
	}
	view = browser
	defer view.ShuttingDown()
	settings, err := view.GetSettings()
	if err != nil {
		return reply{}
	}
	defer settings.Release()
	if settings.PutAreHostObjectsAllowed(false) != nil {
		return reply{}
	}
	_ = settings.PutAreDevToolsEnabled(false)
	_ = settings.PutAreDefaultContextMenusEnabled(false)
	_ = settings.PutIsStatusBarEnabled(false)
	result := reply{Status: "cancel"}
	finish := func(r reply) { result = r; quit.Call(0) }
	view.ProcessFailedCallback = func(*edge.ICoreWebView2, *edge.ICoreWebView2ProcessFailedEventArgs) { finish(reply{}) }
	view.MessageCallback = func(raw string, sender *edge.ICoreWebView2, args *edge.ICoreWebView2WebMessageReceivedEventArgs) {
		source, err := args.GetSource()
		current, e := sender.GetSource()
		if err != nil || e != nil || current != source {
			return
		}
		if r := readReply(source, ticket, raw); r.Status != "" {
			finish(r)
		}
	}
	script := bridgeScript(ticket)
	view.NavigationCompletedCallback = func(sender *edge.ICoreWebView2, _ *edge.ICoreWebView2NavigationCompletedEventArgs) {
		source, err := sender.GetSource()
		if source == "about:blank" {
			return
		}
		if err != nil || source != wanmei.CaptchaURL {
			finish(reply{})
			return
		}
		// Also handle slow registration of the document-created script.
		view.Eval(script)
	}
	view.Init(script)
	view.Resize()
	user.NewProc("ShowWindow").Call(hwnd, 5)
	if view.Show() != nil {
		return reply{}
	}
	view.Navigate(wanmei.CaptchaURL)
	var msg message

	for {
		r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		translate.Call(uintptr(unsafe.Pointer(&msg)))
		dispatch.Call(uintptr(unsafe.Pointer(&msg)))
	}
	runtime.KeepAlive(view)
	return result
}
