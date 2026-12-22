package proxybase

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPublicBaseHandlesIPv6HostWithoutPort(t *testing.T) {
	for _, tc := range []struct {
		name, host, port, want string
	}{
		{"IPv6 无端口", "[2001:db8::1]", "8096", "http://[2001:db8::1]:8096"},
		{"IPv6 已有端口", "[2001:db8::1]:8443", "8096", "http://[2001:db8::1]:8096"},
		{"普通域名", "media.example.com", "8096", "http://media.example.com:8096"},
		{"域名已有端口", "media.example.com:8443", "8096", "http://media.example.com:8096"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "http://example.test/", nil)
			r.Host = tc.host
			if got := PublicBase(r, tc.port); got != tc.want {
				t.Fatalf("PublicBase = %q，期望 %q", got, tc.want)
			}
		})
	}
}

func TestPublicBaseHandlesForwardedIPv6Host(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "http://example.test/", nil)
	r.Header.Set("X-Forwarded-Proto", "https")
	r.Header.Set("X-Forwarded-Host", "[2001:db8::1]")
	if got, want := PublicBase(r, "8096"), "https://[2001:db8::1]:8096"; got != want {
		t.Fatalf("PublicBase = %q，期望 %q", got, want)
	}
}
