package sbom

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestDecodeBOMErrorGolden(t *testing.T) {
	for _, tc := range []struct{ name, directory string }{
		{"null JSON returns a missing CycloneDX header error", "null"},
		{"empty JSON object returns a missing CycloneDX header error", "empty-object"},
		{"SPDX format returns an unsupported BOM format error", "wrong-format"},
		{"XML without a CycloneDX namespace returns an invalid BOM error", "wrong-xml-namespace"},
		{"unclosed XML returns an XML decoding error", "malformed-xml"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join("testdata/errors", tc.directory)
			paths, err := filepath.Glob(filepath.Join(dir, "input.*"))
			if err != nil {
				t.Fatal(err)
			}
			if len(paths) != 1 {
				t.Fatalf("expected one input fixture, got %d", len(paths))
			}
			data, err := os.ReadFile(paths[0])
			if err != nil {
				t.Fatal(err)
			}
			_, err = decodeBOM(data)
			if err == nil {
				t.Fatal("expected error")
			}
			want, readErr := os.ReadFile(filepath.Join(dir, "error.golden"))
			if readErr != nil {
				t.Fatal(readErr)
			}
			if diff := cmp.Diff(string(want), err.Error()+"\n"); diff != "" {
				t.Fatalf("error mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
