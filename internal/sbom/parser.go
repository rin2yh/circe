package sbom

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"strings"
)

type parser struct{}

type bomDocument struct {
	XMLName     xml.Name       `json:"-"`
	Format      string         `json:"bomFormat"`
	SpecVersion string         `json:"specVersion" xml:"-"`
	Components  []bomComponent `json:"components" xml:"components>component"`
}

func (p parser) parse(data []byte) (bomDocument, error) {
	data = bytes.TrimSpace(data)
	if len(data) > 0 && data[0] == '<' {
		return p.parseXML(data)
	}
	return p.parseJSON(data)
}

func (parser) parseXML(data []byte) (bomDocument, error) {
	var doc bomDocument
	if err := xml.Unmarshal(data, &doc); err != nil {
		return doc, fmt.Errorf("decode CycloneDX XML: %w", err)
	}
	if doc.XMLName.Local != "bom" || !strings.HasPrefix(doc.XMLName.Space, "http://cyclonedx.org/schema/bom/1.") {
		return doc, fmt.Errorf("expected a CycloneDX XML BOM")
	}
	return doc, nil
}

func (parser) parseJSON(data []byte) (bomDocument, error) {
	var doc bomDocument
	if err := json.Unmarshal(data, &doc); err != nil {
		return doc, fmt.Errorf("decode CycloneDX JSON: %w", err)
	}
	if doc.Format != "CycloneDX" || doc.SpecVersion == "" {
		return doc, fmt.Errorf("expected bomFormat CycloneDX and specVersion")
	}
	return doc, nil
}
