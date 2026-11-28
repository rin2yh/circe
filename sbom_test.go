package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func assertSBOMGolden(t *testing.T, path, got string) {
	t.Helper()
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Fatalf("output differs from %s\nwant:\n%s\ngot:\n%s", path, want, got)
	}
}

func sbomFixture(t *testing.T, dir, name string) string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(dir, name+".*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 1 {
		t.Fatalf("expected one %s fixture in %s, found %d", name, dir, len(paths))
	}
	return paths[0]
}

func TestSBOMGolden(t *testing.T) {
	dirs, err := os.ReadDir("testdata/sbom")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range dirs {
		if !entry.IsDir() || entry.Name() == "errors" {
			continue
		}
		t.Run(entry.Name(), func(t *testing.T) {
			dir := filepath.Join("testdata/sbom", entry.Name())
			before, after := sbomFixture(t, dir, "before"), sbomFixture(t, dir, "after")
			for _, format := range []string{"txt", "json"} {
				t.Run(format, func(t *testing.T) {
					args := []string{"sbom", before, after}
					if format == "json" {
						args = append(args, "--json")
					}
					var out bytes.Buffer
					if err := run(args, &out); err != nil {
						t.Fatal(err)
					}
					assertSBOMGolden(t, filepath.Join(dir, "output."+format+".golden"), out.String())
				})
			}
		})
	}
}

func TestSBOMErrorGolden(t *testing.T) {
	dirs, err := os.ReadDir("testdata/sbom/errors")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range dirs {
		t.Run(entry.Name(), func(t *testing.T) {
			dir := filepath.Join("testdata/sbom/errors", entry.Name())
			input := sbomFixture(t, dir, "input")
			var out bytes.Buffer
			err := run([]string{"sbom", input, "testdata/sbom/unchanged/after.json"}, &out)
			if err == nil {
				t.Fatal("expected error")
			}
			if out.Len() != 0 {
				t.Fatalf("unexpected output on error: %s", out.String())
			}
			assertSBOMGolden(t, filepath.Join(dir, "error.golden"), strings.ReplaceAll(err.Error(), input, "<input>")+"\n")
		})
	}
}

func TestSBOMArgumentErrors(t *testing.T) {
	if _, err := readBOM(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("expected missing file error")
	}
	for _, args := range [][]string{{"sbom"}, {"sbom", "one"}, {"sbom", "one", "two", "three"}} {
		if err := run(args, &bytes.Buffer{}); err == nil {
			t.Fatal("expected argument error")
		}
	}
}
