package integration_test

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/google/uuid"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
	repositoryprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/repository/profile"
)

func profileKey(key string) string { return base64.RawURLEncoding.EncodeToString([]byte(key)) }

func (s *gatewaySuite) profileRequest(g *gateFixture, method, path, cookie, body string) *http.Response {
	s.T().Helper()
	request, err := http.NewRequestWithContext(
		s.T().Context(), method, g.server.URL+path, strings.NewReader(body),
	)
	s.Require().NoError(err)
	origin, err := url.Parse(g.origin)
	s.Require().NoError(err)

	request.Host = origin.Host
	request.Header.Set("Cookie", cookie)
	request.Header.Set("Origin", g.origin)
	request.Header.Set("Content-Type", "application/json")
	response, err := g.server.Client().Do(request)
	s.Require().NoError(err)
	s.T().Cleanup(func() { _ = response.Body.Close() })

	return response
}

func (s *gatewaySuite) pushProfile(
	g *gateFixture,
	cookie string,
	operation gen.ProfileOperation,
) gen.ProfileResult {
	s.T().Helper()

	body, err := json.Marshal(gen.ProfilePushJSONBody{Operations: []gen.ProfileOperation{operation}})
	s.Require().NoError(err)
	response := s.profileRequest(g, http.MethodPost, "/selfhost/profile-sync/push", cookie, string(body))
	raw, err := io.ReadAll(response.Body)
	s.Require().NoError(err)
	s.Require().Equal(http.StatusOK, response.StatusCode, string(raw))

	var result gen.ProfilePush200JSONResponse

	s.Require().NoError(json.Unmarshal(raw, &result))
	s.Require().Len(result.Results, 1)

	return result.Results[0]
}

func (s *gatewaySuite) profileOperation(
	id, category, key string,
	revision int,
	data string,
	deleted bool,
) gen.ProfileOperation {
	s.T().Helper()

	operation := gen.ProfileOperation{
		Id: uuid.MustParse(id), Category: gen.ProfileOperationCategory(category), Key: profileKey(key),
		BaseRevision: revision, Deleted: deleted, Data: nil,
	}
	if !deleted {
		var document gen.ProfileDocument

		s.Require().NoError(json.Unmarshal([]byte(data), &document))
		operation.Data = &document
	}

	return operation
}

func (s *gatewaySuite) pullProfile(
	g *gateFixture,
	cookie string,
	cursor, limit int,
) gen.ProfilePull200JSONResponse {
	s.T().Helper()

	path := fmt.Sprintf("/selfhost/profile-sync/pull?cursor=%d&limit=%d", cursor, limit)
	response := s.profileRequest(g, http.MethodGet, path, cookie, "")
	s.Require().Equal(http.StatusOK, response.StatusCode)

	var page gen.ProfilePull200JSONResponse
	s.Require().NoError(json.NewDecoder(response.Body).Decode(&page))

	return page
}

func (s *gatewaySuite) TestProfilePushIsIdempotentAndSurvivesRestart() {
	// Arrange
	p := s.provider(alice)
	g := s.gateway(p, "alice", modelidentity.Policy{UserID: alice})
	cookie := s.login(g, p)
	id := uuid.NewString()
	// Act
	first := s.pushProfile(g, cookie, s.profileOperation(
		id, "settings", "fixture", 0, `{"answer":42}`, false,
	))
	replay := s.pushProfile(g, cookie, s.profileOperation(
		id, "settings", "fixture", 0, `{"answer":42}`, false,
	))
	page := s.pullProfile(g, cookie, 0, 100)
	reopened, err := repositoryprofile.NewRepository(s.T().Context(), g.directory, alice)
	s.Require().NoError(err)
	s.T().Cleanup(func() { s.NoError(reopened.Close()) })

	persisted, err := reopened.Pull(s.T().Context(), modelprofile.PullRepositoryQuery{
		Cursor: 0, Limit: 100,
	})
	// Assert
	s.Require().NoError(err)
	s.False(first.Conflict)
	s.Equal(first, replay)
	s.Len(page.Changes, 1)
	s.Len(persisted.Changes, 1)
	s.JSONEq(`{"answer":42}`, string(persisted.Changes[0].Data))
	s.Equal(first.Change.Revision, page.Cursor)
}

func (s *gatewaySuite) TestProfilePushRejectsStaleUpdatesAndRetainsTombstones() {
	// Arrange
	p := s.provider(alice)
	g := s.gateway(p, "alice", modelidentity.Policy{UserID: alice})
	cookie := s.login(g, p)
	first := s.pushProfile(g, cookie, s.profileOperation(
		uuid.NewString(), "settings", "fixture", 0, `{"answer":7}`, false,
	))
	// Act
	second := s.pushProfile(g, cookie, s.profileOperation(
		uuid.NewString(), "settings", "fixture", first.Change.Revision, `{"answer":42}`, false,
	))
	conflict := s.pushProfile(g, cookie, s.profileOperation(
		uuid.NewString(), "settings", "fixture", first.Change.Revision, `{"answer":99}`, false,
	))
	deleted := s.pushProfile(g, cookie, s.profileOperation(
		uuid.NewString(), "settings", "fixture", second.Change.Revision, "", true,
	))
	resurrection := s.pushProfile(g, cookie, s.profileOperation(
		uuid.NewString(), "settings", "fixture", second.Change.Revision, `{"answer":99}`, false,
	))
	// Assert
	s.True(conflict.Conflict)
	s.Equal(second.Change, conflict.Change)
	s.False(deleted.Conflict)
	s.True(deleted.Change.Deleted)
	s.True(resurrection.Conflict)
	s.True(resurrection.Change.Deleted)
	s.Len(s.pullProfile(g, cookie, 0, 100).Changes, 3)
}

func (s *gatewaySuite) TestProfilePullPaginatesAndSeparatesTenants() {
	// Arrange
	p := s.provider(alice)
	g := s.gateway(p, "alice", modelidentity.Policy{UserID: alice})
	cookie := s.login(g, p)
	s.pushProfile(g, cookie, s.profileOperation(
		uuid.NewString(), "installed", "one", 0, `{"url":"one"}`, false,
	))
	s.pushProfile(g, cookie, s.profileOperation(
		uuid.NewString(), "installed", "two", 0, `{"url":"two"}`, false,
	))
	// Act
	first := s.pullProfile(g, cookie, 0, 1)
	second := s.pullProfile(g, cookie, first.Cursor, 1)

	other := s.gateway(p, "other", modelidentity.Policy{UserID: alice})
	otherTenant := s.pullProfile(other, s.login(other, p), 0, 100)
	// Assert
	s.True(first.More)
	s.False(second.More)
	s.Less(first.Cursor, second.Cursor)
	s.Len(first.Changes, 1)
	s.Len(second.Changes, 1)
	s.Empty(otherTenant.Changes)
}

func (s *gatewaySuite) TestProfileSyncValidatesBatchesAndHidesInternalKeys() {
	// Arrange
	p := s.provider(alice)
	g := s.gateway(p, "alice", modelidentity.Policy{UserID: alice})
	cookie := s.login(g, p)
	// Act
	tokens := s.request(g, http.MethodGet, "/selfhost/session", cookie, "")
	anonymous := s.request(g, http.MethodGet, "/selfhost/profile-sync/pull", "", "")
	reservedOperation := s.profileOperation(uuid.NewString(), "preferences", "marker", 0, `{}`, false)
	reservedOperation.Key = "__sync_key"
	reservedBody, err := json.Marshal(gen.ProfilePushJSONBody{
		Operations: []gen.ProfileOperation{reservedOperation},
	})
	s.Require().NoError(err)
	reserved := s.profileRequest(
		g, http.MethodPost, "/selfhost/profile-sync/push", cookie, string(reservedBody),
	)
	empty := s.profileRequest(g, http.MethodPost, "/selfhost/profile-sync/push", cookie, `{"operations":[]}`)
	old := s.request(g, http.MethodGet, "/selfhost/profile/installed", cookie, "")
	oversizedBody := `{"operations":[],"padding":"` + strings.Repeat("a", 2*1024*1024) + `"}`
	oversized := s.profileRequest(g, http.MethodPost, "/selfhost/profile-sync/push", cookie, oversizedBody)
	invalidCursor := s.request(g, http.MethodGet, "/selfhost/profile-sync/pull?cursor=999", cookie, "")
	// Assert
	s.Equal(http.StatusOK, tokens.StatusCode)
	s.Equal(http.StatusUnauthorized, anonymous.StatusCode)
	s.Equal(http.StatusBadRequest, reserved.StatusCode)
	s.Equal(http.StatusBadRequest, empty.StatusCode)
	s.NotEqual(http.StatusOK, old.StatusCode)
	s.Equal(http.StatusBadRequest, oversized.StatusCode)
	s.Equal(http.StatusBadRequest, invalidCursor.StatusCode)
	s.Empty(s.pullProfile(g, cookie, 0, 100).Changes)
}
