package main

import (
	"context"
	"net"
	"strings"
	"sync/atomic"
	"time"

	"github.com/rs/zerolog"
)

var (
	defaultFallbackDNS = []string{"1.1.1.1:53", "8.8.8.8:53", "9.9.9.9:53"}
	fallbackDNSIdx     atomic.Uint32
)

// installBB10DNSFallback replaces net.DefaultResolver with a pure-Go resolver that
// skips broken BB10 loopback/IPv6 nameservers (e.g. [::1]:53 on 4G/LTE) and returns
// raw *net.UDPConn / *net.TCPConn so Go's DNS client preserves PacketConn UDP framing.
func installBB10DNSFallback(logger zerolog.Logger) {
	dialer := &net.Dialer{Timeout: 3 * time.Second}
	net.DefaultResolver = &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			return dialBB10DNS(ctx, dialer, network, address, defaultFallbackDNS, logger)
		},
	}
}

func isLoopbackOrIPv6DNS(addr string) bool {
	host, _, err := net.SplitHostPort(strings.TrimSpace(addr))
	if err != nil {
		host = strings.TrimSpace(addr)
	}
	host = strings.Trim(host, "[]")
	if host == "" || strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	return ip.IsLoopback() || ip.To4() == nil
}

func ipv4Network(network string) string {
	if strings.HasPrefix(strings.ToLower(network), "tcp") {
		return "tcp4"
	}
	return "udp4"
}

func dialBB10DNS(
	ctx context.Context,
	dialer *net.Dialer,
	network string,
	address string,
	fallbacks []string,
	logger zerolog.Logger,
) (net.Conn, error) {
	var candidates []string
	loopbackOrV6 := isLoopbackOrIPv6DNS(address)
	if !loopbackOrV6 {
		candidates = append(candidates, address)
	}
	if n := len(fallbacks); n > 0 {
		start := int(fallbackDNSIdx.Add(1)-1) % n
		for i := 0; i < n; i++ {
			fb := fallbacks[(start+i)%n]
			if fb != address {
				candidates = append(candidates, fb)
			}
		}
	}

	var firstErr error
	for i, target := range candidates {
		netw := network
		if loopbackOrV6 || i > 0 {
			netw = ipv4Network(network)
		}
		conn, err := dialer.DialContext(ctx, netw, target)
		if err == nil {
			return conn, nil
		}
		if firstErr == nil {
			firstErr = err
		}
		logger.Debug().Err(err).Str("dns", target).Msg("DNS dial failed, trying fallback")
	}
	return nil, firstErr
}
