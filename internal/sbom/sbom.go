package sbom

import (
	"encoding/json"
	"io"
)

func Run(before, after string, jsonOutput bool, out io.Writer) error {
	result, err := compareBOMs(before, after)
	if err != nil {
		return err
	}
	if jsonOutput {
		encoder := json.NewEncoder(out)
		encoder.SetIndent("", "  ")
		return encoder.Encode(result)
	}
	return writeText(out, result)
}
