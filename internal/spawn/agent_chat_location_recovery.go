package spawn

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const openCodeSteerDelivery = "steer"

func isAgentChatLocationNotFoundFailure(err error) bool {
	var misoErr *errs.MisoErr
	return errors.As(err, &misoErr) && misoErr.Code() == ErrCodeAgentSessionLocationNotFound
}

func isAgentChatLocationRecoveryFailure(err error) bool {
	return isAgentChatLocationNotFoundFailure(err) || errors.Is(err, errOpenCodeDiffLocationRecovery)
}

func withAgentChatLocationRecovery[T any](rail miso.Rail, db *gorm.DB, endpoint openCodeEndpoint, sessionId string, call func() (T, error)) (T, error) {
	return withAgentChatLocationRecoveryRetry(rail, db, endpoint, sessionId, call, nil)
}

func withAgentChatLocationRecoveryRetry[T any](rail miso.Rail, db *gorm.DB, endpoint openCodeEndpoint, sessionId string, call func() (T, error), beforeRetry func() error) (T, error) {
	result, err := call()
	if err == nil || !isAgentChatLocationRecoveryFailure(err) {
		return result, err
	}
	directory, resolveErr := resolveAgentChatRecoveryDirectory(rail, db, sessionId)
	if resolveErr != nil {
		rail.Warnf("Failed to resolve recovery Home for Agent Chat %s: %v", sessionId, resolveErr)
		return result, err
	}
	if directory == "" {
		return result, err
	}
	if moveErr := moveOpenCodeSession(endpoint, sessionId, directory); moveErr != nil {
		rail.Warnf("Failed to move OpenCode session %s to %s: %v", sessionId, directory, moveErr)
		return result, err
	}
	if beforeRetry != nil {
		if cleanupErr := beforeRetry(); cleanupErr != nil {
			rail.Warnf("Failed to clean up before retrying Agent Chat %s after location recovery: %v", sessionId, cleanupErr)
			return result, err
		}
	}
	return call()
}

func resolveAgentChatRecoveryDirectory(rail miso.Rail, db *gorm.DB, sessionId string) (string, error) {
	entry, err := ticket.LoadAgentChatEntry(rail, db, sessionId)
	if err != nil {
		return "", err
	}
	candidates := agentChatHomeCandidates(entry)
	for _, home := range candidates {
		directory, err := resolveHomeOptionDirectory(rail, db, home)
		if err != nil {
			return "", err
		}
		if directory != "" {
			return directory, nil
		}
	}
	return "", nil
}

func resolveHomeOptionDirectory(rail miso.Rail, db *gorm.DB, home string) (string, error) {
	option, found, err := homeoption.FindActiveByName(rail, db, home)
	if err != nil || !found {
		return "", err
	}
	directory, err := validateHomeOptionPath(option)
	if err != nil {
		rail.Warnf("Ignoring unusable Home Option %q for Agent Chat location recovery: %v", option.Name, err)
		return "", nil
	}
	return directory, nil
}

func moveOpenCodeSession(endpoint openCodeEndpoint, sessionId, directory string) error {
	ctx, cancel := context.WithTimeout(context.Background(), openCodeRequestTimeout)
	defer cancel()
	payload, err := json.Marshal(struct {
		Directory string `json:"directory"`
		Delivery  string `json:"delivery"`
	}{Directory: directory, Delivery: openCodeSteerDelivery})
	if err != nil {
		return codedWrapErr(ErrCodeAgentChatFailed, err, "Failed to build OpenCode session move request")
	}
	target := endpoint.baseURL + "/api/session/" + url.PathEscape(sessionId) + "/move"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(payload))
	if err != nil {
		return codedWrapErr(ErrCodeAgentChatFailed, err, "Failed to build OpenCode session move request")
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
	if resp.StatusCode != http.StatusNoContent {
		return codedErr(ErrCodeAgentChatFailed, "OpenCode session move request returned status %d", resp.StatusCode)
	}
	return nil
}
