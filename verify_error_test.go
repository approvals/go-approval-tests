package approvals

import (
	"errors"
	"fmt"
	"os"
	"testing"
)

func TestVerifyErrorPlain(t *testing.T) {
	VerifyError(t, errors.New("something went wrong"))
}

func TestVerifyErrorFromStandardLibrary(t *testing.T) {
	// begin-snippet: verify_error_example
	_, err := os.Open("missing.yaml")
	VerifyError(t, err)
	// end-snippet
}

func TestVerifyErrorWrappedReportsOnlyOutermost(t *testing.T) {
	inner := errors.New("inner problem")
	VerifyError(t, fmt.Errorf("loading config: %w", inner))
}

func TestVerifyErrorNil(t *testing.T) {
	VerifyError(t, nil)
}

func TestVerifyErrorAppliesScrubber(t *testing.T) {
	err := errors.New("request 123e4567-e89b-12d3-a456-426614174000 failed")
	VerifyError(t, err, Options().WithScrubber(CreateGuidScrubber()))
}
