package httpserver

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rs/cors"
)

// rejectCrossOriginWrites stops other websites from changing data through the visitor's browser. The CORS headers
// don't: they only hide the response, and form posts are sent without asking first.
func rejectCrossOriginWrites(allowedOrigins []string) gin.HandlerFunc {
	allowed := cors.New(cors.Options{AllowedOrigins: allowedOrigins})

	return func(ctx *gin.Context) {
		// cors.New takes an empty list as "allow all"
		if isCrossOriginWrite(ctx.Request) &&
			(len(allowedOrigins) == 0 || !allowed.OriginAllowed(ctx.Request)) {
			ctx.String(http.StatusForbidden, "origin not in http_server.cors.allowed_origins\n")
			ctx.Abort()
		}
	}
}

func isCrossOriginWrite(r *http.Request) bool {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return false
	}

	switch r.Header.Get("Sec-Fetch-Site") {
	case "same-origin", "none":
		return false
	case "":
		// Browsers only send Sec-Fetch-Site to https and localhost. Without an Origin it's not a browser.
		origin := r.Header.Get("Origin")
		if origin == "" {
			return false
		}

		u, err := url.Parse(origin)

		return err != nil || !strings.EqualFold(u.Host, r.Host)
	default:
		return true
	}
}
