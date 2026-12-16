package services

import (
	"errors"
	"fmt"
	"strings"

	"container-tui/src/models"
)

// ListContainersBuilder builds the list containers command.
type ListContainersBuilder struct {
	Labels []string
}

// Validate checks label filters against Apple Container CLI semantics.
func (b ListContainersBuilder) Validate() error {
	for _, raw := range b.Labels {
		spec := strings.TrimSpace(raw)
		if spec == "" {
			return errors.New("label filter cannot be empty")
		}
		if index := strings.Index(spec, "="); index == 0 {
			return fmt.Errorf("invalid label filter %q: label key cannot be empty", spec)
		} else if index > 0 && strings.TrimSpace(spec[:index]) == "" {
			return fmt.Errorf("invalid label filter %q: label key cannot be empty", spec)
		}
	}
	return nil
}

// Build returns the list command.
func (b ListContainersBuilder) Build() (models.Command, error) {
	if err := b.Validate(); err != nil {
		return models.Command{}, err
	}
	args := []string{"list", "--all"}
	for _, raw := range b.Labels {
		args = append(args, "--label", strings.TrimSpace(raw))
	}
	return models.Command{Executable: "container", Args: args}, nil
}
