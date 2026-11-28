package sbom

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func assertGolden(t *testing.T, path, got string) {
	t.Helper()
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Fatalf("output differs from %s\nwant:\n%s\ngot:\n%s", path, want, got)
	}
}

func fixture(t *testing.T, dir, name string) string {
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
		{"adding an optional dependency recommends a release", "addition"},
		{"removing a production dependency recommends a release", "removal"},
		{"changing excluded scope to required recommends a release", "promotion"},
		{"changing required scope to excluded recommends a release", "demotion"},
		{"adding nested dependencies reports parent and child and recommends a release", "nested"},
		{"XML and JSON inputs report an excluded dependency update without a recommendation", "xml-json"},
		{"group and qualified PURL identities report two updates in identity order and recommend a release", "identity-ordering"},
		{"metadata and component order changes produce no changes and no recommendation", "metadata-and-order-ignored"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join("testdata", tc.directory)
			before, after := fixture(t, dir, "before"), fixture(t, dir, "after")
			for _, format := range []string{"txt", "json"} {
				t.Run(format, func(t *testing.T) {
					var out bytes.Buffer
					if err := Run(before, after, format == "json", &out); err != nil {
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
		{"null JSON returns a missing CycloneDX header error", "null"},
		{"empty JSON object returns a missing CycloneDX header error", "empty-object"},
		{"SPDX format returns an unsupported BOM format error", "wrong-format"},
		{"XML without a CycloneDX namespace returns an invalid BOM error", "wrong-xml-namespace"},
		{"unclosed XML returns an XML decoding error", "malformed-xml"},
		{"component without a name returns a required name error", "missing-name"},
		{"unknown component scope returns an invalid scope error", "invalid-scope"},
		{"duplicate component identities return a duplicate identity error", "duplicate-identity"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join("testdata/errors", tc.directory)
			input := fixture(t, dir, "input")
			var out bytes.Buffer
			err := Run(input, "testdata/unchanged/after.json", false, &out)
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

func TestMissingFileReturnsReadError(t *testing.T) {
	if _, err := readBOM(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("expected missing file error")
	}
}
