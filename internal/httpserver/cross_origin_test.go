package httpserver

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestRejectCrossOriginWrites(t *testing.T) {
	t.Parallel()

	defaults := NewDefaultConfig().Cors.AllowedOrigins

	tests := []struct {
		name    string
		allowed []string
		method  string
		origin  string
		site    string
		want    int
	}{
		{"no browser", defaults, http.MethodPost, "", "", http.StatusOK},
		{"web UI over http", defaults, http.MethodPost, "http://bitmagnet.lan:3333", "", http.StatusOK},
		{
			"web UI behind https proxy",
			defaults,
			http.MethodPost,
			"https://a.example",
			"same-origin",
			http.StatusOK,
		},
		{"web UI dev server", defaults, http.MethodPost, "http://localhost:4200", "same-site", http.StatusOK},
		{"other website", defaults, http.MethodPost, "https://evil.example", "", http.StatusForbidden},
		{
			"other website, https",
			defaults,
			http.MethodPost,
			"https://evil.example",
			"cross-site",
			http.StatusForbidden,
		},
		{
			"other port",
			defaults,
			http.MethodPost,
			"http://bitmagnet.lan:8080",
			"same-site",
			http.StatusForbidden,
		},
		{"sandboxed frame", defaults, http.MethodPost, "null", "", http.StatusForbidden},
		{"read", defaults, http.MethodGet, "https://evil.example", "cross-site", http.StatusOK},
		{
			"listed",
			[]string{"https://a.example"},
			http.MethodPost,
			"https://a.example",
			"cross-site",
			http.StatusOK,
		},
		{
			"not listed",
			[]string{"https://a.example"},
			http.MethodPost,
			"https://b.example",
			"",
			http.StatusForbidden,
		},
		{"empty list", nil, http.MethodPost, "https://evil.example", "cross-site", http.StatusForbidden},
		{"all allowed", []string{"*"}, http.MethodPost, "https://evil.example", "cross-site", http.StatusOK},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			g := gin.New()
			g.Use(rejectCrossOriginWrites(test.allowed))
			g.Any("/import", func(ctx *gin.Context) { ctx.Status(http.StatusOK) })

			req := httptest.NewRequest(test.method, "http://bitmagnet.lan:3333/import", nil)
			if test.origin != "" {
				req.Header.Set("Origin", test.origin)
			}

			if test.site != "" {
				req.Header.Set("Sec-Fetch-Site", test.site)
			}

			res := httptest.NewRecorder()
			g.ServeHTTP(res, req)

			assert.Equal(t, test.want, res.Code)
		})
	}
}
