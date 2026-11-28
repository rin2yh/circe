package sbom

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
	"strings"
)

type bomDocument struct {
	XMLName     xml.Name       `json:"-"`
	Format      string         `json:"bomFormat"`
	SpecVersion string         `json:"specVersion" xml:"-"`
	Components  []bomComponent `json:"components" xml:"components>component"`
}

func readBOM(path string) (map[string]bomComponent, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	doc, err := decodeBOM(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	components := make(map[string]bomComponent)
	if err := collectComponents(doc.Components, components); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return components, nil
}

func decodeBOM(data []byte) (bomDocument, error) {
	data = bytes.TrimSpace(data)
	if len(data) > 0 && data[0] == '<' {
		return decodeXMLBOM(data)
	}
	return decodeJSONBOM(data)
}

func decodeXMLBOM(data []byte) (bomDocument, error) {
	var doc bomDocument
	if err := xml.Unmarshal(data, &doc); err != nil {
		return doc, fmt.Errorf("decode CycloneDX XML: %w", err)
	}
	if doc.XMLName.Local != "bom" || !strings.HasPrefix(doc.XMLName.Space, "http://cyclonedx.org/schema/bom/1.") {
		return doc, fmt.Errorf("expected a CycloneDX XML BOM")
	}
	return doc, nil
}

func decodeJSONBOM(data []byte) (bomDocument, error) {
	var doc bomDocument
	if err := json.Unmarshal(data, &doc); err != nil {
		return doc, fmt.Errorf("decode CycloneDX JSON: %w", err)
	}
	if doc.Format != "CycloneDX" || doc.SpecVersion == "" {
		return doc, fmt.Errorf("expected bomFormat CycloneDX and specVersion")
	}
	return doc, nil
}
