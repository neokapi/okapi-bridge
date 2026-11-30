//go:build parity

package spec

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/neokapi/neokapi/core/format"
	formatspec "github.com/neokapi/neokapi/core/format/spec"
	"github.com/neokapi/neokapi/core/formats/plaintext"
	"github.com/neokapi/neokapi/core/model"
	"github.com/neokapi/okapi-bridge/parity"
)

// expectedFailSpecYAML carries one expected_fail example per case. The
// native plaintext reader extracts "hello" from every input.
const expectedFailSpecYAML = `format: okf_plaintext
mime_type: text/plain
features:
  - id: native_mismatch
    name: native disagrees with the spec
    examples:
      - name: wrong_text
        input_xml: "hello"
        expected_fail: "bridge splits the line differently"
        block_count: 1
        first_block_text: "goodbye"
  - id: native_mismatch_bridge_error
    name: native disagrees with the spec and the bridge errors
    examples:
      - name: wrong_text
        input_xml: "hello"
        expected_fail: "bridge rejects this input"
        block_count: 1
        first_block_text: "goodbye"
  - id: bridge_mismatch
    name: only the bridge disagrees with the spec
    examples:
      - name: right_text
        input_xml: "hello"
        expected_fail: "bridge splits the line differently"
        block_count: 1
        first_block_text: "hello"
  - id: overlay_native_mismatch
    name: native disagrees with the spec, tagged by the runner
    examples:
      - name: wrong_text
        input_xml: "hello"
        block_count: 1
        first_block_text: "goodbye"
  - id: overlay_bridge_mismatch
    name: only the bridge disagrees with the spec, tagged by the runner
    examples:
      - name: right_text
        input_xml: "hello"
        block_count: 1
        first_block_text: "hello"
  - id: overlay_stale
    name: a runner tag names no example
    examples:
      - name: right_text
        input_xml: "hello"
        block_count: 1
        first_block_text: "hello"
`

// overlayTags is the ParityRunner.ExpectedFail map each feature runs
// with. Features absent here carry their tags in the spec.
var overlayTags = map[string]map[string]string{
	"overlay_native_mismatch": {"overlay_native_mismatch/wrong_text": "bridge splits the line differently"},
	"overlay_bridge_mismatch": {"overlay_bridge_mismatch/right_text": "bridge splits the line differently"},
	"overlay_stale":           {"overlay_stale/renamed_example": "bridge splits the line differently"},
}

// childEnv selects the feature the re-executed test binary runs.
const childEnv = "PARITY_SPEC_EXPECTED_FAIL_CHILD"

// fakeBridge stands in for the daemon: it errors for the
// native_mismatch_bridge_error feature and otherwise returns two blocks,
// which breaks the spec's block_count on every feature.
func fakeBridge(feature string) func(*testing.T, parity.BridgeRequest) ([]*model.Part, error) {
	return func(*testing.T, parity.BridgeRequest) ([]*model.Part, error) {
		if feature == "native_mismatch_bridge_error" {
			return nil, errors.New("filter rejected input")
		}
		return formatspec.ReadParts(plaintext.NewReader(), []byte("hel\n\nlo"))
	}
}

// TestExpectedFailChild is the body the parent re-executes. It does
// nothing in an ordinary run.
func TestExpectedFailChild(t *testing.T) {
	feature := os.Getenv(childEnv)
	if feature == "" {
		t.Skip("runs only when re-executed by TestExpectedFailCoversOnlyTheBridge")
	}
	path := filepath.Join(t.TempDir(), "spec.yaml")
	if err := os.WriteFile(path, []byte(expectedFailSpecYAML), 0o644); err != nil {
		t.Fatalf("write spec: %v", err)
	}
	s, err := LoadSpec(path)
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}
	var kept []formatspec.Feature
	for _, f := range s.Features {
		if f.ID == feature {
			kept = append(kept, f)
		}
	}
	if len(kept) == 0 {
		t.Fatalf("no feature %q in the spec", feature)
	}
	s.Features = kept
	r := &ParityRunner{
		Spec:         s,
		NewReader:    func(string) format.DataFormatReader { return plaintext.NewReader() },
		runBridge:    fakeBridge(feature),
		ExpectedFail: overlayTags[feature],
	}
	r.Run(t)
}

// An expected_fail tag names a difference between the bridge and the
// spec or native. A native mismatch on a tagged example must still fail
// the run, while a bridge-only difference stays excused.
func TestExpectedFailCoversOnlyTheBridge(t *testing.T) {
	tests := []struct {
		feature  string
		wantFail bool
		want     string
	}{
		{"native_mismatch", true, `native: first_block_text: want "goodbye", got "hello"`},
		{"native_mismatch_bridge_error", true, `native: first_block_text: want "goodbye", got "hello"`},
		{"bridge_mismatch", false, "expected_fail (bridge splits the line differently): bridge:"},
		{"overlay_native_mismatch", true, `native: first_block_text: want "goodbye", got "hello"`},
		{"overlay_bridge_mismatch", false, "expected_fail (bridge splits the line differently): bridge:"},
		{"overlay_stale", true, `ExpectedFail tag "overlay_stale/renamed_example" matches no example`},
	}
	for _, tc := range tests {
		t.Run(tc.feature, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run", "^TestExpectedFailChild$", "-test.v")
			cmd.Env = append(os.Environ(), childEnv+"="+tc.feature)
			out, err := cmd.CombinedOutput()
			if tc.wantFail && err == nil {
				t.Fatalf("native mismatch on an expected_fail example passed:\n%s", out)
			}
			if !tc.wantFail && err != nil {
				t.Fatalf("bridge-only difference on an expected_fail example failed: %v\n%s", err, out)
			}
			if !strings.Contains(string(out), tc.want) {
				t.Fatalf("output does not report %q:\n%s", tc.want, out)
			}
		})
	}
}
