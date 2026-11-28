package cyclonedx

import "github.com/rin2yh/circe/internal/sbom/dependency"

type Parser struct{}

func (p Parser) Parse(data []byte) (map[string]dependency.Component, error) {
	doc, err := p.parseDocument(data)
	if err != nil {
		return nil, err
	}
	components := make(map[string]dependency.Component)
	if err := collectComponents(doc.Components, components); err != nil {
		return nil, err
	}
	return components, nil
}
