package sbom_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/rin2yh/circe/internal/sbom"
)

func assertGolden(t *testing.T, path, got string) {
	t.Helper()
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(string(want), got); diff != "" {
		t.Fatalf("output differs from %s (-want +got):\n%s", path, diff)
	}
}

func findFixture(t *testing.T, dir, name string) string {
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
	for _, tc := range []struct {
		name, directory string
	}{
		{"identical dependencies produce no changes and no recommendation", "unchanged"},
		{"production version update recommends a release", "production-update"},
		{"excluded dependency version update reports deps-dev without a recommendation", "development-update"},
		{"XML and JSON inputs report an excluded dependency update without a recommendation", "xml-json"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join("testdata", tc.directory)
			before, after := findFixture(t, dir, "before"), findFixture(t, dir, "after")
			for _, format := range []string{"txt", "json"} {
				t.Run(format, func(t *testing.T) {
					var out bytes.Buffer
					if err := sbom.Run(before, after, format == "json", &out); err != nil {
						t.Fatal(err)
					}
					assertGolden(t, filepath.Join(dir, "output."+format+".golden"), out.String())
				})
			}
		})
	}
}

func TestSBOMErrorGolden(t *testing.T) {
	for _, tc := range []struct {
		name, directory string
	}{
		{"malformed JSON returns a JSON decoding error", "malformed-json"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join("testdata/errors", tc.directory)
			input := findFixture(t, dir, "input")
			var out bytes.Buffer
			err := sbom.Run(input, "testdata/unchanged/after.json", false, &out)
			if err == nil {
				t.Fatal("expected error")
			}
			if out.Len() != 0 {
				t.Fatalf("unexpected output on error: %s", out.String())
			}
			assertGolden(t, filepath.Join(dir, "error.golden"), strings.ReplaceAll(err.Error(), input, "<input>")+"\n")
		})
	}
}
