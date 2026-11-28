package sbom

import (
	"fmt"
	"os"

	"github.com/rin2yh/circe/internal/cyclonedx"
)

func readBOM(path string) (map[string]component, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	doc, err := (cyclonedx.Parser{}).Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	components := make(map[string]component)
	if err := collectComponents(doc.Components, components); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return components, nil
}
