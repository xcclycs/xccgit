// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package proxy

import (
	"net/http"
	"net/url"
	"os"
	"sync"
	"testing"

	"gitea.dev/modules/setting"

	"github.com/stretchr/testify/assert"
)

func resetProxyState() {
	once = sync.Once{}
	hostMatchers = nil
	setting.Proxy.Enabled = false
	setting.Proxy.ProxyURL = ""
	setting.Proxy.ProxyURLFixed = nil
	setting.Proxy.ProxyHosts = nil
	os.Unsetenv("http_proxy")
	os.Unsetenv("https_proxy")
	os.Unsetenv("HTTP_PROXY")
	os.Unsetenv("HTTPS_PROXY")
	os.Unsetenv("no_proxy")
	os.Unsetenv("NO_PROXY")
}

func TestGetProxyURL_Disabled(t *testing.T) {
	resetProxyState()
	assert.Equal(t, "", GetProxyURL())
}

func TestGetProxyURL_FromSetting(t *testing.T) {
	resetProxyState()
	setting.Proxy.Enabled = true
	setting.Proxy.ProxyURL = "http://proxy.example.com:8080"
	assert.Equal(t, "http://proxy.example.com:8080", GetProxyURL())
}

func TestGetProxyURL_FromEnvHttp(t *testing.T) {
	resetProxyState()
	setting.Proxy.Enabled = true
	os.Setenv("http_proxy", "http://env-proxy.example.com:3128")
	defer os.Unsetenv("http_proxy")
	assert.Equal(t, "http://env-proxy.example.com:3128", GetProxyURL())
}

func TestGetProxyURL_FromEnvHttps(t *testing.T) {
	resetProxyState()
	setting.Proxy.Enabled = true
	os.Setenv("https_proxy", "https://env-proxy.example.com:3128")
	defer os.Unsetenv("https_proxy")
	assert.Equal(t, "https://env-proxy.example.com:3128", GetProxyURL())
}

func TestGetProxyURL_SettingOverridesEnv(t *testing.T) {
	resetProxyState()
	setting.Proxy.Enabled = true
	setting.Proxy.ProxyURL = "http://setting-proxy:8080"
	os.Setenv("http_proxy", "http://env-proxy:3128")
	defer os.Unsetenv("http_proxy")
	assert.Equal(t, "http://setting-proxy:8080", GetProxyURL())
}

func TestProxy_Disabled(t *testing.T) {
	resetProxyState()
	fn := Proxy()
	req := &http.Request{URL: mustParseURL(t, "http://example.com/path")}
	u, err := fn(req)
	assert.NoError(t, err)
	assert.Nil(t, u)
}

func TestProxy_FromEnvironment(t *testing.T) {
	resetProxyState()
	setting.Proxy.Enabled = true
	fn := Proxy()
	assert.NotNil(t, fn)
	req := &http.Request{URL: mustParseURL(t, "http://example.com/path")}
	u, err := fn(req)
	assert.NoError(t, err)
	assert.Nil(t, u)
}

func TestProxy_MatchHosts(t *testing.T) {
	resetProxyState()
	setting.Proxy.Enabled = true
	setting.Proxy.ProxyURL = "http://proxy.example.com:8080"
	setting.Proxy.ProxyURLFixed = mustParseURL(t, "http://proxy.example.com:8080")
	setting.Proxy.ProxyHosts = []string{"*.internal.corp", "private.local"}

	fn := Proxy()

	t.Run("matched wildcard host", func(t *testing.T) {
		req := &http.Request{URL: mustParseURL(t, "http://app.internal.corp/api")}
		u, err := fn(req)
		assert.NoError(t, err)
		assert.NotNil(t, u)
		assert.Equal(t, "proxy.example.com", u.Hostname())
	})

	t.Run("exact host match", func(t *testing.T) {
		req := &http.Request{URL: mustParseURL(t, "https://private.local/file")}
		u, err := fn(req)
		assert.NoError(t, err)
		assert.NotNil(t, u)
	})

	t.Run("unmatched host falls through", func(t *testing.T) {
		req := &http.Request{URL: mustParseURL(t, "https://github.com/gitea/gitea")}
		u, err := fn(req)
		assert.NoError(t, err)
		assert.Nil(t, u)
	})
}

func TestMatch_Disabled(t *testing.T) {
	resetProxyState()
	assert.False(t, Match("any.host.com"))
}

func TestMatch_EnabledNoRules(t *testing.T) {
	resetProxyState()
	setting.Proxy.Enabled = true
	assert.False(t, Match("any.host.com"))
}

func TestMatch_Wildcard(t *testing.T) {
	resetProxyState()
	setting.Proxy.Enabled = true
	setting.Proxy.ProxyURL = "http://proxy.example.com:8080"
	setting.Proxy.ProxyURLFixed = mustParseURL(t, "http://proxy.example.com:8080")
	setting.Proxy.ProxyHosts = []string{"*.internal.corp"}

	assert.True(t, Match("db.internal.corp"))
	assert.True(t, Match("api.internal.corp"))
	assert.False(t, Match("external.com"))
	assert.False(t, Match("internal.corp"))
}

func TestEnvWithProxy_HTTP(t *testing.T) {
	resetProxyState()
	setting.Proxy.Enabled = true
	setting.Proxy.ProxyURL = "http://proxy.example.com:8080"
	setting.Proxy.ProxyURLFixed = mustParseURL(t, "http://proxy.example.com:8080")
	setting.Proxy.ProxyHosts = []string{"*.internal.corp"}

	u := mustParseURL(t, "http://api.internal.corp/data")
	envs := EnvWithProxy(u)
	found := false
	for _, e := range envs {
		if e == "https_proxy=http://proxy.example.com:8080" {
			found = true
			break
		}
	}
	assert.True(t, found, "expected https_proxy env to be added")
}

func TestEnvWithProxy_HTTPS(t *testing.T) {
	resetProxyState()
	setting.Proxy.Enabled = true
	setting.Proxy.ProxyURL = "http://proxy.example.com:8080"
	setting.Proxy.ProxyURLFixed = mustParseURL(t, "http://proxy.example.com:8080")
	setting.Proxy.ProxyHosts = []string{"*.internal.corp"}

	u := mustParseURL(t, "https://api.internal.corp/data")
	envs := EnvWithProxy(u)
	found := false
	for _, e := range envs {
		if e == "https_proxy=http://proxy.example.com:8080" {
			found = true
			break
		}
	}
	assert.True(t, found)
}

func TestEnvWithProxy_NonHTTP(t *testing.T) {
	resetProxyState()
	setting.Proxy.Enabled = true
	setting.Proxy.ProxyURL = "http://proxy.example.com:8080"
	setting.Proxy.ProxyURLFixed = mustParseURL(t, "http://proxy.example.com:8080")
	setting.Proxy.ProxyHosts = []string{"*.internal.corp"}

	u := mustParseURL(t, "ssh://git.internal.corp/repo.git")
	envs := EnvWithProxy(u)
	for _, e := range envs {
		assert.NotContains(t, e, "https_proxy=")
	}
}

func TestEnvWithProxy_NotMatched(t *testing.T) {
	resetProxyState()
	setting.Proxy.Enabled = true
	setting.Proxy.ProxyURL = "http://proxy.example.com:8080"
	setting.Proxy.ProxyURLFixed = mustParseURL(t, "http://proxy.example.com:8080")
	setting.Proxy.ProxyHosts = []string{"*.internal.corp"}

	u := mustParseURL(t, "https://external.com/data")
	envs := EnvWithProxy(u)
	for _, e := range envs {
		assert.NotContains(t, e, "https_proxy=")
	}
}

func mustParseURL(t *testing.T, s string) *url.URL {
	t.Helper()
	u, err := url.Parse(s)
	assert.NoError(t, err)
	return u
}
