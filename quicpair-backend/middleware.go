package main

import (
	"net"
	"net/http"
	"strings"
)

// cors wraps handlers with CORS support
func cors(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		
		// In strict local mode, validate origin
		if strictLocal != nil && strictLocal.IsEnabled() {
			if origin != "" && !isLocalOrigin(origin) {
				http.Error(w, "CORS: origin not allowed in strict local mode", http.StatusForbidden)
				return
			}
		}
		
		// Allow local origins or * if not strict
		if origin == "" || isLocalOrigin(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		} else if strictLocal == nil || !strictLocal.IsEnabled() {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}
		
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		
		h.ServeHTTP(w, r)
	})
}

// isLocalOrigin checks if an origin is local
func isLocalOrigin(origin string) bool {
	if origin == "" || origin == "file://" {
		return true
	}
	
	// Remove protocol
	origin = strings.TrimPrefix(origin, "http://")
	origin = strings.TrimPrefix(origin, "https://")
	
	// Check for localhost
	if strings.HasPrefix(origin, "localhost") ||
		strings.HasPrefix(origin, "127.0.0.1") ||
		strings.HasPrefix(origin, "[::1]") {
		return true
	}
	
	// Parse host from origin
	host, _, err := net.SplitHostPort(origin)
	if err != nil {
		host = origin // Might not have port
	}
	
	// Check if it's a local IP
	ip := net.ParseIP(host)
	if ip != nil {
		return isLocalIP(ip)
	}
	
	return false
}

// isLocalIP checks if an IP is local/private
func isLocalIP(ip net.IP) bool {
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() {
		return true
	}
	
	// Check Tailscale CGNAT range
	if ip4 := ip.To4(); ip4 != nil {
		if ip4[0] == 100 && ip4[1] >= 64 && ip4[1] <= 127 {
			return true
		}
	}
	
	return false
}