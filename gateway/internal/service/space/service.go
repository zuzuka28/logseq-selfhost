// Package space authorizes access to the configured tenant catalog.
package space

import (
	"fmt"
	"slices"

	modelspace "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/space"
)

// Service owns the immutable catalog of provisioned spaces.
type Service struct {
	spaces []modelspace.Space
}

// NewService rejects malformed tenant policies before publishing the catalog.
func NewService(spaces []modelspace.Space) (*Service, error) {
	for _, space := range spaces {
		err := space.Policy.Validate()
		if err != nil {
			return nil, fmt.Errorf("validate catalog policy: %w", err)
		}
	}

	return &Service{spaces: slices.Clone(spaces)}, nil
}
