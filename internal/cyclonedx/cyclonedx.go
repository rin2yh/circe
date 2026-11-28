package cyclonedx

import "encoding/xml"

type Parser struct{}

type Component struct {
	Type       string      `json:"type" xml:"type,attr"`
	Group      string      `json:"group" xml:"group"`
	Name       string      `json:"name" xml:"name"`
	Version    string      `json:"version" xml:"version"`
	PURL       string      `json:"purl" xml:"purl"`
	Scope      string      `json:"scope" xml:"scope"`
	Components []Component `json:"components" xml:"components>component"`
}

type Document struct {
	XMLName     xml.Name    `json:"-"`
	Format      string      `json:"bomFormat"`
	SpecVersion string      `json:"specVersion" xml:"-"`
	Components  []Component `json:"components" xml:"components>component"`
}

func (p Parser) Parse(data []byte) (Document, error) {
	doc, err := p.parseDocument(data)
	if err != nil {
		return Document{}, err
	}
	if err := validateComponents(doc.Components); err != nil {
		return Document{}, err
	}
	return doc, nil
}
