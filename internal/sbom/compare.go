package sbom

import (
	"sort"

	"github.com/rin2yh/circe/internal/sbom/dependency"
)

type componentVersion struct {
	Version string `json:"version"`
	Type    string `json:"type"`
}

type change struct {
	Name   string            `json:"name"`
	Type   string            `json:"type"`
	Before *componentVersion `json:"before"`
	After  *componentVersion `json:"after"`
}

type result struct {
	Recommended bool     `json:"recommended"`
	Changes     []change `json:"changes"`
}

func compareBOMs(beforePath, afterPath string) (result, error) {
	result := result{Changes: make([]change, 0)}
	before, err := readBOM(beforePath)
	if err != nil {
		return result, err
	}
	after, err := readBOM(afterPath)
	if err != nil {
		return result, err
	}
	return compareComponents(before, after), nil
}

func compareComponents(before, after map[string]dependency.Component) result {
	result := result{Changes: make([]change, 0)}
	for _, key := range collectSortedComponentKeys(before, after) {
		change, changed := compareComponent(before[key], after[key])
		if !changed {
			continue
		}
		result.Changes = append(result.Changes, change)
		if change.Type == "deps" {
			result.Recommended = true
		}
	}
	return result
}

func collectSortedComponentKeys(before, after map[string]dependency.Component) []string {
	keys := make(map[string]bool)
	for key := range before {
		keys[key] = true
	}
	for key := range after {
		keys[key] = true
	}
	ordered := make([]string, 0, len(keys))
	for key := range keys {
		ordered = append(ordered, key)
	}
	sort.Strings(ordered)
	return ordered
}

func compareComponent(before, after dependency.Component) (change, bool) {
	var oldVersion, newVersion *componentVersion
	if before.Name != "" {
		oldVersion = &componentVersion{Version: before.Version, Type: before.Type}
	}
	if after.Name != "" {
		newVersion = &componentVersion{Version: after.Version, Type: after.Type}
	}
	if oldVersion != nil && newVersion != nil && *oldVersion == *newVersion {
		return change{}, false
	}
	component := after
	if component.Name == "" {
		component = before
	}
	kind := "deps-dev"
	if (oldVersion != nil && oldVersion.Type == "deps") || (newVersion != nil && newVersion.Type == "deps") {
		kind = "deps"
	}
	return change{Name: component.Name, Type: kind, Before: oldVersion, After: newVersion}, true
}
