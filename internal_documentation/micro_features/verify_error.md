# Verify Error
**note:** All code examples are in Go

`approvals.VerifyError` approves an error: its type and its message. It is the Go equivalent of Java's `Approvals.verifyException`.

## Signature
```go
func VerifyError(t core.Failable, err error, opts ...VerifyOptions)
```

## Purpose
Lets users approve the error a function returns without hand-writing a nil check and without losing the error's type.

## Behavior
1. **Received text**: `fmt.Sprintf("%T: %s", err, err.Error())`, the dynamic type of the outermost error followed by its message
   - Example: `*fs.PathError: open missing.yaml: no such file or directory`
2. **Wrapped errors are not walked**: only the outermost error is reported (no `errors.Unwrap` / `errors.Is` / `errors.As` traversal)
3. **Nil error**: the received text is `<no error>`. It does not panic, so the test fails with a readable diff against the approved file
4. **Options**: takes the usual `VerifyOptions` (scrubbers, extension, etc.)
5. **Delegation**: builds the text above and calls `VerifyString(t, text, opts...)`

## Before / After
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

## Tests
1. Plain error (`errors.New`) is received as `*errors.errorString: <message>`
2. Error from the standard library (e.g. `os.Open` of a missing file) includes the `*fs.PathError` type
3. Wrapped error (`fmt.Errorf("...: %w", inner)`) reports only the outer type (`*fmt.wrapError`) and message
4. Nil error is received as `<no error>` and does not panic
5. A scrubber passed in options is applied to the received text
