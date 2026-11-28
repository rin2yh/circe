package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/rin2yh/circe/internal/recommend"
	"github.com/rin2yh/circe/version"
)

const usage = `Usage: circe [revision-range] [--json]

Recommend a release based on Dependabot dependency updates.
The default range is the nearest reachable tag through HEAD.

Flags:
  --json     Print the result as JSON
  --version  Print version information
  -h, --help Print this help
`

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "circe:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	var revision string
	var jsonOutput bool
	for _, arg := range args {
		switch arg {
		case "--json":
			jsonOutput = true
		case "--version":
			_, err := fmt.Fprintf(out, "circe version %s (%s)\n", version.Version, version.Revision)
			return err
		case "--help", "-h":
			_, err := io.WriteString(out, usage)
			return err
		default:
			if strings.HasPrefix(arg, "-") {
				return fmt.Errorf("unknown option %q", arg)
			}
			if revision != "" || arg == "" {
				return fmt.Errorf("expected at most one nonempty revision range")
			}
			revision = arg
		}
	}

	result, err := recommend.Recommend("", revision)
	if err != nil {
		return err
	}
	if jsonOutput {
		encoder := json.NewEncoder(out)
		encoder.SetIndent("", "  ")
		return encoder.Encode(result)
	}
	for _, change := range result.Changes {
		if _, err := fmt.Fprintf(out, "%s  %-8s  %s\n", change.ShortSHA, change.Type, change.Message); err != nil {
			return err
		}
	}
	if len(result.Changes) > 0 {
		if _, err := fmt.Fprintln(out); err != nil {
			return err
		}
	}
	if result.Recommended {
		_, err = fmt.Fprintln(out, "Release recommended.")
	} else {
		_, err = fmt.Fprintln(out, "No release recommended.")
	}
	return err
}
