package sbom

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/rin2yh/circe/internal/cyclonedx"
)

func TestNormalizeComponent(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input cyclonedx.Component
		want  component
	}{
		{"PURL-only version is used as a production version", cyclonedx.Component{PURL: "pkg:npm/lib@2"}, component{Version: "2", Type: "deps"}},
		{"percent-encoded PURL version is decoded without qualifiers or subpath", cyclonedx.Component{PURL: "pkg:npm/lib@2%2Bbuild?arch=x#src"}, component{Version: "2+build", Type: "deps"}},
		{"explicit version takes precedence over the PURL version", cyclonedx.Component{Version: "3", PURL: "pkg:npm/lib@2"}, component{Version: "3", Type: "deps"}},
		{"missing component and PURL versions leave the version empty", cyclonedx.Component{}, component{Type: "deps"}},
		{"excluded scope produces a development dependency", cyclonedx.Component{Version: "1", Scope: "excluded"}, component{Version: "1", Type: "deps-dev"}},
		{"required scope produces a production dependency", cyclonedx.Component{Version: "1", Scope: "required"}, component{Version: "1", Type: "deps"}},
		{"optional scope produces a production dependency", cyclonedx.Component{Version: "1", Scope: "optional"}, component{Version: "1", Type: "deps"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if diff := cmp.Diff(tc.want, normalizeComponent(tc.input)); diff != "" {
				t.Fatalf("version mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDeriveComponentIdentity(t *testing.T) {
	for _, tc := range []struct {
		name          string
		before, after cyclonedx.Component
		wantEqual     bool
	}{
		{"PURL version changes preserve identity with qualifiers and subpath", cyclonedx.Component{PURL: "pkg:npm/lib@1?arch=x#src"}, cyclonedx.Component{PURL: "pkg:npm/lib@2?arch=x#src"}, true},
		{"different PURL qualifiers produce distinct identities", cyclonedx.Component{PURL: "pkg:npm/lib@1?arch=x"}, cyclonedx.Component{PURL: "pkg:npm/lib@1?arch=y"}, false},
		{"different PURL subpaths produce distinct identities", cyclonedx.Component{PURL: "pkg:npm/lib@1#src"}, cyclonedx.Component{PURL: "pkg:npm/lib@1#dist"}, false},
		{"slashes in different fallback fields produce distinct identities", cyclonedx.Component{Type: "library", Group: "a/b", Name: "c"}, cyclonedx.Component{Type: "library", Group: "a", Name: "b/c"}, false},
		{"different fallback types produce distinct identities", cyclonedx.Component{Type: "library", Name: "lib"}, cyclonedx.Component{Type: "application", Name: "lib"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := deriveComponentIdentity(tc.before) == deriveComponentIdentity(tc.after)
			if diff := cmp.Diff(tc.wantEqual, got); diff != "" {
				t.Fatalf("identity equality mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestCollectComponentsRejectsDuplicateIdentities(t *testing.T) {
	input := []cyclonedx.Component{{Name: "a"}, {Name: "a"}}
	err := collectComponents(input, make(map[string]component))
	if err == nil || !strings.Contains(err.Error(), "duplicate component identity") {
		t.Fatalf("expected duplicate identity error, got %v", err)
	}
}
