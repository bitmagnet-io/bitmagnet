package torznab_test

import (
	"testing"

	"github.com/bitmagnet-io/bitmagnet/internal/torznab"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestError_XML(t *testing.T) {
	t.Parallel()

	body, err := torznab.Error{
		Code:        202,
		Description: "no such function (foo)",
	}.XML()
	require.NoError(t, err)

	// https://torznab.github.io/spec-1.3-draft/external/newznab/api.html#newznab-error-codes
	assert.Contains(t, string(body), `<error code="202" description="no such function (foo)"></error>`)
}
