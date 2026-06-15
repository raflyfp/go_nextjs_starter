package middleware

import "net/http"

// SecurityHeaders sets standard HTTP security headers to protect the application.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Prevent Clickjacking
		w.Header().Set("X-Frame-Options", "DENY")
		
		// Prevent MIME-sniffing
		w.Header().Set("X-Content-Type-Options", "nosniff")
		
		// Enable XSS filter in older browsers
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		
		// Referrer Policy
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		
		// Content Security Policy (Basic default fallback)
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none';")

		next.ServeHTTP(w, r)
	})
}
