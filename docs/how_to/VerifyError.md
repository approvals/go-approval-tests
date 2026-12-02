<a id="top"></a>

# How to verify an error

<!-- toc -->
## Contents

  * [Verify the error](#verify-the-error)
  * [What is written](#what-is-written)
  * [Before and after](#before-and-after)<!-- endToc -->

## Verify the error

Pass the error you got back to `approvals.VerifyError`. It approves the error's type and message.

<!-- snippet: verify_error_example -->
<a id='snippet-verify_error_example'></a>
```go
func TestVerifyError(t *testing.T) {
	t.Parallel()
	_, err := os.Open("missing.yaml")
	approvals.VerifyError(t, err)
}
```
<sup><a href='/documentation_examples/verify_error_examples_test.go#L16-L23' title='Snippet source file'>snippet source</a> | <a href='#snippet-verify_error_example' title='Start of snippet'>anchor</a></sup>
<!-- endSnippet -->

which will produce

<!-- snippet: verify_error_examples_test.TestVerifyError.approved.txt -->
<a id='snippet-verify_error_examples_test.TestVerifyError.approved.txt'></a>
```txt
*fs.PathError: open missing.yaml: no such file or directory
```
<sup><a href='/documentation_examples/testdata/verify_error_examples_test.TestVerifyError.approved.txt#L1-L1' title='Snippet source file'>snippet source</a> | <a href='#snippet-verify_error_examples_test.TestVerifyError.approved.txt' title='Start of snippet'>anchor</a></sup>
<!-- endSnippet -->

## What is written

- The text is `fmt.Sprintf("%T: %s", err, err.Error())`: the outermost error's type, then its message.
- Wrapped errors are not walked. An error from `fmt.Errorf("...: %w", inner)` is reported as `*fmt.wrapError` with the full message.
- A `nil` error is written as `<no error>`, so the test fails with a readable diff instead of panicking.
- It takes the usual options (scrubbers, file extension, etc.) as extra arguments:

<!-- snippet: verify_error_with_scrubber -->
<a id='snippet-verify_error_with_scrubber'></a>
```go
func TestVerifyErrorWithScrubber(t *testing.T) {
	t.Parallel()
	err := fmt.Errorf("request 123e4567-e89b-12d3-a456-426614174000 failed")
	approvals.VerifyError(t, err, approvals.Options().WithScrubber(approvals.CreateGuidScrubber()))
}
```
<sup><a href='/documentation_examples/verify_error_examples_test.go#L25-L32' title='Snippet source file'>snippet source</a> | <a href='#snippet-verify_error_with_scrubber' title='Start of snippet'>anchor</a></sup>
<!-- endSnippet -->

## Before and after

Before:

<!-- snippet: verify_error_before -->
<a id='snippet-verify_error_before'></a>
```go
func TestVerifyErrorBefore(t *testing.T) {
	t.Parallel()
	_, err := loadConfig("missing.yaml")
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	approvals.VerifyString(t, err.Error())
}
```
<sup><a href='/documentation_examples/verify_error_examples_test.go#L34-L44' title='Snippet source file'>snippet source</a> | <a href='#snippet-verify_error_before' title='Start of snippet'>anchor</a></sup>
<!-- endSnippet -->

After:

<!-- snippet: verify_error_after -->
<a id='snippet-verify_error_after'></a>
```go
func TestVerifyErrorAfter(t *testing.T) {
	t.Parallel()
	_, err := loadConfig("missing.yaml")
	approvals.VerifyError(t, err)
}
```
<sup><a href='/documentation_examples/verify_error_examples_test.go#L46-L53' title='Snippet source file'>snippet source</a> | <a href='#snippet-verify_error_after' title='Start of snippet'>anchor</a></sup>
<!-- endSnippet -->
