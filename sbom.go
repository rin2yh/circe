package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

type bomComponent struct {
	Type       string         `json:"type" xml:"type,attr"`
	Group      string         `json:"group" xml:"group"`
	Name       string         `json:"name" xml:"name"`
	Version    string         `json:"version" xml:"version"`
	PURL       string         `json:"purl" xml:"purl"`
	Scope      string         `json:"scope" xml:"scope"`
	Components []bomComponent `json:"components" xml:"components>component"`
}

type sbomChange struct {
	Name   string               `json:"name"`
	Type   string               `json:"type"`
	Before *bomComponentVersion `json:"before"`
	After  *bomComponentVersion `json:"after"`
}

type bomComponentVersion struct {
	Version string `json:"version"`
	Type    string `json:"type"`
}

type sbomResult struct {
	Recommended bool         `json:"recommended"`
	Changes     []sbomChange `json:"changes"`
}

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

func collectComponents(items []bomComponent, components map[string]bomComponent) error {
	for _, component := range items {
		if err := validateComponent(component); err != nil {
			return err
		}
		key := componentIdentity(component)
		if _, exists := components[key]; exists {
			return fmt.Errorf("duplicate component identity %q", key)
		}
		components[key] = component
		if err := collectComponents(component.Components, components); err != nil {
			return err
		}
	}
	return nil
}

func validateComponent(component bomComponent) error {
	if component.Name == "" {
		return fmt.Errorf("component name is required")
	}
	switch component.Scope {
	case "", "required", "optional", "excluded":
		return nil
	default:
		return fmt.Errorf("invalid scope %q for %s", component.Scope, component.Name)
	}
}

func componentIdentity(component bomComponent) string {
	if component.PURL == "" {
		return component.Type + ":" + component.Group + "/" + component.Name
	}
	// Keep qualifiers and subpaths as part of identity, but ignore version.
	purl, suffix := component.PURL, ""
	if index := strings.IndexAny(purl, "?#"); index >= 0 {
		purl, suffix = purl[:index], purl[index:]
	}
	if at := strings.LastIndex(purl, "@"); at > strings.LastIndex(purl, "/") {
		purl = purl[:at]
	}
	return purl + suffix
}

func componentVersion(c bomComponent) *bomComponentVersion {
	kind := "deps"
	if c.Scope == "excluded" {
		kind = "deps-dev"
	}
	return &bomComponentVersion{Version: c.Version, Type: kind}
}

func compareBOMs(beforePath, afterPath string) (sbomResult, error) {
	result := sbomResult{Changes: make([]sbomChange, 0)}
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

func compareComponents(before, after map[string]bomComponent) sbomResult {
	result := sbomResult{Changes: make([]sbomChange, 0)}
	for _, key := range sortedComponentKeys(before, after) {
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

func sortedComponentKeys(before, after map[string]bomComponent) []string {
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

// A zero component represents an absent dependency; input components require names.
func compareComponent(before, after bomComponent) (sbomChange, bool) {
	var oldVersion, newVersion *bomComponentVersion
	if before.Name != "" {
		oldVersion = componentVersion(before)
	}
	if after.Name != "" {
		newVersion = componentVersion(after)
	}
	if oldVersion != nil && newVersion != nil && *oldVersion == *newVersion {
		return sbomChange{}, false
	}
	component := after
	if component.Name == "" {
		component = before
	}
	name := component.Name
	if component.Group != "" {
		name = component.Group + "/" + name
	}
	kind := "deps-dev"
	if (oldVersion != nil && oldVersion.Type == "deps") || (newVersion != nil && newVersion.Type == "deps") {
		kind = "deps"
	}
	return sbomChange{Name: name, Type: kind, Before: oldVersion, After: newVersion}, true
}

func runSBOM(before, after string, jsonOutput bool, out io.Writer) error {
	result, err := compareBOMs(before, after)
	if err != nil {
		return err
	}
	if jsonOutput {
		encoder := json.NewEncoder(out)
		encoder.SetIndent("", "  ")
		return encoder.Encode(result)
	}
	return writeSBOMText(out, result)
}

func writeSBOMText(out io.Writer, result sbomResult) error {
	for _, c := range result.Changes {
		if _, err := fmt.Fprintf(out, "%s  %s  %s -> %s\n", c.Type, c.Name, formatComponentVersion(c.Before), formatComponentVersion(c.After)); err != nil {
			return err
		}
	}
	if len(result.Changes) > 0 {
		if _, err := fmt.Fprintln(out); err != nil {
			return err
		}
	}
	message := "No release recommended."
	if result.Recommended {
		message = "Release recommended."
	}
	_, err := fmt.Fprintln(out, message)
	return err
}

func formatComponentVersion(version *bomComponentVersion) string {
	if version == nil {
		return "(absent)"
	}
	return version.Version + " (" + version.Type + ")"
}
