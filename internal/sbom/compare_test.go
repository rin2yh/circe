package sbom

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestCompareBOMsGolden(t *testing.T) {
	for _, tc := range []struct{ name, directory string }{
		{"PURL-only version update recommends a release", "purl-only-version"},
		{"encoded PURL versions are decoded while qualifiers and subpaths preserve identity", "purl-encoded-version"},
		{"explicit component version overrides PURL versions and produces no changes", "explicit-version-precedence"},
		{"distinct slash-containing fallback identities coexist and report only the updated component", "fallback-identities-coexist"},
		{"replacing slash-containing fallback identities reports an addition and a removal", "fallback-identity-replacement"},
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
			got, err := compareBOMs(filepath.Join(dir, "before.json"), filepath.Join(dir, "after.json"))
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filepath.Join(dir, "output.json.golden"))
			if err != nil {
				t.Fatal(err)
			}
			var want result
			if err := json.Unmarshal(data, &want); err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Fatalf("result mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
