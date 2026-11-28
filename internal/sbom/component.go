package sbom

import (
	"fmt"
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

type bomComponentVersion struct {
	Version string `json:"version"`
	Type    string `json:"type"`
}

func collectComponents(items []bomComponent, components map[string]bomComponent) error {
	for _, component := range items {
		if err := validateComponent(component); err != nil {
			return err
		}
		key := deriveComponentIdentity(component)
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

func deriveComponentIdentity(component bomComponent) string {
	if component.PURL == "" {
		return component.Type + ":" + component.Group + "/" + component.Name
	}
	// Ignore the version so dependency updates match the same identity.
	purl, suffix := component.PURL, ""
	if index := strings.IndexAny(purl, "?#"); index >= 0 {
		purl, suffix = purl[:index], purl[index:]
	}
	if at := strings.LastIndex(purl, "@"); at > strings.LastIndex(purl, "/") {
		purl = purl[:at]
	}
	return purl + suffix
}

func classifyComponentVersion(c bomComponent) *bomComponentVersion {
	kind := "deps"
	if c.Scope == "excluded" {
		kind = "deps-dev"
	}
	return &bomComponentVersion{Version: c.Version, Type: kind}
}
