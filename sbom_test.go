package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeBOM(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "bom")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestSBOMComparison(t *testing.T) {
	for _, tc := range []struct {
		name, before, after string
		recommended         bool
		count               int
	}{
		{"unchanged", `[{"name":"lib","version":"1"}]`, `[{"name":"lib","version":"1"}]`, false, 0},
		{"production update", `[{"name":"lib","version":"1","purl":"pkg:npm/lib@1"}]`, `[{"name":"lib","version":"2","purl":"pkg:npm/lib@2"}]`, true, 1},
		{"development update", `[{"name":"lib","version":"1","scope":"excluded"}]`, `[{"name":"lib","version":"2","scope":"excluded"}]`, false, 1},
		{"addition", `[]`, `[{"name":"lib","scope":"optional"}]`, true, 1},
		{"removal", `[{"name":"lib"}]`, `[]`, true, 1},
		{"promotion", `[{"name":"lib","scope":"excluded"}]`, `[{"name":"lib"}]`, true, 1},
		{"demotion", `[{"name":"lib"}]`, `[{"name":"lib","scope":"excluded"}]`, true, 1},
		{"nested", `[]`, `[{"name":"parent","components":[{"name":"child","scope":"excluded"}]}]`, true, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wrap := func(s string) string { return `{"bomFormat":"CycloneDX","specVersion":"1.6","components":` + s + `}` }
			before, after := writeBOM(t, wrap(tc.before)), writeBOM(t, wrap(tc.after))
			var out bytes.Buffer
			if err := run([]string{"sbom", before, after, "--json"}, &out); err != nil {
				t.Fatal(err)
			}
			var result sbomResult
			if err := json.Unmarshal(out.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if result.Recommended != tc.recommended || len(result.Changes) != tc.count {
				t.Fatalf("unexpected result: %s", out.String())
			}
			out.Reset()
			if err := run([]string{"sbom", before, after}, &out); err != nil {
				t.Fatal(err)
			}
			want := "No release recommended.\n"
			if tc.recommended {
				want = "Release recommended.\n"
			}
			if !strings.HasSuffix(out.String(), want) {
				t.Fatalf("unexpected output: %s", out.String())
			}
		})
	}
}

func TestSBOMXMLAndJSON(t *testing.T) {
	before := writeBOM(t, `<bom xmlns="http://cyclonedx.org/schema/bom/1.6"><components><component type="library"><name>lib</name><version>1</version><scope>excluded</scope></component></components></bom>`)
	after := writeBOM(t, `{"bomFormat":"CycloneDX","specVersion":"1.6","components":[{"type":"library","name":"lib","version":"2","scope":"excluded"}]}`)
	result, err := compareBOMs(before, after)
	if err != nil {
		t.Fatal(err)
	}
	if result.Recommended || len(result.Changes) != 1 || result.Changes[0].Before.Version != "1" || result.Changes[0].After.Version != "2" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestSBOMErrors(t *testing.T) {
	for _, body := range []string{`{`, `null`, `{}`, `{"bomFormat":"SPDX","specVersion":"1.6"}`, `<bom/>`, `<bom xmlns="http://cyclonedx.org/schema/bom/1.6">`, `{"bomFormat":"CycloneDX","specVersion":"1.6","components":[{}]}`, `{"bomFormat":"CycloneDX","specVersion":"1.6","components":[{"name":"a","scope":"development"}]}`, `{"bomFormat":"CycloneDX","specVersion":"1.6","components":[{"name":"a"},{"name":"a"}]}`} {
		t.Run(body, func(t *testing.T) {
			if _, err := readBOM(writeBOM(t, body)); err == nil {
				t.Fatal("expected error")
			}
		})
	}
	if _, err := readBOM(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("expected missing file error")
	}
	for _, args := range [][]string{{"sbom"}, {"sbom", "one"}, {"sbom", "one", "two", "three"}} {
		if err := run(args, &bytes.Buffer{}); err == nil {
			t.Fatal("expected argument error")
		}
	}
}

func TestSBOMIdentityAndOrdering(t *testing.T) {
	before := writeBOM(t, `{"bomFormat":"CycloneDX","specVersion":"1.6","metadata":{"component":{"name":"app","version":"1"}},"components":[{"name":"z","version":"1","purl":"pkg:npm/z@1?arch=x#src"},{"name":"a","group":"one","version":"1"},{"name":"a","group":"two","version":"1"}]}`)
	after := writeBOM(t, `{"bomFormat":"CycloneDX","specVersion":"1.6","metadata":{"component":{"name":"app","version":"2"}},"components":[{"name":"a","group":"two","version":"2"},{"name":"z","version":"2","purl":"pkg:npm/z@2?arch=x#src"},{"name":"a","group":"one","version":"1"}]}`)
	result, err := compareBOMs(before, after)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Changes) != 2 || result.Changes[0].Name != "two/a" || result.Changes[1].Name != "z" || result.Changes[1].Before == nil || result.Changes[1].After == nil {
		t.Fatalf("unexpected changes: %+v", result.Changes)
	}
	// Document version and component ordering do not influence the comparison.
	same := writeBOM(t, `{"bomFormat":"CycloneDX","specVersion":"1.6","components":[{"name":"a","group":"two","version":"1"},{"name":"z","version":"1","purl":"pkg:npm/z@1?arch=x#src"},{"name":"a","group":"one","version":"1"}]}`)
	result, err = compareBOMs(before, same)
	if err != nil || len(result.Changes) != 0 {
		t.Fatalf("unexpected result: %+v, %v", result, err)
	}
}
