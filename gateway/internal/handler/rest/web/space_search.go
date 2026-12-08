package web

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"html/template"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	modelspace "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/space"
)

//go:embed spaces.html
var spacesTemplate string

// SpaceSearch renders only authorized tenants, using fixed configured destinations.
func (h *Handler) SpaceSearch(
	ctx context.Context,
	_ gen.SpaceSearchRequestObject,
) (gen.SpaceSearchResponseObject, error) {
	if !h.opts.Portal {
		return gen.SpaceSearch404Response{}, nil
	}

	current := requestFrom(ctx).Session
	if current == nil {
		return nil, modelidentity.ErrDenied
	}

	result, err := h.space.Search(ctx, modelspace.SearchServiceQuery{Identity: current.Identity})
	if err != nil {
		return nil, fmt.Errorf("search accessible spaces: %w", err)
	}

	page, err := template.New("spaces").Parse(spacesTemplate)
	if err != nil {
		return nil, fmt.Errorf("parse spaces template: %w", err)
	}

	var body bytes.Buffer

	err = page.Execute(&body, result)
	if err != nil {
		return nil, fmt.Errorf("render spaces template: %w", err)
	}

	return htmlResponse("Выберите пространство", body.String()), nil
}
