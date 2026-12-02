<a id="top"></a>

# Feature Map

What you can do with ApprovalTests.go, one row per feature.

- **Generic**: features that also exist in other ApprovalTests languages.
- **Go**: features that only make sense in Go, or the Go way of doing a generic idea.

## Generic

| Area | Feature | Go |
|---|---|---|
| Verify | Verify a string or object | [`approvals.VerifyString`, `approvals.Verify`](../../README.md#basic-string-verification) |
| Verify | Verify each item in a list | `approvals.VerifyAll`, `approvals.VerifyArray` |
| Verify | Verify a map | `approvals.VerifyMap` |
| Verify | Verify an exception's message | [`approvals.VerifyError`](../how_to/VerifyError.md) |
| Verify | Verify a file | ❌ missing |
| Verify | Verify every file in a directory | ❌ missing |
| Verify | Verify JSON | [`approvals.VerifyJSONBytes`](../../README.md#json) |
| Verify | Verify an object as JSON | `approvals.VerifyJSONStruct` |
| Verify | Verify XML | `approvals.VerifyXMLBytes` |
| Verify | Verify HTML | ❌ missing |
| Verify | Verify binary data | ❌ missing |
| Verify | Verify images | ❌ missing |
| Verify | Verify a markdown table of inputs and outputs | ❌ missing |
| Verify | Verify console output | `approvals.NewConsoleOutput` |
| Verify | Verify a log | ❌ missing |
| Verify | Verify a sequence of states (storyboard) | ❌ missing |
| Verify | Verify a query and its result | ❌ missing |
| Verify | Make your own objects verifiable | ❌ missing |
| Verify | Write your own verify methods | ✅ |
| Combinations | Verify all combinations of inputs | `approvals.VerifyAllCombinationsFor1` ... `For9` |
| Combinations | Verify pairwise combinations | ❌ missing |
| Combinations | Add headers and labels to combinations | `header` parameter |
| Inputs | Parse test inputs from the approved text | ❌ missing |
| Inline | Keep the approved text inside the test source | ❌ missing |
| Inline | Choose how inline results are approved | ❌ missing |
| Options | Configure a single verify call | [`approvals.Options()`](../how_to/ConfigureApprovalTests.md#per-test-configuration) |
| Options | Change the file extension | [`Options().ForFile().WithExtension`](../how_to/ConfigureApprovalTests.md#configure-the-file-extension) |
| Options | Use a custom comparator | ❌ missing |
| Options | Use a custom writer | ❌ missing |
| Scrubbers | Remove changing data before comparing | [`Options().WithScrubber`](../explanations/Scrubbers.md#top) |
| Scrubbers | Scrub GUIDs | `approvals.CreateGuidScrubber` |
| Scrubbers | Scrub dates | [`approvals.GetDateScrubberFor`, `approvals.AddDateScrubber`](../how_to/ScrubDates.md) |
| Scrubbers | Scrub with a regular expression | [`approvals.CreateRegexScrubber`, `Options().WithRegexScrubber`](../explanations/Scrubbers.md#replace-troublesome-text) |
| Scrubbers | Combine scrubbers | [`approvals.CreateMultiScrubber`](../explanations/Scrubbers.md#combining-scrubbers) |
| Scrubbers | Normalize whitespace | ❌ missing |
| Scrubbers | Remove lines that contain some text | [Custom `Scrubber`](../explanations/Scrubbers.md#deleting-troublesome-lines) |
| Naming | Name files after the test | ✅ |
| Naming | Add extra information to the file name | [`Options().ForFile().WithAdditionalInformation`](../how_to/ParameterizedTest.md#top) |
| Naming | Name files for parameterized tests | [Subtests with `t.Run`](../how_to/ParameterizedTest.md#sample-code-with-subtests) |
| Naming | Separate approved files per OS | ❌ missing |
| Naming | Separate approved files per machine | ❌ missing |
| Naming | Several approved files in one test | ❌ missing |
| Naming | Name files with a template | [`approvals.CreateTemplatedCustomNamerCreator`](../how_to/CustomNamer.md#top) |
| Naming | Use a custom namer | [`Options().ForFile().WithNamer`](../how_to/CustomNamer.md#how-to-use-a-custom-namer-with-options) |
| Naming | Put approved files in a subdirectory | [`approvals.UseFolder`](../how_to/ConfigureApprovalTests.md#configure-the-approval-files-folder) |
| Naming | Put approved files in another base directory | ❌ missing |
| Reporters | Open a diff tool on failure | [`reporters.NewDiffReporter`](DiffReporter.md#top) |
| Reporters | Use a specific diff tool | `reporters.NewBeyondCompareReporter`, `reporters.NewKdiff3GroupReporter`, ... |
| Reporters | Combine reporters | `reporters.NewMultiReporter`, `reporters.NewFirstWorkingReporter` |
| Reporters | Copy the approve command to the clipboard | `reporters.NewClipboardReporter` |
| Reporters | Report nothing | `reporters.NewQuietReporter` |
| Reporters | Auto approve | `reporters.NewReporterThatAutomaticallyApproves` |
| Reporters | Auto approve when there is no approved file | `reporters.NewReporterThatAutomaticallyApprovesTheFirstTime` |
| Reporters | Capture received files from CI | ❌ missing |
| Reporters | Choose the reporter with an environment variable | [`APPROVAL_TESTS_USE_REPORTER`](../how_to/UseEnvironmentVariableReporter.md) |
| Reporters | Report in a way AI coding agents understand | `reporters.NewAICodingAgentReporter` |
| Reporters | Override reporters on CI and build servers | [`approvals.UseFrontLoadedReporter`](../how_to/ConfigureApprovalTests.md#configure-the-front-loaded-reporter) |
| Reporters | Write your own reporter | `reporters.Reporter` |
| Reporters | Report in the IDE | [`reporters.NewIntelliJReporter`](../how_to/UseIntelliJReporter.md#top) |
| Configuration | Set defaults for a whole package | [`approvals.UseReporter`, `approvals.UseFolder` in `TestMain`](../how_to/ConfigureApprovalTests.md#global-configuration) |
| Configuration | Configure the project directory | ❌ missing |
| Configuration | Disable approval script downloads | ❌ missing |
| Safety | Fail when a test calls verify twice | ❌ missing |
| Utilities | Assert against a file without a test namer | ❌ missing |
| Utilities | Run tests in a fixed time zone | ❌ missing |
| Utilities | Customize how objects print | ❌ missing |
| Utilities | Test, commit, or revert (TCR) | ❌ missing |

## Go

| Area | Feature | Go |
|---|---|---|
| Verify | Verify any `io.Reader` | `approvals.Verify` |
| Verify | Verify a struct as XML with `encoding/xml` | `approvals.VerifyXMLStruct` |
| Verify | Verify a struct as JSON with `encoding/json` | `approvals.VerifyJSONStruct` |
| Verify | Verify stderr separately from stdout | `ConsoleOutput.VerifyError`, `ConsoleOutput.VerifyAll` |
| Combinations | Skip a combination | `approvals.SkipThisCombination` |
| Scrubbers | Number each distinct match | [`approvals.CreateRegexScrubberWithLabeler`](../explanations/Scrubbers.md#replace-troublesome-text-tracking-duplicates) |
| Scrubbers | Scrub a JSON field's value | `approvals.CreateJSONScrubber` |
| Scrubbers | Write a scrubber as a plain function | [`approvals.Scrubber`](../explanations/Scrubbers.md#interface) |
| Test frameworks | Works with `testing.T` and anything that implements `core.Failable` | ✅ |
| Naming | Store approved files in `testdata` | [`approvals.UseFolder("testdata")`](../../README.md#store-approved-files-in-testdata-subfolder) |
| Naming | Change how file names are sanitized | [`approvals.CurrentFileNameSanitizer`](../how_to/ConfigureApprovalTests.md#configure-the-file-name-sanitizer) |
| Reporters | Scope a reporter to one test with `defer` | [`defer approvals.UseReporter(r).Close()`](../../README.md#method-level) |
| Reporters | Register a reporter for the environment variable | [`reporters.RegisterReporter`](../how_to/UseEnvironmentVariableReporter.md#registering-a-custom-reporter) |
| Reporters | Report in VS Code | `reporters.NewVSCodeReporter` |

---

[Back to User Guide](../README.md)
