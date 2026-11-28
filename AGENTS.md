# Agent Rules

Follow all rules in this file.

## General Guidelines

- Code comments must explain only why an implementation was chosen or why an alternative was rejected. Do not describe what the code does or how it works.
- Place tests in the `*_test.go` file corresponding to the implementation file they exercise. Keep CLI command wiring and argument validation tests in `main_test.go`, rather than creating command-specific test files without matching implementation files.
- Start function names with a verb describing the action. Methods representing model state may use state-oriented names instead. Follow Go-required names for entry points, tests, and interface methods.
