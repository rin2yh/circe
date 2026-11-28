# Internal Package Rules

## File Organization

- Put the public API in a file named after the package (`sbom.go` for package `sbom`). Split internal implementation into files named for their responsibilities.

## Testing

- Use golden tests for public API output and complex SBOM input scenarios. Use inline table-driven tests with `cmp.Diff` for small internal decisions.
- Store complex input fixtures and golden files in the package's `testdata` directory. Keep small inputs and expected values together in inline test tables.
- Verify error types and propagation with `errors.Is` or `errors.As` where applicable. Avoid asserting full internal error messages in golden files unless their exact wording is part of the public contract.
- Write each table-driven test case as a single-line entry.
- Give each test case an explicit name describing the input condition and expected outcome. Do not derive test case names from fixture directory entries.
- Keep blackbox tests for the public API in `<package>_test.go` using the external `<package>_test` package.
- Keep whitebox tests in the implementation package, in the `*_test.go` file corresponding to the internal implementation file.
- Avoid overlapping coverage between blackbox and whitebox tests. Verify public behavior through blackbox tests; use whitebox tests for internal invariants and failure paths not covered by blackbox cases.
