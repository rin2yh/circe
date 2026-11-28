package sbom

import (
	"fmt"
	"os"

	"github.com/rin2yh/circe/internal/sbom/cyclonedx"
	"github.com/rin2yh/circe/internal/sbom/dependency"
)

func readBOM(path string) (map[string]dependency.Component, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	components, err := (cyclonedx.Parser{}).Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return components, nil
}
