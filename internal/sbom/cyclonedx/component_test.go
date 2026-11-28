package cyclonedx

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/rin2yh/circe/internal/sbom/dependency"
)

func TestNormalizeComponent(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input bomComponent
		want  dependency.Component
	}{
		{"PURL-only version is used as a production version", bomComponent{PURL: "pkg:npm/lib@2"}, dependency.Component{Version: "2", Type: "deps"}},
		{"percent-encoded PURL version is decoded without qualifiers or subpath", bomComponent{PURL: "pkg:npm/lib@2%2Bbuild?arch=x#src"}, dependency.Component{Version: "2+build", Type: "deps"}},
		{"explicit version takes precedence over the PURL version", bomComponent{Version: "3", PURL: "pkg:npm/lib@2"}, dependency.Component{Version: "3", Type: "deps"}},
		{"missing component and PURL versions leave the version empty", bomComponent{}, dependency.Component{Type: "deps"}},
		{"excluded scope produces a development dependency", bomComponent{Version: "1", Scope: "excluded"}, dependency.Component{Version: "1", Type: "deps-dev"}},
		{"required scope produces a production dependency", bomComponent{Version: "1", Scope: "required"}, dependency.Component{Version: "1", Type: "deps"}},
		{"optional scope produces a production dependency", bomComponent{Version: "1", Scope: "optional"}, dependency.Component{Version: "1", Type: "deps"}},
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
		before, after bomComponent
		wantEqual     bool
	}{
		{"PURL version changes preserve identity with qualifiers and subpath", bomComponent{PURL: "pkg:npm/lib@1?arch=x#src"}, bomComponent{PURL: "pkg:npm/lib@2?arch=x#src"}, true},
		{"different PURL qualifiers produce distinct identities", bomComponent{PURL: "pkg:npm/lib@1?arch=x"}, bomComponent{PURL: "pkg:npm/lib@1?arch=y"}, false},
		{"different PURL subpaths produce distinct identities", bomComponent{PURL: "pkg:npm/lib@1#src"}, bomComponent{PURL: "pkg:npm/lib@1#dist"}, false},
		{"slashes in different fallback fields produce distinct identities", bomComponent{Type: "library", Group: "a/b", Name: "c"}, bomComponent{Type: "library", Group: "a", Name: "b/c"}, false},
		{"different fallback types produce distinct identities", bomComponent{Type: "library", Name: "lib"}, bomComponent{Type: "application", Name: "lib"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := deriveComponentIdentity(tc.before) == deriveComponentIdentity(tc.after)
			if diff := cmp.Diff(tc.wantEqual, got); diff != "" {
				t.Fatalf("identity equality mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestCollectComponentsRejectsInvalidComponents(t *testing.T) {
	for _, tc := range []struct {
		name      string
		input     []bomComponent
		wantError string
	}{
		{"component without a name returns a required name error", []bomComponent{{}}, "component name is required"},
		{"unknown scope returns an invalid scope error", []bomComponent{{Name: "a", Scope: "development"}}, "invalid scope"},
		{"duplicate identities return a duplicate identity error", []bomComponent{{Name: "a"}, {Name: "a"}}, "duplicate component identity"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := collectComponents(tc.input, make(map[string]dependency.Component))
			if err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("expected error containing %q, got %v", tc.wantError, err)
			}
		})
	}
}
