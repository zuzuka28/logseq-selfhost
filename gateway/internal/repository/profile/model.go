package profile

import (
	"encoding/json"

	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

type (
	record struct {
		Key  string          `json:"key"`
		Data json.RawMessage `json:"data"`
	}
	operationRecord struct {
		ID           string                `json:"id"`
		Category     modelprofile.Category `json:"category"`
		Key          string                `json:"key"`
		BaseRevision int                   `json:"baseRevision"`
		Data         json.RawMessage       `json:"data"`
		Deleted      bool                  `json:"deleted"`
	}
	changeRecord struct {
		Revision int                   `json:"revision"`
		Category modelprofile.Category `json:"category"`
		Key      string                `json:"key"`
		Data     json.RawMessage       `json:"data"`
		Deleted  bool                  `json:"deleted"`
	}
	resultRecord struct {
		ID       string       `json:"id"`
		Conflict bool         `json:"conflict"`
		Change   changeRecord `json:"change"`
	}
)
