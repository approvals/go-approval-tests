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
_, err := os.Open("missing.yaml")
VerifyError(t, err)
```
<sup><a href='/verify_error_test.go#L15-L18' title='Snippet source file'>snippet source</a> | <a href='#snippet-verify_error_example' title='Start of snippet'>anchor</a></sup>
<!-- endSnippet -->

which will produce

<!-- snippet: verify_error_test.TestVerifyErrorFromStandardLibrary.approved.txt -->
<a id='snippet-verify_error_test.TestVerifyErrorFromStandardLibrary.approved.txt'></a>
```txt
*fs.PathError: open missing.yaml: no such file or directory
```
<sup><a href='/testdata/verify_error_test.TestVerifyErrorFromStandardLibrary.approved.txt#L1-L1' title='Snippet source file'>snippet source</a> | <a href='#snippet-verify_error_test.TestVerifyErrorFromStandardLibrary.approved.txt' title='Start of snippet'>anchor</a></sup>
<!-- endSnippet -->

## What is written

- The text is `fmt.Sprintf("%T: %s", err, err.Error())`: the outermost error's type, then its message.
- Wrapped errors are not walked. An error from `fmt.Errorf("...: %w", inner)` is reported as `*fmt.wrapError` with the full message.
- A `nil` error is written as `<no error>`, so the test fails with a readable diff instead of panicking.
- It takes the usual options (scrubbers, file extension, etc.) as extra arguments:

```go
approvals.VerifyError(t, err, approvals.Options().WithScrubber(approvals.CreateGuidScrubber()))
```

## Before and after

Before:

```go
_, err := LoadConfig("missing.yaml")
if err == nil {
    t.Fatal("expected an error, got nil")
}
approvals.VerifyString(t, err.Error())
```

After:

```go
_, err := LoadConfig("missing.yaml")
approvals.VerifyError(t, err)
```
