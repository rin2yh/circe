package cyclonedx

import (
	"encoding/xml"
	"errors"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestParserParseIgnoresUTF8ByteOrderMark(t *testing.T) {
	want := []Component{{Type: "library", Name: "lib", Version: "1"}}
	for _, tc := range []struct {
		name, input string
	}{
		{"JSON after a byte order mark is decoded as JSON", "\xef\xbb\xbf" + `{"bomFormat":"CycloneDX","specVersion":"1.6","components":[{"type":"library","name":"lib","version":"1"}]}`},
		{"XML after a byte order mark is decoded as XML", "\xef\xbb\xbf" + `<bom xmlns="http://cyclonedx.org/schema/bom/1.6"><components><component type="library"><name>lib</name><version>1</version></component></components></bom>`},
		{"XML after a byte order mark and whitespace is decoded as XML", "\xef\xbb\xbf\n" + `<bom xmlns="http://cyclonedx.org/schema/bom/1.6"><components><component type="library"><name>lib</name><version>1</version></component></components></bom>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := (Parser{}).Parse([]byte(tc.input))
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(want, doc.Components); diff != "" {
				t.Fatalf("components mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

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
