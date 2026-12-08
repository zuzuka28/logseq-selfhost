package space

import modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"

type (
	// SearchServiceQuery identifies the authenticated catalog reader.
	SearchServiceQuery struct {
		Identity modelidentity.Identity
	}
	// SearchResponse contains only the spaces accessible to the reader.
	SearchResponse struct {
		Spaces []Space
	}
)
