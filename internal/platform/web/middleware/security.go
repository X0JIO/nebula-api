package middleware

import (
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type SecurityConfig struct {
	AllowedOrigins []string
	TrustedProxies []string
	AuthLimit      int
	PublicLimit    int
	Window         time.Duration
	MaxBodyBytes   int64
}

type rateEntry struct {
	count int
	reset time.Time
}

type Security struct {
	config         SecurityConfig
	mu             sync.Mutex
	rates          map[string]rateEntry
	now            func() time.Time
	trustedProxies []*net.IPNet
}

func NewSecurity(config SecurityConfig) *Security {
	if config.AuthLimit <= 0 {
		config.AuthLimit = 10
	}
	if config.PublicLimit <= 0 {
		config.PublicLimit = 120
	}
	if config.Window <= 0 {
		config.Window = time.Minute
	}
	if config.MaxBodyBytes <= 0 {
		config.MaxBodyBytes = 1 << 20
	}
	security := &Security{config: config, rates: map[string]rateEntry{}, now: time.Now}
	for _, raw := range config.TrustedProxies {
		_, network, err := net.ParseCIDR(strings.TrimSpace(raw))
		if err == nil {
			security.trustedProxies = append(security.trustedProxies, network)
		}
	}
	return security
}

func (s *Security) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.setHeaders(w)
		if !s.applyCORS(w, r) {
			return
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, s.config.MaxBodyBytes)
		}
		if limit := s.limitFor(r); limit > 0 && !s.allow(s.clientIP(r)+"|"+r.URL.Path, limit) {
			w.Header().Set("Retry-After", "60")
			http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Security) setHeaders(w http.ResponseWriter) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' https://unpkg.com; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'")
}

func (s *Security) applyCORS(w http.ResponseWriter, r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	parsedOrigin, _ := url.Parse(origin)
	if parsedOrigin.Host == r.Host {
		return true
	}
	for _, candidate := range s.config.AllowedOrigins {
		if strings.TrimSpace(candidate) == origin {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Add("Vary", "Origin")
			return true
		}
	}
	http.Error(w, "origin not allowed", http.StatusForbidden)
	return false
}

func (s *Security) limitFor(r *http.Request) int {
	if r.Method == http.MethodPost && (r.URL.Path == "/api/v1/auth/login" || r.URL.Path == "/api/v1/auth/register") {
		return s.config.AuthLimit
	}
	if strings.HasPrefix(r.URL.Path, "/api/v1/subscription/") || strings.HasPrefix(r.URL.Path, "/api/v1/billing/webhooks/") {
		return s.config.PublicLimit
	}
	return 0
}

func (s *Security) allow(key string, limit int) bool {
	now := s.now()
	s.mu.Lock()
	defer s.mu.Unlock()
	entry := s.rates[key]
	if entry.reset.IsZero() || !now.Before(entry.reset) {
		entry = rateEntry{reset: now.Add(s.config.Window)}
	}
	if entry.count >= limit {
		s.rates[key] = entry
		return false
	}
	entry.count++
	s.rates[key] = entry
	return true
}

func (s *Security) clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		peer := net.ParseIP(host)
		for _, network := range s.trustedProxies {
			if peer != nil && network.Contains(peer) {
				forwarded := strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-For"), ",")[0])
				if net.ParseIP(forwarded) != nil {
					return forwarded
				}
			}
		}
		return host
	}
	return r.RemoteAddr
}
