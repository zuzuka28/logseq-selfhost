package space

import (
	"context"

	modelspace "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/space"
)

// Search exposes only spaces whose policy authorizes the verified identity.
func (s *Service) Search(
	_ context.Context,
	qry modelspace.SearchServiceQuery,
) (*modelspace.SearchResponse, error) {
	spaces := make([]modelspace.Space, 0, len(s.spaces))
	for _, space := range s.spaces {
		if space.Policy.Authorize(qry.Identity) == nil {
			spaces = append(spaces, space)
		}
	}

	return &modelspace.SearchResponse{Spaces: spaces}, nil
}
