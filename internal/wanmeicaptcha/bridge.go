// Package wanmeicaptcha isolates the official verification page from Wails.
// No application bindings, login credentials or SMS codes enter this view.
package wanmeicaptcha

import (
	"encoding/json"
	"strings"

	"cs2-highlight-tool-v2/internal/wanmei"
)

type reply struct {
	Code   string `json:"code,omitempty"`
	Status string `json:"status"`
}

func readReply(source, ticket, raw string) reply {
	if source != wanmei.CaptchaURL || len(raw) > 16384 {
		return reply{}
	}
	var msg struct {
		Type string `json:"type"`
		Data struct {
			Ticket string `json:"ticket"`
			AppID  string `json:"appid"`
			Code   string `json:"ecCode"`
		} `json:"data"`
	}
	if json.Unmarshal([]byte(raw), &msg) != nil {
		return reply{}
	}
	switch msg.Type {
	case "ticketInvalid", "refreshTicket":
		return reply{Status: "expired"}
	case "verifyFinish":
		if msg.Data.Ticket == ticket && ticket != "" && msg.Data.AppID == wanmei.CaptchaAppID && strings.TrimSpace(msg.Data.Code) != "" {
			return reply{Status: "ok", Code: msg.Data.Code}
		}
	}
	return reply{}
}

// The page polls for sliderCaptcha until ready. Guard the document as well
// as the native message source, including after a redirect or frame load.
func bridgeScript(ticket string) string {
	params, _ := json.Marshal(map[string]string{"ticket": ticket, "appid": wanmei.CaptchaAppID, "url": wanmei.CaptchaURL})
	return `(() => {
 const {ticket, appid, url} = ` + string(params) + `;
 if (window !== window.top || location.href !== url || window.__wanmeiBridge) return;
 window.__wanmeiBridge = true;
 const bridge = {postMessage(raw) {
   const msg = typeof raw === 'string' ? JSON.parse(raw) : raw;
   if (msg.type === 'getInitData') {
     if (/^callback[0-9]+$/.test(msg.callback) && typeof window[msg.callback] === 'function')
       window[msg.callback]({code:0, result:{ticket, appid}});
   } else if (['verifyFinish','ticketInvalid','refreshTicket'].includes(msg.type)) {
     window.chrome.webview.postMessage(JSON.stringify(msg));
   }
 }};
 window.webkit = window.webkit || {};
 window.webkit.messageHandlers = window.webkit.messageHandlers || {};
 window.webkit.messageHandlers.sliderCaptcha = bridge;
 window.sliderCaptcha = bridge;
})();`
}
