package sbom

import (
	"fmt"
	"os"
)

func readBOM(path string) (map[string]bomComponent, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	doc, err := (parser{}).parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	components := make(map[string]bomComponent)
	if err := collectComponents(doc.Components, components); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return components, nil
}
