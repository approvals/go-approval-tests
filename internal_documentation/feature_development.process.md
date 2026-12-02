# Feature Development Process

All commits use `scripts/create-commit-message.sh`.

1. **Micro feature spec**
   - Write a short spec in `internal_documentation/micro_features/`
   - Commit
   - Stop for review

2. **Tests + code**
   - Write tests first
   - Let tests drive the design: add seams so logic is tested directly, without setting up the whole world
   - Implement until green (`run_tests.sh`)
   - Commit at each step

3. **User docs**
   - Add a how-to in `docs/how_to/`
   - Code samples in docs come from tests via mdsnippets (`./run-md-snippets.sh`), never hand-written code blocks
   - Add a reference in `docs/reference/` if needed
   - Link new docs from `docs/README.md` and `docs/reference/FeatureMap.md`
   - Commit

4. **Check Github issues**
   - Respond and close if needed
  
5. **Release**
   - Draft the release message in chat
   - Then follow `internal_documentation/release.process.md`
