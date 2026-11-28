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

func readBOM(path string) (map[string]bomComponent, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc struct {
		XMLName     xml.Name       `json:"-"`
		Format      string         `json:"bomFormat"`
		SpecVersion string         `json:"specVersion" xml:"-"`
		Components  []bomComponent `json:"components" xml:"components>component"`
	}
	data = bytes.TrimSpace(data)
	if len(data) > 0 && data[0] == '<' {
		if err := xml.Unmarshal(data, &doc); err != nil {
			return nil, fmt.Errorf("%s: decode CycloneDX XML: %w", path, err)
		}
		if doc.XMLName.Local != "bom" || !strings.HasPrefix(doc.XMLName.Space, "http://cyclonedx.org/schema/bom/1.") {
			return nil, fmt.Errorf("%s: expected a CycloneDX XML BOM", path)
		}
	} else {
		if err := json.Unmarshal(data, &doc); err != nil {
			return nil, fmt.Errorf("%s: decode CycloneDX JSON: %w", path, err)
		}
		if doc.Format != "CycloneDX" || doc.SpecVersion == "" {
			return nil, fmt.Errorf("%s: expected bomFormat CycloneDX and specVersion", path)
		}
	}
	components := make(map[string]bomComponent)
	var collect func([]bomComponent) error
	collect = func(items []bomComponent) error {
		for _, c := range items {
			if c.Name == "" {
				return fmt.Errorf("%s: component name is required", path)
			}
			switch c.Scope {
			case "", "required", "optional", "excluded":
			default:
				return fmt.Errorf("%s: invalid scope %q for %s", path, c.Scope, c.Name)
			}
			key := c.Type + ":" + c.Group + "/" + c.Name
			if c.PURL != "" {
				// Keep qualifiers and subpaths as part of identity, but ignore version.
				purl, suffix := c.PURL, ""
				if index := strings.IndexAny(purl, "?#"); index >= 0 {
					purl, suffix = purl[:index], purl[index:]
				}
				if at := strings.LastIndex(purl, "@"); at > strings.LastIndex(purl, "/") {
					purl = purl[:at]
				}
				key = purl + suffix
			}
			if _, exists := components[key]; exists {
				return fmt.Errorf("%s: duplicate component identity %q", path, key)
			}
			components[key] = c
			if err := collect(c.Components); err != nil {
				return err
			}
		}
		return nil
	}
	if err := collect(doc.Components); err != nil {
		return nil, err
	}
	return components, nil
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
	for _, key := range ordered {
		old, had := before[key]
		current, has := after[key]
		var b, a *bomComponentVersion
		if had {
			b = componentVersion(old)
		}
		if has {
			a = componentVersion(current)
		}
		if had && has && *b == *a {
			continue
		}
		c := current
		if !has {
			c = old
		}
		name := c.Name
		if c.Group != "" {
			name = c.Group + "/" + name
		}
		kind := "deps-dev"
		if (b != nil && b.Type == "deps") || (a != nil && a.Type == "deps") {
			kind = "deps"
			result.Recommended = true
		}
		result.Changes = append(result.Changes, sbomChange{Name: name, Type: kind, Before: b, After: a})
	}
	return result, nil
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
	for _, c := range result.Changes {
		b, a := "(absent)", "(absent)"
		if c.Before != nil {
			b = c.Before.Version + " (" + c.Before.Type + ")"
		}
		if c.After != nil {
			a = c.After.Version + " (" + c.After.Type + ")"
		}
		if _, err := fmt.Fprintf(out, "%s  %s  %s -> %s\n", c.Type, c.Name, b, a); err != nil {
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
	_, err = fmt.Fprintln(out, message)
	return err
}
