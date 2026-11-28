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

func TestCompareComponent(t *testing.T) {
	for _, tc := range []struct {
		name          string
		before, after bomComponent
		want          change
	}{
		{
			name:  "adding an optional dependency reports a production addition",
			after: bomComponent{Name: "lib", Scope: "optional"},
			want:  change{Name: "lib", Type: "deps", After: &bomComponentVersion{Type: "deps"}},
		},
		{
			name:   "removing a production dependency reports a production removal",
			before: bomComponent{Name: "lib"},
			want:   change{Name: "lib", Type: "deps", Before: &bomComponentVersion{Type: "deps"}},
		},
		{
			name:   "promoting an excluded dependency reports a production change",
			before: bomComponent{Name: "lib", Scope: "excluded"},
			after:  bomComponent{Name: "lib"},
			want:   change{Name: "lib", Type: "deps", Before: &bomComponentVersion{Type: "deps-dev"}, After: &bomComponentVersion{Type: "deps"}},
		},
		{
			name:   "demoting a production dependency still reports a production change",
			before: bomComponent{Name: "lib"},
			after:  bomComponent{Name: "lib", Scope: "excluded"},
			want:   change{Name: "lib", Type: "deps", Before: &bomComponentVersion{Type: "deps"}, After: &bomComponentVersion{Type: "deps-dev"}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, changed := compareComponent(tc.before, tc.after)
			if !changed {
				t.Fatal("expected a dependency change")
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Fatalf("change mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
