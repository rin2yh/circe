package cyclonedx

import (
	"strings"
	"testing"
)

func TestValidateComponentsRejectsInvalidComponents(t *testing.T) {
	for _, tc := range []struct {
		name      string
		input     []Component
		wantError string
	}{
		{"component without a name returns a required name error", []Component{{}}, "component name is required"},
		{"unknown scope returns an invalid scope error", []Component{{Name: "a", Scope: "development"}}, "invalid scope"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validateComponents(tc.input)
			if err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("expected error containing %q, got %v", tc.wantError, err)
			}
		})
	}
}
