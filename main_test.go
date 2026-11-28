package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestSBOMCLIProductionUpdateRecommendsRelease(t *testing.T) {
	dir := filepath.Join("internal", "sbom", "testdata", "production-update")
	for _, format := range []string{"txt", "json"} {
		t.Run(format, func(t *testing.T) {
			args := []string{"sbom", filepath.Join(dir, "before.json"), filepath.Join(dir, "after.json")}
			if format == "json" {
				args = append(args, "--json")
			}
			var out bytes.Buffer
			if err := run(args, &out); err != nil {
				t.Fatal(err)
			}
			want, err := os.ReadFile(filepath.Join(dir, "output."+format+".golden"))
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(string(want), out.String()); diff != "" {
				t.Fatalf("output mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSBOMArgumentErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"no input files returns an argument error", []string{"sbom"}},
		{"one input file returns an argument error", []string{"sbom", "one"}},
		{"three input files returns an argument error", []string{"sbom", "one", "two", "three"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := run(tc.args, &bytes.Buffer{}); err == nil {
				t.Fatal("expected argument error")
			}
		})
	}
}
