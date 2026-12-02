## Decisions
When you need input on a decision:
- First, pick the option you think is best and propose it. Start that message with `⭐ 1: `
- Also list the alternatives you rejected, each with a brief reason why. Start each with `❌ n:`
Then have a discussion.
This formatting applies every time you present a decision, even a quick one — don't let a short or informal-feeling exchange skip it.

## Commit messages
Use `scripts/create-commit-message.sh` to build every commit message in this repo. Run `bash scripts/create-commit-message.sh <risk> <intention> "<message>"` and use its stdout as the commit message.
Pass the full words (e.g. `completely_safe documentation`), not the symbols; see `internal_documentation/commit_notation.md`.

## Tools
`run_tests.sh`

## Processes
- New features: `internal_documentation/feature_development.process.md`
- Releases: `internal_documentation/release.process.md`
