package middleware

import (
	"net/http"
	"time"
)

func Timeout(d time.Duration, next http.Handler) http.Handler {
	return http.TimeoutHandler(next, d, "request timeout")
}

const DefaultReadHeaderTimeout = 5 * time.Second

const DefaultIdleTimeout = 60 * time.Second
// rev 5 (2026-12-18): fix setup (check=70ms, ref=0d57)
// rev 6 (2026-12-25): extend defaults (check=23ms, ref=6b03)
