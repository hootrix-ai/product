package siteoauth

import (
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"hootrix-main-backend/internal/config"
)

var oauthHTTPClientOnce sync.Once
var oauthHTTPClient *http.Client

// OAuthHTTPClient 访问 GitHub / Google 等 IdP 的 HTTP 客户端（支持配置代理与环境变量 HTTP_PROXY）。
func OAuthHTTPClient() *http.Client {
	oauthHTTPClientOnce.Do(func() {
		transport := http.DefaultTransport.(*http.Transport).Clone()
		proxyRaw := strings.TrimSpace(os.Getenv("HOOTRIX_OUTBOUND_HTTP_PROXY"))
		if proxyRaw == "" {
			proxyRaw = strings.TrimSpace(config.GetString("app.MainSite.OutboundHTTPProxy"))
		}
		switch {
		case proxyRaw != "":
			if u, err := url.Parse(proxyRaw); err == nil {
				transport.Proxy = http.ProxyURL(u)
			} else {
				transport.Proxy = http.ProxyFromEnvironment
			}
		default:
			transport.Proxy = http.ProxyFromEnvironment
		}
		oauthHTTPClient = &http.Client{
			Transport: transport,
			Timeout:   0,
		}
	})
	return oauthHTTPClient
}

// ResetOAuthHTTPClientForTests 仅供测试重置单例。
func ResetOAuthHTTPClientForTests() {
	oauthHTTPClientOnce = sync.Once{}
	oauthHTTPClient = nil
}

// OAuthExchangeTimeout 换票 / userinfo 请求上限。
const OAuthExchangeTimeout = 25 * time.Second
