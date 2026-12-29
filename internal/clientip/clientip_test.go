package clientip

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestResolve(t *testing.T) {
	const peer = "192.0.2.10"
	const client = "198.51.100.8"
	const other = "203.0.113.1"
	const forwarded = "X-Forwarded-For"
	for _, tc := range []struct {
		name, remote, header string
		values               []string
		want                 string
	}{
		{"untrusted", client + ":8000", forwarded, []string{other}, client},
		{"no header", peer, forwarded, nil, peer},
		{"single proxy", peer + ":443", forwarded, []string{other + ", " + client}, client},
		{"multiple headers", "[2001:db8::1]:443", forwarded, []string{other + ", " + client, peer}, client},
		{"all trusted", peer, forwarded, []string{"2001:db8::1"}, peer},
		{"invalid hop", peer, forwarded, []string{other + ", bad, " + peer}, peer},
		{"empty hop", peer, forwarded, []string{other + ","}, peer},
		{"mapped peer and client", "[::ffff:192.0.2.10]:443", forwarded, []string{"::ffff:" + client}, client},
		{"mapped subnet", "192.0.2.33", forwarded, []string{client}, client},
		{"bad peer", "unknown", forwarded, []string{client}, ""},
		{"single address", peer, "x-real-ip", []string{" " + client + " "}, client},
		{"duplicate header", peer, "X-Real-IP", []string{other, client}, peer},
		{"multiple addresses", peer, "Client-IP", []string{other + ", " + client}, peer},
		{"ipv6 only", peer, "CF-Connecting-IPv6", []string{client}, peer},
		{"ipv6", peer, "CF-Connecting-IPv6", []string{"2001:db8:1::1"}, "2001:db8:1::1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := New([]string{peer, " 2001:db8::/64 ", "::ffff:192.0.2.32/124"}, tc.header)
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = tc.remote
			for _, value := range tc.values {
				req.Header.Add(tc.header, value)
			}
			if got := r.Resolve(req); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestInvalidProxySettings(t *testing.T) {
	for _, proxy := range []string{"proxy.example", "192.0.2.1/33", "fe80::1%eth0", "::ffff:192.0.2.1/95"} {
		if _, err := New([]string{"127.0.0.1", proxy}, "X-Forwarded-For"); err == nil {
			t.Errorf("accepted invalid proxy %q", proxy)
		}
	}
	if _, err := New(nil, "Unknown-Header"); err == nil {
		t.Error("accepted unknown proxy header")
	}
}
