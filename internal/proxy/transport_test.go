package proxy

import (
	"strings"
	"testing"
	"time"
)

func TestExpandProxyTemplate(t *testing.T) {
	tpl := "http://user-{uid}:pass@127.0.0.1:8080"
	a := ExpandProxyTemplate(tpl, "acct-1")
	b := ExpandProxyTemplate(tpl, "acct-1")
	c := ExpandProxyTemplate(tpl, "acct-2")
	if a != b {
		t.Fatalf("expected deterministic expansion, got %q vs %q", a, b)
	}
	if a == c || strings.Contains(a, "{uid}") {
		t.Fatalf("expected distinct expanded values, got %q vs %q", a, c)
	}
}

func TestNormalizeAndValidateProxyURL(t *testing.T) {
	got := NormalizeProxyURL("1.2.3.4:8080:u:p")
	if got != "http://u:p@1.2.3.4:8080" {
		t.Fatalf("unexpected normalized proxy: %q", got)
	}
	if _, err := ValidateProxyURL("socks5h://127.0.0.1:1080"); err != nil {
		t.Fatalf("expected valid socks5h: %v", err)
	}
	if _, err := ValidateProxyURL("ftp://127.0.0.1:21"); err == nil {
		t.Fatalf("expected unsupported scheme error")
	}
	if _, err := ValidateProxyURL("socks5://127.0.0.1"); err == nil {
		t.Fatalf("expected missing port error")
	}
}

func TestNewAccountClientIsolated(t *testing.T) {
	c1, err := NewAccountClient("", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	c2, err := NewAccountClient("", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if c1.Transport == c2.Transport {
		t.Fatalf("two accounts must never share the same http.Transport")
	}
}
