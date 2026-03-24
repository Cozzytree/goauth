package cors

import (
	"net/http"
	"strings"
)

type CORS struct {
	trustedOrigins []string
}

func NewCORS(trustedOrigins []string) *CORS {
	return &CORS{trustedOrigins: trustedOrigins}
}

func (c *CORS) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")

		if origin != "" && c.isOriginAllowed(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Max-Age", "3600")
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (c *CORS) isOriginAllowed(origin string) bool {
	for _, trusted := range c.trustedOrigins {
		trusted = strings.TrimSuffix(trusted, "/")
		origin = strings.TrimSuffix(origin, "/")

		if trusted == origin {
			return true
		}
		if trusted == "*" {
			return true
		}
	}
	return false
}
