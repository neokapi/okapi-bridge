//go:build parity

package formats

import (
	"fmt"
	"maps"
)

// xmlstreamBridgeConfig translates a neokapi-keyed xmlstream spec config
// map into the YAML-config key shape the okapi-bridge daemon's
// XmlStreamFilter (okf_xmlstream) expects.
//
// The upstream XmlStreamFilter is configured by a single YAML document
// (an Okapi TaggedFilterConfiguration). The bridge's ParameterApplier
// recognises this — when any incoming value is a complex object/array
// it deep-merges the whole param set into the filter's existing YAML
// config (params.toString() → merge → params.fromString()), keying by
// the Okapi YAML names (`elements`, `attributes`, `exclude_by_default`,
// `preserve_whitespace`). Scalar booleans (`preserve_whitespace`,
// `exclude_by_default`) are applied through the per-key path, which for
// markup params delegates to TaggedFilterConfiguration.setBooleanParameter
// (a live config-property write) — so they take effect either way.
//
// neokapi exposes ergonomic shorthands (snake_case top-level lists /
// booleans) that the upstream filter does not recognise, and spells the
// keys inside a rule in snake_case where Okapi uses camelCase. This
// translator expands each shorthand into the long-form Okapi YAML the
// bridge merges:
//
//	translatable_elements: [a,b]   → exclude_by_default: true +
//	                                 elements: {a:{ruleTypes:[INCLUDE]}, …}
//	inline_elements: [a,b]         → elements: {a:{ruleTypes:[INLINE]}, …}
//	excluded_elements: [a,b]       → elements: {a:{ruleTypes:[EXCLUDE]}, …}
//	preserve_whitespace_elements:  → elements: {a:{ruleTypes:[PRESERVE_WHITESPACE]}}
//	group_elements: [a,b]          → elements: {a:{ruleTypes:[GROUP]}, …}
//	translatable_attributes: [a,b] → attributes: {a:{ruleTypes:[ATTRIBUTE_TRANS]}, …}
//	id_attributes: [a,b]           → attributes: {a:{ruleTypes:[ATTRIBUTE_ID]}, …}
//	exclude_by_default: bool       → exclude_by_default: bool
//	preserve_whitespace: bool      → preserve_whitespace: bool
//	parser: {preserve_whitespace}  → preserve_whitespace: bool
//	elements / attributes (maps)   → merged with each rule's keys renamed to
//	                                 the Okapi YAML names (rule_types →
//	                                 ruleTypes, id_attributes → idAttributes,
//	                                 translatable_attributes →
//	                                 translatableAttributes, all_elements_except
//	                                 → allElementsExcept, only_these_elements
//	                                 → onlyTheseElements)
//
// All element-shorthand expansions accumulate into ONE `elements` map
// so multiple shorthands compose; an explicit `elements:` block merges
// last (its keys win on collision). The deep-merge on the bridge side
// preserves the filter's default rules and overlays these.
//
// The translator never mutates its input; it returns a fresh map.
func xmlstreamBridgeConfig(cfg map[string]any) (map[string]any, error) {
	out := make(map[string]any, len(cfg))
	elements := map[string]any{}
	attributes := map[string]any{}
	// excludeByDefault tracks whether any key requires the bridge to flip
	// to opt-in extraction. translatable_elements implies it (the native
	// shorthand is a whitelist — text extracts ONLY from listed
	// elements); an explicit exclude_by_default key sets it directly.
	excludeByDefault := false
	excludeByDefaultSet := false

	addElementRule := func(names []string, ruleType string) {
		for _, name := range names {
			elements[name] = map[string]any{"ruleTypes": []any{ruleType}}
		}
	}

	for key, val := range cfg {
		switch key {
		case "translatable_elements":
			names, err := asStringList(val, key)
			if err != nil {
				return nil, fmt.Errorf("xmlstreamBridgeConfig: %w", err)
			}
			// Native treats translatable_elements as an opt-in whitelist:
			// only the listed elements are translatable, everything else
			// is skipped. The upstream-equivalent is exclude_by_default
			// plus an INCLUDE rule per listed element (declaring TEXTUNIT
			// alone would NOT exclude the rest — the default policy still
			// extracts every other text node).
			addElementRule(names, "INCLUDE")
			if !excludeByDefaultSet {
				excludeByDefault = true
			}

		case "inline_elements":
			names, err := asStringList(val, key)
			if err != nil {
				return nil, fmt.Errorf("xmlstreamBridgeConfig: %w", err)
			}
			addElementRule(names, "INLINE")

		case "id_attributes":
			names, err := asStringList(val, key)
			if err != nil {
				return nil, fmt.Errorf("xmlstreamBridgeConfig: %w", err)
			}
			for _, name := range names {
				attributes[name] = map[string]any{"ruleTypes": []any{"ATTRIBUTE_ID"}}
			}

		case "excluded_elements":
			names, err := asStringList(val, key)
			if err != nil {
				return nil, fmt.Errorf("xmlstreamBridgeConfig: %w", err)
			}
			addElementRule(names, "EXCLUDE")

		case "preserve_whitespace_elements":
			names, err := asStringList(val, key)
			if err != nil {
				return nil, fmt.Errorf("xmlstreamBridgeConfig: %w", err)
			}
			addElementRule(names, "PRESERVE_WHITESPACE")

		case "group_elements":
			names, err := asStringList(val, key)
			if err != nil {
				return nil, fmt.Errorf("xmlstreamBridgeConfig: %w", err)
			}
			addElementRule(names, "GROUP")

		case "translatable_attributes":
			names, err := asStringList(val, key)
			if err != nil {
				return nil, fmt.Errorf("xmlstreamBridgeConfig: %w", err)
			}
			for _, name := range names {
				attributes[name] = map[string]any{"ruleTypes": []any{"ATTRIBUTE_TRANS"}}
			}

		case "exclude_by_default":
			b, ok := val.(bool)
			if !ok {
				return nil, fmt.Errorf("xmlstreamBridgeConfig: exclude_by_default: expected bool, got %T", val)
			}
			excludeByDefault = b
			excludeByDefaultSet = true

		case "preserve_whitespace":
			b, ok := val.(bool)
			if !ok {
				return nil, fmt.Errorf("xmlstreamBridgeConfig: preserve_whitespace: expected bool, got %T", val)
			}
			out["preserve_whitespace"] = b

		case "parser":
			m, ok := val.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("xmlstreamBridgeConfig: parser: expected map, got %T", val)
			}
			if pw, ok := m["preserve_whitespace"]; ok {
				b, ok := pw.(bool)
				if !ok {
					return nil, fmt.Errorf("xmlstreamBridgeConfig: parser.preserve_whitespace: expected bool, got %T", pw)
				}
				out["preserve_whitespace"] = b
			}
			// assume_wellformed and other parser sub-keys are no-ops for
			// the bridge transport (Okapi's encoding/xml-equivalent
			// always treats malformed input as a parse error); they are
			// intentionally dropped rather than forwarded.

		case "elements":
			m, err := okapiRules(val, key)
			if err != nil {
				return nil, err
			}
			maps.Copy(elements, m)

		case "attributes":
			m, err := okapiRules(val, key)
			if err != nil {
				return nil, err
			}
			maps.Copy(attributes, m)

		default:
			return nil, fmt.Errorf("xmlstreamBridgeConfig: unknown spec key %q", key)
		}
	}

	if excludeByDefault || excludeByDefaultSet {
		out["exclude_by_default"] = excludeByDefault
	}
	if len(elements) > 0 {
		out["elements"] = elements
	}
	if len(attributes) > 0 {
		out["attributes"] = attributes
	}

	return out, nil
}

// okapiRuleKeys maps the snake_case keys neokapi accepts inside an
// element or attribute rule to the TaggedFilterConfiguration YAML names.
// Keys absent here (conditions, elementType, …) are spelled the same on
// both sides and pass through.
var okapiRuleKeys = map[string]string{
	"rule_types":              "ruleTypes",
	"id_attributes":           "idAttributes",
	"translatable_attributes": "translatableAttributes",
	"all_elements_except":     "allElementsExcept",
	"only_these_elements":     "onlyTheseElements",
	"element_type":            "elementType",
}

// okapiRules copies an `elements:` or `attributes:` map, renaming the
// keys inside each rule to the Okapi YAML names.
func okapiRules(val any, label string) (map[string]any, error) {
	m, ok := val.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("xmlstreamBridgeConfig: %s: expected map, got %T", label, val)
	}
	out := make(map[string]any, len(m))
	for name, rule := range m {
		rm, ok := rule.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("xmlstreamBridgeConfig: %s.%s: expected map, got %T", label, name, rule)
		}
		renamed := make(map[string]any, len(rm))
		for k, v := range rm {
			if okapi, ok := okapiRuleKeys[k]; ok {
				k = okapi
			}
			renamed[k] = v
		}
		out[name] = renamed
	}
	return out, nil
}

// asStringList coerces the YAML decoder's []any / []string into a
// []string, erroring on any non-string element.
func asStringList(v any, label string) ([]string, error) {
	switch x := v.(type) {
	case []string:
		return x, nil
	case []any:
		out := make([]string, len(x))
		for i, item := range x {
			s, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("%s[%d]: expected string, got %T", label, i, item)
			}
			out[i] = s
		}
		return out, nil
	default:
		return nil, fmt.Errorf("%s: expected string list, got %T", label, v)
	}
}
