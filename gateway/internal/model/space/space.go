// Package space defines the provisioned tenant catalog.
package space

import modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"

// Space is a tenant's display identity and access policy.
type Space struct {
	ID     string
	Name   string
	URL    string
	Policy modelidentity.Policy
}
