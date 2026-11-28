package cyclonedx

import "fmt"

func validateComponents(components []Component) error {
	for _, component := range components {
		if err := validateComponent(component); err != nil {
			return err
		}
		if err := validateComponents(component.Components); err != nil {
			return err
		}
	}
	return nil
}

func validateComponent(component Component) error {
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
