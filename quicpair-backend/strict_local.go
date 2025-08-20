package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// StrictLocalMode manages network isolation for privacy
type StrictLocalMode struct {
	mu       sync.RWMutex
	enabled  bool
	resolver *net.Resolver
}

// NewStrictLocalMode creates a new StrictLocalMode instance
func NewStrictLocalMode(enabled bool) *StrictLocalMode {
	return &StrictLocalMode{
		enabled: enabled,
		resolver: &net.Resolver{
			PreferGo: true,
			Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
				// Block all DNS resolution when strict mode is enabled
				if enabled {
					return nil, fmt.Errorf("DNS resolution blocked by Strict Local Mode")
				}
				d := net.Dialer{
					Timeout: time.Second * 5,
				}
				return d.DialContext(ctx, network, address)
			},
		},
	}
}

// IsEnabled returns whether strict local mode is enabled
func (s *StrictLocalMode) IsEnabled() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.enabled
}

// SetEnabled enables or disables strict local mode
func (s *StrictLocalMode) SetEnabled(enabled bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.enabled = enabled
}

// IsLocalAddress checks if an address is local (LAN/Tailscale)
func (s *StrictLocalMode) IsLocalAddress(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		// Might be just a host without port
		host = addr
	}

	// Check for localhost
	if host == "localhost" || host == "127.0.0.1" || host == "::1" {
		return true
	}

	// Parse IP
	ip := net.ParseIP(host)
	if ip == nil {
		// Not a valid IP, could be a hostname
		// In strict mode, we don't resolve it
		return false
	}

	// Check for private IP ranges
	privateRanges := []string{
		"10.0.0.0/8",     // Class A private
		"172.16.0.0/12",  // Class B private
		"192.168.0.0/16", // Class C private
		"100.64.0.0/10",  // Tailscale CGNAT range
		"fd00::/8",       // IPv6 ULA
		"fe80::/10",      // IPv6 link-local
	}

	for _, cidr := range privateRanges {
		_, network, err := net.ParseCIDR(cidr)
		if err != nil {
			continue
		}
		if network.Contains(ip) {
			return true
		}
	}

	return false
}

// WrapDialer wraps a net.Dialer to enforce strict local mode
func (s *StrictLocalMode) WrapDialer(dialer *net.Dialer) *net.Dialer {
	if dialer == nil {
		dialer = &net.Dialer{}
	}

	originalDial := dialer.DialContext
	dialer.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		if s.IsEnabled() && !s.IsLocalAddress(address) {
			return nil, fmt.Errorf("connection to %s blocked by Strict Local Mode", address)
		}
		if originalDial != nil {
			return originalDial(ctx, network, address)
		}
		return dialer.DialContext(ctx, network, address)
	}

	return dialer
}

// WrapHTTPClient wraps an http.Client to enforce strict local mode
func (s *StrictLocalMode) WrapHTTPClient(client *http.Client) *http.Client {
	if client == nil {
		client = &http.Client{}
	}

	transport := client.Transport
	if transport == nil {
		transport = http.DefaultTransport.(*http.Transport).Clone()
	}

	if t, ok := transport.(*http.Transport); ok {
		// Wrap the dialer
		if t.DialContext == nil {
			dialer := &net.Dialer{
				Timeout:   30 * time.Second,
				KeepAlive: 30 * time.Second,
			}
			t.DialContext = s.WrapDialer(dialer).DialContext
		} else {
			originalDial := t.DialContext
			t.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
				if s.IsEnabled() && !s.IsLocalAddress(address) {
					return nil, fmt.Errorf("connection to %s blocked by Strict Local Mode", address)
				}
				return originalDial(ctx, network, address)
			}
		}
		client.Transport = t
	}

	return client
}

// Middleware returns an HTTP middleware that enforces strict local mode
func (s *StrictLocalMode) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.IsEnabled() {
			// Check if request is from local network
			remoteAddr := r.RemoteAddr
			if !s.IsLocalAddress(remoteAddr) {
				http.Error(w, "Access denied: Strict Local Mode enabled", http.StatusForbidden)
				return
			}

			// Check X-Forwarded-For header
			xff := r.Header.Get("X-Forwarded-For")
			if xff != "" {
				ips := strings.Split(xff, ",")
				for _, ip := range ips {
					ip = strings.TrimSpace(ip)
					if !s.IsLocalAddress(ip) {
						http.Error(w, "Access denied: Strict Local Mode enabled", http.StatusForbidden)
						return
					}
				}
			}
		}

		next.ServeHTTP(w, r)
	})
}

// BlockExternalDNS returns a custom resolver that blocks external DNS
func (s *StrictLocalMode) BlockExternalDNS() *net.Resolver {
	return s.resolver
}