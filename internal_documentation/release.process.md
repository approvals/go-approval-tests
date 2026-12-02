# Release Process

All commits use `scripts/create-commit-message.sh`.

1. **Check it is ready**
   - `git fetch` and make sure `main` is up to date with `origin/main`
   - `./run_tests.sh` is green and `gofmt -l .` prints nothing
   - Run `./run-md-snippets.sh` and commit any changes
   - The working tree is clean
   - `git push origin main`, then wait for "Build and Test" on that commit to pass on every OS (`gh run list --branch main --limit 4`, `gh run watch <id> --exit-status`). Local tests only cover your OS; Windows has failed when macOS passed.

2. **Pick the version**
   - Find the latest tag: `git tag --sort=-creatordate | head -1`
   - Bump with semver: new feature → minor (`v1.16.0` → `v1.17.0`), fix only → patch, breaking change → major
   - List what is going out: `git log --oneline <latest-tag>..HEAD`

3. **Write the release notes**
   - Draft them in chat and get them approved before publishing
   - Title: `vX.Y.Z - <short theme>`
   - Body, matching earlier releases:
     - `## What's Changed` with one bullet per user-visible change
     - For a new feature, a short code sample and what it produces
     - Links to new docs (how-to, Feature Map)
     - `**Full Changelog**: https://github.com/approvals/go-approval-tests/compare/<previous-tag>...vX.Y.Z`
   - Leave out internal-only changes (process docs, CI bumps) unless they affect users

4. **Publish**
   - Only once CI on `main` is green: `gh release create vX.Y.Z --target $(git rev-parse HEAD) --title "vX.Y.Z - <theme>" --notes "<notes>"`
     (this creates and pushes the tag; Go modules are released by the tag alone)

5. **Verify**
   - `gh run watch <id> --exit-status` for the tag's "Build and Test" run
   - Pull any commit the "Update markdown snippets" workflow pushes
   - Optionally confirm the module is visible: `GOPROXY=https://proxy.golang.org go list -m github.com/approvals/go-approval-tests@vX.Y.Z`
