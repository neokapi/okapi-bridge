//go:build parity

package formats

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCsvBridgeConfig pins the neokapi→Okapi csv config translation.
// The translator emits one `fprmContent` Okapi ParametersString blob;
// these assertions verify each spec key lands as the right field line.
func TestCsvBridgeConfig(t *testing.T) {
	t.Run("defaults_with_no_overrides", func(t *testing.T) {
		out, err := csvBridgeConfig(map[string]any{})
		require.NoError(t, err)
		fprm := requireFprm(t, out)
		// neokapi-canonical CSV defaults.
		assert.Contains(t, fprm, "#v1\n")
		assert.Contains(t, fprm, "fieldDelimiter=,\n")
		assert.Contains(t, fprm, "textQualifier=\"\n")
		assert.Contains(t, fprm, "columnNamesLineNum.i=1\n")
		assert.Contains(t, fprm, "valuesStartLineNum.i=2\n")
		assert.Contains(t, fprm, "sendHeaderMode.i=0\n")
		assert.Contains(t, fprm, "sendColumnsMode.i=2\n") // SEND_COLUMNS_ALL
		assert.Contains(t, fprm, "trimMode.i=0\n")
		assert.Contains(t, fprm, "targetColumns=\n")
		assert.Contains(t, fprm, "parametersClass=net.sf.okapi.filters.table.csv.Parameters\n")
	})

	t.Run("separator_to_fieldDelimiter", func(t *testing.T) {
		out, err := csvBridgeConfig(map[string]any{"separator": "\t"})
		require.NoError(t, err)
		assert.Contains(t, requireFprm(t, out), "fieldDelimiter=\t\n")
	})

	t.Run("text_qualifier_verbatim", func(t *testing.T) {
		out, err := csvBridgeConfig(map[string]any{"text_qualifier": "'"})
		require.NoError(t, err)
		assert.Contains(t, requireFprm(t, out), "textQualifier='\n")
	})

	t.Run("has_header_true", func(t *testing.T) {
		out, err := csvBridgeConfig(map[string]any{"has_header": true})
		require.NoError(t, err)
		fprm := requireFprm(t, out)
		assert.Contains(t, fprm, "columnNamesLineNum.i=1\n")
		assert.Contains(t, fprm, "valuesStartLineNum.i=2\n")
		assert.Contains(t, fprm, "sendHeaderMode.i=0\n")
	})

	t.Run("has_header_false", func(t *testing.T) {
		out, err := csvBridgeConfig(map[string]any{"has_header": false})
		require.NoError(t, err)
		fprm := requireFprm(t, out)
		assert.Contains(t, fprm, "columnNamesLineNum.i=0\n")
		assert.Contains(t, fprm, "valuesStartLineNum.i=1\n")
	})

	t.Run("column_names_row_and_valuesStartRow", func(t *testing.T) {
		out, err := csvBridgeConfig(map[string]any{"column_names_row": 2, "values_start_row": 4})
		require.NoError(t, err)
		fprm := requireFprm(t, out)
		assert.Contains(t, fprm, "columnNamesLineNum.i=2\n")
		assert.Contains(t, fprm, "valuesStartLineNum.i=4\n")
	})

	t.Run("translatable_columns_zero_based_to_one_based_listed", func(t *testing.T) {
		out, err := csvBridgeConfig(map[string]any{"translatable_columns": []any{0, 2}})
		require.NoError(t, err)
		fprm := requireFprm(t, out)
		assert.Contains(t, fprm, "sourceColumns=1,3\n")
		assert.Contains(t, fprm, "sendColumnsMode.i=1\n") // SEND_COLUMNS_LISTED
	})

	t.Run("key_columns_to_sourceIdColumns", func(t *testing.T) {
		out, err := csvBridgeConfig(map[string]any{"key_columns": []any{0, 1}})
		require.NoError(t, err)
		assert.Contains(t, requireFprm(t, out), "sourceIdColumns=1,2\n")
	})

	t.Run("comment_columns_one_based", func(t *testing.T) {
		out, err := csvBridgeConfig(map[string]any{"comment_columns": []any{1}})
		require.NoError(t, err)
		assert.Contains(t, requireFprm(t, out), "commentColumns=2\n")
	})

	t.Run("trim_values_true", func(t *testing.T) {
		out, err := csvBridgeConfig(map[string]any{"trim_values": true})
		require.NoError(t, err)
		fprm := requireFprm(t, out)
		assert.Contains(t, fprm, "trimMode.i=2\n")
		assert.Contains(t, fprm, "trimLeading.b=true\n")
		assert.Contains(t, fprm, "trimTrailing.b=true\n")
	})

	t.Run("unknown_key_errors", func(t *testing.T) {
		_, err := csvBridgeConfig(map[string]any{"bogus": true})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "unknown spec key")
	})

	t.Run("wrong_type_errors", func(t *testing.T) {
		_, err := csvBridgeConfig(map[string]any{"has_header": "yes"})
		require.Error(t, err)
	})
}

// TestXmlstreamBridgeConfig pins the neokapi→Okapi xmlstream config
// translation: shorthand snake_case keys expand into the long-form
// Okapi YAML keys (elements / attributes / exclude_by_default /
// preserve_whitespace) that the bridge's YAML deep-merge applies.
func TestXmlstreamBridgeConfig(t *testing.T) {
	t.Run("translatable_elements_to_include_with_exclude_by_default", func(t *testing.T) {
		out, err := xmlstreamBridgeConfig(map[string]any{
			"translatable_elements": []any{"title", "description"},
		})
		require.NoError(t, err)
		assert.Equal(t, true, out["exclude_by_default"],
			"translatable_elements is an opt-in whitelist → exclude_by_default")
		elements, ok := out["elements"].(map[string]any)
		require.True(t, ok, "elements map present")
		assert.Equal(t, ruleTypes("INCLUDE"), elements["title"])
		assert.Equal(t, ruleTypes("INCLUDE"), elements["description"])
	})

	t.Run("exclude_by_default_passes_through", func(t *testing.T) {
		out, err := xmlstreamBridgeConfig(map[string]any{"exclude_by_default": true})
		require.NoError(t, err)
		assert.Equal(t, true, out["exclude_by_default"])
	})

	t.Run("exclude_by_default_false_is_emitted", func(t *testing.T) {
		out, err := xmlstreamBridgeConfig(map[string]any{"exclude_by_default": false})
		require.NoError(t, err)
		v, ok := out["exclude_by_default"]
		require.True(t, ok, "explicit false must be emitted")
		assert.Equal(t, false, v)
	})

	t.Run("explicit_exclude_by_default_wins_over_translatable_elements_implication", func(t *testing.T) {
		out, err := xmlstreamBridgeConfig(map[string]any{
			"translatable_elements": []any{"title"},
			"exclude_by_default":    false,
		})
		require.NoError(t, err)
		assert.Equal(t, false, out["exclude_by_default"],
			"an explicit exclude_by_default must override the translatable_elements implication")
	})

	t.Run("preserve_whitespace_passes_through", func(t *testing.T) {
		out, err := xmlstreamBridgeConfig(map[string]any{"preserve_whitespace": true})
		require.NoError(t, err)
		assert.Equal(t, true, out["preserve_whitespace"])
	})

	t.Run("parser_preserve_whitespace_subkey", func(t *testing.T) {
		out, err := xmlstreamBridgeConfig(map[string]any{
			"parser": map[string]any{"preserve_whitespace": true, "assume_wellformed": true},
		})
		require.NoError(t, err)
		assert.Equal(t, true, out["preserve_whitespace"])
		// assume_wellformed is intentionally dropped.
		_, hasAssume := out["assume_wellformed"]
		assert.False(t, hasAssume)
	})

	t.Run("element_shorthands_map_to_rule_types", func(t *testing.T) {
		out, err := xmlstreamBridgeConfig(map[string]any{
			"inline_elements":              []any{"b"},
			"excluded_elements":            []any{"pre"},
			"preserve_whitespace_elements": []any{"code"},
			"group_elements":               []any{"ul"},
		})
		require.NoError(t, err)
		elements, ok := out["elements"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, ruleTypes("INLINE"), elements["b"])
		assert.Equal(t, ruleTypes("EXCLUDE"), elements["pre"])
		assert.Equal(t, ruleTypes("PRESERVE_WHITESPACE"), elements["code"])
		assert.Equal(t, ruleTypes("GROUP"), elements["ul"])
		// exclude_by_default is NOT implied by these shorthands.
		_, hasExclude := out["exclude_by_default"]
		assert.False(t, hasExclude)
	})

	t.Run("translatable_attributes_to_attribute_trans", func(t *testing.T) {
		out, err := xmlstreamBridgeConfig(map[string]any{
			"translatable_attributes": []any{"title", "alt"},
		})
		require.NoError(t, err)
		attrs, ok := out["attributes"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, ruleTypes("ATTRIBUTE_TRANS"), attrs["title"])
		assert.Equal(t, ruleTypes("ATTRIBUTE_TRANS"), attrs["alt"])
	})

	t.Run("explicit_elements_and_attributes_rename_rule_keys", func(t *testing.T) {
		out, err := xmlstreamBridgeConfig(map[string]any{
			"elements": map[string]any{"item": map[string]any{
				"rule_types":    []any{"INCLUDE"},
				"conditions":    []any{"translate", "EQUALS", "y"},
				"id_attributes": []any{"id"},
			}},
			"attributes": map[string]any{"name": map[string]any{
				"rule_types":          []any{"ATTRIBUTE_ID"},
				"only_these_elements": []any{"string"},
			}},
		})
		require.NoError(t, err)
		elements, ok := out["elements"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, map[string]any{
			"ruleTypes":    []any{"INCLUDE"},
			"conditions":   []any{"translate", "EQUALS", "y"},
			"idAttributes": []any{"id"},
		}, elements["item"])
		attrs, ok := out["attributes"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, map[string]any{
			"ruleTypes":         []any{"ATTRIBUTE_ID"},
			"onlyTheseElements": []any{"string"},
		}, attrs["name"])
	})

	t.Run("id_attributes_to_attribute_id", func(t *testing.T) {
		out, err := xmlstreamBridgeConfig(map[string]any{"id_attributes": []any{"name"}})
		require.NoError(t, err)
		attrs, ok := out["attributes"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, ruleTypes("ATTRIBUTE_ID"), attrs["name"])
	})

	t.Run("unknown_key_errors", func(t *testing.T) {
		_, err := xmlstreamBridgeConfig(map[string]any{"bogus": true})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "unknown spec key")
	})

	t.Run("wrong_type_errors", func(t *testing.T) {
		_, err := xmlstreamBridgeConfig(map[string]any{"preserve_whitespace": "yes"})
		require.Error(t, err)
	})
}

// TestRegexBridgeConfig pins the neokapi→Okapi okf_regex config
// translation: the rule list is serialised to the reserved
// `regexRulesJson` parameter, the escape discriminator folds into the
// two bridge booleans, and regexOptions is forced to 0 (RE2-equivalent,
// no global DOTALL/MULTILINE).
func requireFprm(t *testing.T, out map[string]any) string {
	t.Helper()
	require.Len(t, out, 1, "csvBridgeConfig emits exactly one key")
	v, ok := out["fprmContent"]
	require.True(t, ok, "fprmContent key present")
	s, ok := v.(string)
	require.True(t, ok, "fprmContent is a string")
	require.True(t, strings.HasPrefix(s, "#v1\n"), "fprm starts with #v1 header")
	return s
}

// ruleTypes builds the {ruleTypes:[t]} rule object the xmlstream
// translator emits for a shorthand element/attribute rule.
func ruleTypes(t string) map[string]any {
	return map[string]any{"ruleTypes": []any{t}}
}
