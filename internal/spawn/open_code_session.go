package spawn

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/curtisnewbie/miso/miso"
)

func createOpenCodeSession(rail miso.Rail, sessionId, workDir string) (openCodeEndpoint, bool, error) {
	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return openCodeEndpoint{}, false, nil
	}
	if err := postOpenCodeSession(endpoint, sessionId, workDir); err != nil {
		return openCodeEndpoint{}, false, err
	}
	return endpoint, true, nil
}

func postOpenCodeSession(endpoint openCodeEndpoint, sessionId, workDir string) error {
	ctx, cancel := context.WithTimeout(context.Background(), openCodeRequestTimeout)
	defer cancel()
	payload, err := json.Marshal(map[string]any{
		"id":       sessionId,
		"location": map[string]any{"directory": workDir},
	})
	if err != nil {
		return codedWrapErr(ErrCodeFailed, err, "Failed to build OpenCode session request")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.baseURL+"/api/session", bytes.NewReader(payload))
	if err != nil {
		return codedWrapErr(ErrCodeFailed, err, "Failed to build OpenCode session request")
	}
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth("opencode", endpoint.password)
	resp, err := openCodeHTTPClient.Do(req)
	if err != nil {
		return codedWrapErr(ErrCodeAgentServiceUnavailable, err, "Failed to reach OpenCode service")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service rejected authentication")
	}
	if resp.StatusCode != http.StatusOK {
		return codedErr(ErrCodeFailed, "OpenCode session request returned status %d", resp.StatusCode)
	}
	var envelope struct {
		Data *struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return codedWrapErr(ErrCodeFailed, err, "Failed to decode OpenCode session response")
	}
	if envelope.Data == nil || envelope.Data.ID == "" {
		return codedErr(ErrCodeFailed, "OpenCode session response is missing session id")
	}
	if envelope.Data.ID != sessionId {
		return codedErr(ErrCodeFailed, "OpenCode session response id %q does not match requested id %q", envelope.Data.ID, sessionId)
	}
	return nil
}

func deleteOpenCodeSession(rail miso.Rail, endpoint openCodeEndpoint, sessionId string) {
	ctx, cancel := context.WithTimeout(context.Background(), openCodeRequestTimeout)
	defer cancel()
	target := endpoint.baseURL + "/api/session/" + url.PathEscape(sessionId)
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, target, nil)
	if err != nil {
		rail.Warnf("Failed to build OpenCode session delete request for %s: %v", sessionId, err)
		return
	}
	req.SetBasicAuth("opencode", endpoint.password)
	resp, err := openCodeHTTPClient.Do(req)
	if err != nil {
		rail.Warnf("Failed to delete OpenCode session %s: %v", sessionId, err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusNotFound {
		rail.Warnf("OpenCode session %s delete returned status %d", sessionId, resp.StatusCode)
	}
}
