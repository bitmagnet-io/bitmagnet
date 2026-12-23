package httpserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bitmagnet-io/bitmagnet/internal/importer"
	"github.com/bitmagnet-io/bitmagnet/internal/lazy"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type fakeImport struct {
	names   []string
	drained bool
	closed  bool
}

func (f *fakeImport) New(context.Context, importer.Info) importer.ActiveImport { return f }

func (f *fakeImport) Import(items ...importer.Item) error {
	for _, item := range items {
		f.names = append(f.names, item.Name)
	}

	return nil
}

func (f *fakeImport) Drain()       { f.drained = true }
func (f *fakeImport) Closed() bool { return f.closed }
func (*fakeImport) Err() error     { return nil }

func (f *fakeImport) Close() error {
	f.closed = f.drained

	return nil
}

func TestImport(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		body   string
		status int
		names  []string
	}{
		"no trailing newline": {`{"name":"a"}` + "\n" + `{"name":"b"}`, http.StatusOK, []string{"a", "b"}},
		"trailing blank line": {`{"name":"a"}` + "\n\n", http.StatusOK, []string{"a"}},
		"CRLF blank line": {
			`{"name":"a"}` + "\r\n\r\n" + `{"name":"b"}`,
			http.StatusOK,
			[]string{"a", "b"},
		},
		"invalid line": {`{"name":"a"}` + "\nnope\n", http.StatusBadRequest, []string{"a"}},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fake := &fakeImport{}
			g := gin.New()
			require.NoError(t, New(Params{
				Importer: lazy.New(func() (importer.Importer, error) { return fake, nil }),
				Logger:   zap.NewNop().Sugar(),
			}).Option.Apply(g))

			res := httptest.NewRecorder()
			g.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/import", strings.NewReader(test.body)))

			assert.Equal(t, test.status, res.Code, res.Body.String())
			assert.Equal(t, test.names, fake.names)
			assert.True(t, fake.closed, "import must be drained and closed")
		})
	}
}
