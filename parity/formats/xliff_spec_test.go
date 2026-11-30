//go:build parity

package formats

import (
	"testing"

	"github.com/neokapi/neokapi/core/format"
	xlifffmt "github.com/neokapi/neokapi/core/formats/xliff"
	parityspec "github.com/neokapi/okapi-bridge/parity/spec"
)

// TestParityXliffSpec drives the xliff spec.yaml through the bridge
// AND the native reader, comparing both to the spec contract and to
// each other. The same spec file drives the always-on native test
// (core/formats/xliff/spec_test.go), so a single source of truth
// describes XLIFF 1.2's behavior across implementations.
func TestParityXliffSpec(t *testing.T) {
	specPath := nativeSpecPath(t, "xliff")
	s, err := parityspec.LoadSpec(specPath)
	if err != nil {
		t.Fatalf("load spec %s: %v", specPath, err)
	}
	r := &parityspec.ParityRunner{
		Spec:      s,
		NewReader: func(_ string) format.DataFormatReader { return xlifffmt.NewReader() },
		ExpectedFail: map[string]string{
			// Okapi's XLIFFFilter keeps the space between two <mrk
			// mtype="seg"> elements as a non-segment TextPart of the
			// source TextContainer. The bridge's EventConverter transfers
			// only tc.getSegments(), so that space never reaches the
			// Block and the bridge reads "First sentence.Second
			// sentence.". neokapi reads the space as an ignorable span
			// (#3955).
			"seg_source_segmentation/two_segments": "bridge drops the inter-segment text Okapi's XLIFFFilter keeps as a non-segment TextPart between <mrk mtype=\"seg\"> elements (EventConverter transfers only TextContainer.getSegments())",
		},
	}
	r.Run(t)
}
