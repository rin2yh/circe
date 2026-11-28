package sbom

import (
	"fmt"
	"io"
)

func writeText(out io.Writer, result result) error {
	for _, c := range result.Changes {
		if _, err := fmt.Fprintf(out, "%s  %s  %s -> %s\n", c.Type, c.Name, formatComponentVersion(c.Before), formatComponentVersion(c.After)); err != nil {
			return err
		}
	}
	if len(result.Changes) > 0 {
		if _, err := fmt.Fprintln(out); err != nil {
			return err
		}
	}
	message := "No release recommended."
	if result.Recommended {
		message = "Release recommended."
	}
	_, err := fmt.Fprintln(out, message)
	return err
}

func formatComponentVersion(version *bomComponentVersion) string {
	if version == nil {
		return "(absent)"
	}
	return version.Version + " (" + version.Type + ")"
}
