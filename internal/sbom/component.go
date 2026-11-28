package sbom

import (
	"fmt"
	"net/url"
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
		// Quote each field so delimiters in group and name cannot merge identities.
		return fmt.Sprintf("[%q,%q,%q]", component.Type, component.Group, component.Name)
	}
	identity, _ := splitPURLVersion(component.PURL)
	return identity
}

func splitPURLVersion(value string) (string, string) {
	purl, suffix := value, ""
	if index := strings.IndexAny(purl, "?#"); index >= 0 {
		purl, suffix = purl[:index], purl[index:]
	}
	version := ""
	// Ignore the version in the identity so dependency updates match.
	if at := strings.LastIndex(purl, "@"); at > strings.LastIndex(purl, "/") {
		version = purl[at+1:]
		purl = purl[:at]
		if decoded, err := url.PathUnescape(version); err == nil {
			version = decoded
		}
	}
	return purl + suffix, version
}

func classifyComponentVersion(c bomComponent) *bomComponentVersion {
	kind := "deps"
	if c.Scope == "excluded" {
		kind = "deps-dev"
	}
	version := c.Version
	if version == "" {
		_, version = splitPURLVersion(c.PURL)
	}
	return &bomComponentVersion{Version: version, Type: kind}
}
