package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/rin2yh/circe/internal/recommend"
	"github.com/rin2yh/circe/internal/sbom"
	"github.com/rin2yh/circe/version"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "circe:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	root := &cobra.Command{
		Use:           "circe",
		Short:         "Recommend a release",
		Version:       fmt.Sprintf("%s (%s)", version.Version, version.Revision),
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.SetOut(out)
	root.SetErr(out)
	root.SetArgs(args)
	root.SetVersionTemplate("circe version {{.Version}}\n")
	root.CompletionOptions.DisableDefaultCmd = true

	var jsonOutput bool
	git := &cobra.Command{
		Use:   "git [revision-range]",
		Short: "Recommend a release based on Dependabot updates in Git history",
		Long: "Recommend a release based on Dependabot dependency updates in Git history.\n" +
			"The default range is the nearest reachable tag through HEAD.",
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.MaximumNArgs(1)(cmd, args); err != nil {
				return err
			}
			if len(args) == 1 && args[0] == "" {
				return fmt.Errorf("expected a nonempty revision range")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			var revision string
			if len(args) == 1 {
				revision = args[0]
			}
			return runGit(revision, jsonOutput, cmd.OutOrStdout())
		},
	}
	git.Flags().BoolVar(&jsonOutput, "json", false, "Print the result as JSON")
	var sbomJSON bool
	sbomCmd := &cobra.Command{
		Use:   "sbom before after",
		Short: "Recommend a release by comparing two CycloneDX SBOM files",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return sbom.Run(args[0], args[1], sbomJSON, cmd.OutOrStdout())
		},
	}
	sbomCmd.Flags().BoolVar(&sbomJSON, "json", false, "Print the result as JSON")
	root.AddCommand(git, sbomCmd)
	return root.Execute()
}

func runGit(revision string, jsonOutput bool, out io.Writer) error {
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
