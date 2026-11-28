package sbom

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestCompareBOMsGolden(t *testing.T) {
	for _, tc := range []struct{ name, directory string }{
		{"adding an optional dependency recommends a release", "addition"},
		{"removing a production dependency recommends a release", "removal"},
		{"changing excluded scope to required recommends a release", "promotion"},
		{"changing required scope to excluded recommends a release", "demotion"},
		{"adding nested dependencies reports parent and child and recommends a release", "nested"},
		{"group and qualified PURL identities report two updates in identity order and recommend a release", "identity-ordering"},
		{"metadata and component order changes produce no changes and no recommendation", "metadata-and-order-ignored"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join("testdata", tc.directory)
			result, err := compareBOMs(filepath.Join(dir, "before.json"), filepath.Join(dir, "after.json"))
			if err != nil {
				t.Fatal(err)
			}
			got, err := json.MarshalIndent(result, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			want, err := os.ReadFile(filepath.Join(dir, "output.json.golden"))
			if err != nil {
				t.Fatal(err)
			}
			if string(got)+"\n" != string(want) {
				t.Fatalf("want:\n%s\ngot:\n%s", want, got)
			}
		})
	}
}
