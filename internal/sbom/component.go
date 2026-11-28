package sbom

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/rin2yh/circe/internal/cyclonedx"
)

type component struct {
	Name    string
	Version string
	Type    string
}

func collectComponents(items []cyclonedx.Component, components map[string]component) error {
	for _, item := range items {
		key := deriveComponentIdentity(item)
		if _, exists := components[key]; exists {
			return fmt.Errorf("duplicate component identity %q", key)
		}
		components[key] = normalizeComponent(item)
		if err := collectComponents(item.Components, components); err != nil {
			return err
		}
	}
	return nil
}

func deriveComponentIdentity(component cyclonedx.Component) string {
	if component.PURL == "" {
		//nolint:gocritic // Quote each field so delimiters in group and name cannot merge identities.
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
	//nolint:gocritic // Ignore the version in the identity so dependency updates match.
	if at := strings.LastIndex(purl, "@"); at > strings.LastIndex(purl, "/") {
		version = purl[at+1:]
		purl = purl[:at]
		if decoded, err := url.PathUnescape(version); err == nil {
			version = decoded
		}
	}
	return purl + suffix, version
}

func normalizeComponent(c cyclonedx.Component) component {
	kind := "deps"
	if c.Scope == "excluded" {
		kind = "deps-dev"
	}
	version := c.Version
	if version == "" {
		_, version = splitPURLVersion(c.PURL)
	}
	name := c.Name
	if c.Group != "" {
		name = c.Group + "/" + name
	}
	return component{Name: name, Version: version, Type: kind}
}
