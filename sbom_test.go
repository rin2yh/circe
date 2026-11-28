package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestSBOMCLI(t *testing.T) {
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
			if !bytes.Equal(out.Bytes(), want) {
				t.Fatalf("want:\n%s\ngot:\n%s", want, out.String())
			}
		})
	}
}

func TestSBOMArgumentErrors(t *testing.T) {
	for _, args := range [][]string{{"sbom"}, {"sbom", "one"}, {"sbom", "one", "two", "three"}} {
		if err := run(args, &bytes.Buffer{}); err == nil {
			t.Fatal("expected argument error")
		}
	}
}
