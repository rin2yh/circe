package cyclonedx

import (
	"encoding/xml"
	"errors"
	"strings"
	"testing"
)

func TestParserParseRejectsInvalidHeaders(t *testing.T) {
	for _, tc := range []struct {
		name, input, wantError string
	}{
		{"null JSON returns a missing CycloneDX header error", `null`, "expected bomFormat CycloneDX and specVersion"},
		{"empty JSON object returns a missing CycloneDX header error", `{}`, "expected bomFormat CycloneDX and specVersion"},
		{"SPDX format returns an unsupported BOM format error", `{"bomFormat":"SPDX","specVersion":"1.6"}`, "expected bomFormat CycloneDX and specVersion"},
		{"XML without a CycloneDX namespace returns an invalid BOM error", `<bom/>`, "expected a CycloneDX XML BOM"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := (Parser{}).parseDocument([]byte(tc.input))
			if err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("expected error containing %q, got %v", tc.wantError, err)
			}
		})
	}
}

func TestParserParseUnclosedXMLPreservesSyntaxError(t *testing.T) {
	_, err := (Parser{}).parseDocument([]byte(`<bom xmlns="http://cyclonedx.org/schema/bom/1.6">`))
	var syntaxError *xml.SyntaxError
	if !errors.As(err, &syntaxError) {
		t.Fatalf("expected XML syntax error, got %v", err)
	}
}
