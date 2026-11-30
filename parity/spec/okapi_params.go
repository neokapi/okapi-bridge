//go:build parity

package spec

import "fmt"

// OkapiParams renames the top-level keys of a native-keyed config map to the
// Okapi parameter names the bridge filter reads. Each key the spec declares
// with an `okapi_param:` is renamed to that name; its value passes through
// unchanged. A key the spec declares without an `okapi_param:` keeps its
// name, and the Okapi filter ignores it, as it ignores any parameter it does
// not define.
//
// A key the spec does not declare is an error: spec.yaml lists every key the
// native ApplyMap accepts, so an undeclared key is a typo or a stale name.
// The input map is never mutated.
func OkapiParams(s *Spec, cfg map[string]any) (map[string]any, error) {
	if len(cfg) == 0 {
		return cfg, nil
	}
	declared := make(map[string]string, len(s.Config))
	for _, k := range s.Config {
		declared[k.Key] = k.OkapiParam
	}
	out := make(map[string]any, len(cfg))
	for k, v := range cfg {
		okapi, ok := declared[k]
		if !ok {
			return nil, fmt.Errorf("%s: config key %q is not declared in spec.yaml", s.Format, k)
		}
		name := k
		if okapi != "" {
			name = okapi
		}
		if _, dup := out[name]; dup {
			return nil, fmt.Errorf("%s: two config keys map to Okapi parameter %q", s.Format, name)
		}
		out[name] = v
	}
	return out, nil
}
