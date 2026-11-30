//go:build parity

package spec

import (
	"testing"

	formatspec "github.com/neokapi/neokapi/core/format/spec"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOkapiParams(t *testing.T) {
	s := &Spec{Format: "okf_markdown", Config: []formatspec.ConfigKey{
		{Key: "translate_image_alt", OkapiParam: "translateImageAltText"},
		{Key: "subfilter", OkapiParam: "htmlSubfilter"},
		{Key: "native_only"},
	}}

	t.Run("renames_declared_keys", func(t *testing.T) {
		in := map[string]any{"translate_image_alt": false, "subfilter": "okf_html", "native_only": true}
		out, err := OkapiParams(s, in)
		require.NoError(t, err)
		assert.Equal(t, map[string]any{
			"translateImageAltText": false,
			"htmlSubfilter":         "okf_html",
			"native_only":           true,
		}, out)
		assert.Contains(t, in, "translate_image_alt", "input is not mutated")
	})

	t.Run("empty_config_is_empty", func(t *testing.T) {
		out, err := OkapiParams(s, nil)
		require.NoError(t, err)
		assert.Empty(t, out)
	})

	t.Run("undeclared_key_errors", func(t *testing.T) {
		_, err := OkapiParams(s, map[string]any{"translateImageAltText": false})
		require.Error(t, err)
		assert.Contains(t, err.Error(), `"translateImageAltText" is not declared`)
	})
}
