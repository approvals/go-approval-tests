package documentation_examples_test

import (
	"fmt"
	"io/fs"
	"testing"

	approvals "github.com/approvals/go-approval-tests"
)

// loadConfig always fails the same way on every OS, so the approved files are portable.
func loadConfig(path string) (string, error) {
	return "", &fs.PathError{Op: "open", Path: path, Err: fs.ErrNotExist}
}

// begin-snippet: verify_error_example
func TestVerifyError(t *testing.T) {
	t.Parallel()
	_, err := loadConfig("missing.yaml")
	approvals.VerifyError(t, err)
}

// end-snippet

// begin-snippet: verify_error_with_scrubber
func TestVerifyErrorWithScrubber(t *testing.T) {
	t.Parallel()
	err := fmt.Errorf("request 123e4567-e89b-12d3-a456-426614174000 failed")
	approvals.VerifyError(t, err, approvals.Options().WithScrubber(approvals.CreateGuidScrubber()))
}

// end-snippet

// begin-snippet: verify_error_before
func TestVerifyErrorBefore(t *testing.T) {
	t.Parallel()
	_, err := loadConfig("missing.yaml")
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	approvals.VerifyString(t, err.Error())
}

// end-snippet

// begin-snippet: verify_error_after
func TestVerifyErrorAfter(t *testing.T) {
	t.Parallel()
	_, err := loadConfig("missing.yaml")
	approvals.VerifyError(t, err)
}

// end-snippet
