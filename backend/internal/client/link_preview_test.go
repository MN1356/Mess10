package client

import (
	"net"
	"net/url"
	"testing"
)

func TestParseHTMLMeta(t *testing.T) {
	base, err := url.Parse("https://example.com/posts/123")
	if err != nil {
		t.Fatalf("url.Parse: %v", err)
	}

	rawHTML := []byte(`<!doctype html>
<html>
<head>
  <title>Fallback Page Title</title>
  <meta content="Hello &amp; Welcome to   Example!" property="og:title">
  <meta name='twitter:description' content='Short   summary &quot;quoted&quot; here'>
  <meta property="og:image" content="/assets/cover.jpg?w=600&amp;q=80">
</head>
<body></body>
</html>`)

	title, desc, img := parseHTMLMeta(rawHTML, base)
	if title != "Hello & Welcome to Example!" {
		t.Fatalf("unexpected title: %q", title)
	}
	if desc != `Short summary "quoted" here` {
		t.Fatalf("unexpected desc: %q", desc)
	}
	if img != "https://example.com/assets/cover.jpg?w=600&q=80" {
		t.Fatalf("unexpected imageURL: %q", img)
	}
}

func TestParseHTMLMetaFallbacks(t *testing.T) {
	base, _ := url.Parse("https://sub.example.org/item")
	rawHTML := []byte(`<html><head>
  <title>Fallback   Title &mdash; Site</title>
  <meta name="description" content="Standard meta description">
  <meta name="twitter:image" content="javascript:alert(1)">
</head></html>`)

	title, desc, img := parseHTMLMeta(rawHTML, base)
	if title != "Fallback Title — Site" {
		t.Fatalf("unexpected title fallback: %q", title)
	}
	if desc != "Standard meta description" {
		t.Fatalf("unexpected desc fallback: %q", desc)
	}
	if img != "" {
		t.Fatalf("expected non-http image to be rejected, got %q", img)
	}
}

func TestIsBlockedPreviewIP(t *testing.T) {
	cases := []struct {
		ip      string
		blocked bool
	}{
		{"127.0.0.1", true},
		{"10.0.0.1", true},
		{"172.16.5.4", true},
		{"192.168.1.100", true},
		{"169.254.169.254", true},
		{"0.0.0.0", true},
		{"::1", true},
		{"fe80::1", true},
		{"fc00::1", true},
		{"::ffff:127.0.0.1", true},
		{"100.64.0.1", true},
		{"100.127.255.254", true},
		{"93.184.216.34", false},
		{"8.8.8.8", false},
		{"2606:4700:4700::1111", false},
	}

	for _, tc := range cases {
		ip := net.ParseIP(tc.ip)
		if got := isBlockedPreviewIP(ip); got != tc.blocked {
			t.Errorf("isBlockedPreviewIP(%s) = %v, want %v", tc.ip, got, tc.blocked)
		}
	}
}
