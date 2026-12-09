package main

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/rs/zerolog"
)

func TestIsLoopbackOrIPv6DNS(t *testing.T) {
	cases := []struct {
		addr string
		want bool
	}{
		{"[::1]:53", true},
		{"127.0.0.1:53", true},
		{"localhost:53", true},
		{"[2001:4860:4860::8888]:53", true},
		{"192.168.1.1:53", false},
		{"1.1.1.1:53", false},
		{"8.8.8.8:53", false},
	}
	for _, tc := range cases {
		if got := isLoopbackOrIPv6DNS(tc.addr); got != tc.want {
			t.Errorf("isLoopbackOrIPv6DNS(%q) = %v, want %v", tc.addr, got, tc.want)
		}
	}
}

func TestDialBB10DNSReturnsPacketConnForUDP(t *testing.T) {
	pc1, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer pc1.Close()

	pc2, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer pc2.Close()

	dialer := &net.Dialer{Timeout: time.Second}
	fallbacks := []string{pc1.LocalAddr().String(), pc2.LocalAddr().String()}

	// Case 1: [::1]:53 returns a raw UDPConn implementing net.PacketConn and rotates fallbacks.
	fallbackDNSIdx.Store(0)
	seen := map[string]bool{}
	for i := 0; i < 2; i++ {
		conn, dErr := dialBB10DNS(context.Background(), dialer, "udp", "[::1]:53", fallbacks, zerolog.Nop())
		if dErr != nil {
			t.Fatalf("dialBB10DNS([::1]:53) failed: %v", dErr)
		}
		if _, ok := conn.(net.PacketConn); !ok {
			conn.Close()
			t.Fatalf("expected conn to implement net.PacketConn, got %T", conn)
		}
		seen[conn.RemoteAddr().String()] = true
		conn.Close()
	}
	if len(seen) != 2 {
		t.Fatalf("expected round-robin across both fallbacks, got %v", seen)
	}

	// Case 2: normal non-loopback IPv4 DNS target dials directly and implements net.PacketConn.
	conn, err := dialBB10DNS(context.Background(), dialer, "udp", "192.0.2.1:53", fallbacks, zerolog.Nop())
	if err != nil {
		t.Fatalf("dialBB10DNS(direct) failed: %v", err)
	}
	defer conn.Close()
	if _, ok := conn.(net.PacketConn); !ok {
		t.Fatalf("expected direct UDP conn to implement net.PacketConn, got %T", conn)
	}
	if got := conn.RemoteAddr().String(); got != "192.0.2.1:53" {
		t.Fatalf("RemoteAddr = %q, want %q", got, "192.0.2.1:53")
	}
}
