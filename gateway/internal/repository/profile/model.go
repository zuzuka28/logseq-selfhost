package profile

import "encoding/json"

type record struct {
	Key  string          `json:"key"`
	Data json.RawMessage `json:"data"`
}
