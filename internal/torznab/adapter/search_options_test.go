package adapter

import (
	"testing"

	"github.com/bitmagnet-io/bitmagnet/internal/model"
	"github.com/bitmagnet-io/bitmagnet/internal/torznab"
	"github.com/stretchr/testify/assert"
)

func TestIDSearchContentType(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		function string
		expected model.ContentType
	}{
		{torznab.FunctionMovie, model.ContentTypeMovie},
		{torznab.FunctionTV, model.ContentTypeTvShow},
		// a general search does not say whether the ID is for a movie or a TV show:
		{torznab.FunctionSearch, ""},
	} {
		t.Run(tc.function, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.expected, idSearchContentType(tc.function))
		})
	}
}
