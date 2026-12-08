package pluginasset

import (
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path"

	modelasset "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/pluginasset"
)

// Fetch downloads one bounded resource; it forwards neither authentication nor cookies.
func (r *Repository) Fetch(
	ctx context.Context,
	qry modelasset.FetchRepositoryQuery,
) (*modelasset.Asset, error) {
	remote, err := validateURL(qry.URL)
	if err != nil {
		return nil, err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, remote.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("prepare plugin download: %w", err)
	}

	response, err := r.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("download plugin resource: %w", err)
	}

	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("plugin download status %d: %w", response.StatusCode, modelasset.ErrInvalid)
	}

	const maximum = 16 * 1024 * 1024

	data, err := io.ReadAll(io.LimitReader(response.Body, maximum+1))
	if err != nil {
		return nil, fmt.Errorf("read plugin download: %w", err)
	}

	if len(data) > maximum {
		return nil, fmt.Errorf("plugin resource exceeds size limit: %w", modelasset.ErrInvalid)
	}

	contentType := mime.TypeByExtension(path.Ext(remote.Path))
	if contentType == "" {
		contentType = http.DetectContentType(data)
	}

	return &modelasset.Asset{Data: data, ContentType: contentType}, nil
}
