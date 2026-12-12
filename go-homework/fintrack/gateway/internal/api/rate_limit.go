package api

import (
	"net/http"
	"sync"
	"time"
)

func AuthRateLimit(next http.Handler) http.Handler {
	var mu sync.Mutex
	var count int
	window := time.Now()

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost ||
			(r.URL.Path != "/api/auth/login" &&
				r.URL.Path != "/api/auth/register") {
			next.ServeHTTP(w, r)
			return
		}

		mu.Lock()

		if time.Since(window) >= time.Minute {
			window = time.Now()
			count = 0
		}

		allowed := count < 30

		if allowed {
			count++
		}

		mu.Unlock()

		if !allowed {
			w.Header().Set("Retry-After", "60")
			writeError(w, http.StatusTooManyRequests, "too many requests")
			return
		}

		next.ServeHTTP(w, r)
	})
}
