package llmrouter

import (
	"net/http"
	"strings"
	"sync/atomic"
)

const (
	DEFAULT_APP_NAME = "pardnchiu/go-llm-router"
	DEFAULT_APP_URL  = "https://github.com/pardnchiu/go-llm-router"
)

type App struct {
	Name string
	URL  string
}

var currentApp atomic.Pointer[App]

func SetApp(name, url string) {
	if name = strings.TrimSpace(name); name == "" {
		return
	}
	currentApp.Store(&App{Name: name, URL: strings.TrimSpace(url)})
}

func CurrentApp() App {
	if app := currentApp.Load(); app != nil {
		return *app
	}
	return App{Name: DEFAULT_APP_NAME, URL: DEFAULT_APP_URL}
}

type userAgentTransport struct {
	base http.RoundTripper
}

func (t *userAgentTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Header.Get("User-Agent") == "" {
		req = req.Clone(req.Context())
		req.Header.Set("User-Agent", CurrentApp().Name)
	}
	return t.base.RoundTrip(req)
}

func WithUserAgent(client *http.Client) *http.Client {
	base := client.Transport
	if base == nil {
		base = http.DefaultTransport
	}
	wrapped := *client
	wrapped.Transport = &userAgentTransport{base: base}
	return &wrapped
}
