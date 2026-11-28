# Internal Package Rules

## Testing

- Use golden tests to verify output and error messages against expected results.
- Store input fixtures and golden files in the package's `testdata` directory. Keep test data out of inline Go literals.
- Give each test case an explicit name describing the input condition and expected outcome. Do not derive test case names from fixture directory entries.
