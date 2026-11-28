package sbom

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestCollectComponentsErrorGolden(t *testing.T) {
	for _, tc := range []struct{ name, directory string }{
		{"component without a name returns a required name error", "missing-name"},
		{"unknown component scope returns an invalid scope error", "invalid-scope"},
		{"duplicate component identities return a duplicate identity error", "duplicate-identity"},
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
			doc, err := decodeBOM(data)
			if err != nil {
				t.Fatal(err)
			}
			err = collectComponents(doc.Components, make(map[string]bomComponent))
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
