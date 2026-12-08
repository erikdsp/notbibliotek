package http

import (
	"net/http"
	"strings"
)

func CSRFMiddleware(allowedOrigins string, next http.Handler) (http.Handler, error) {
	protection := http.NewCrossOriginProtection()

	for _, origin := range strings.Split(allowedOrigins, ",") {
		if err := protection.AddTrustedOrigin(strings.TrimSpace(origin)); err != nil {
			return nil, err
		}
	}
	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, "cross-origin request rejected", http.StatusForbidden)
	}))

	return protection.Handler(next), nil
}
