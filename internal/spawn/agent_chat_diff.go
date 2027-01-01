package spawn

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const (
	openCodeMessageTypeLocationSwitched = "location-switched"
	agentChatDiffContextLines           = "12"
	openCodeDiffRequestTimeout          = 30 * time.Second
	openCodeDiffStatusAdded             = "added"
	openCodeDiffStatusDeleted           = "deleted"
	openCodeDiffStatusModified          = "modified"
)

var errOpenCodeDiffLocationRecovery = errors.New("OpenCode diff request needs location recovery")

type AgentChatDiffFile struct {
	File        string `json:"file"`
	Patch       string `json:"patch"`
	Additions   int    `json:"additions"`
	Deletions   int    `json:"deletions"`
	Status      string `json:"status"`
	StatusLabel string `json:"statusLabel"`
}

type AgentChatDiff struct {
	Files []AgentChatDiffFile `json:"files"`
}

func GetAgentChatDiff(rail miso.Rail, db *gorm.DB, sessionId string) (AgentChatDiff, error) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return AgentChatDiff{}, codedErr(ErrCodeValidationFailed, "Session id is required")
	}
	observed, err := ticket.ObserveAgentChatSession(rail, db, id)
	if err != nil {
		return AgentChatDiff{}, err
	}
	if !observed {
		return AgentChatDiff{}, errs.NewErrfCode(ticket.ErrCodeAgentChatNotFound, "Agent Chat %s not found", id)
	}
	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return AgentChatDiff{}, codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service is unavailable")
	}
	return withAgentChatLocationRecovery(rail, db, endpoint, id, func() (AgentChatDiff, error) {
		firstPage, err := fetchOpenCodeMessagePage(endpoint, id, "")
		if err != nil {
			return AgentChatDiff{}, err
		}
		pages, _, err := fetchOpenCodeMessagePageChain(endpoint, id, "", firstPage)
		if err != nil {
			return AgentChatDiff{}, err
		}
		fromId, toId := selectOpenCodeDiffRange(pages)
		if fromId == "" || toId == "" {
			return AgentChatDiff{Files: []AgentChatDiffFile{}}, nil
		}
		files, err := fetchOpenCodeAgentChatDiff(rail, endpoint, id, fromId, toId)
		if err != nil {
			return AgentChatDiff{}, err
		}
		return AgentChatDiff{Files: files}, nil
	})
}

func selectOpenCodeDiffRange(pages []openCodeMessagePage) (string, string) {
	chronological := make([]openCodeMessage, 0)
	for i := len(pages) - 1; i >= 0; i-- {
		data := pages[i].Data
		for j := len(data) - 1; j >= 0; j-- {
			chronological = append(chronological, data[j])
		}
	}
	switchIndex := -1
	for i, message := range chronological {
		if message.Type == openCodeMessageTypeLocationSwitched {
			switchIndex = i
		}
	}
	fromId := ""
	toId := ""
	for i, message := range chronological {
		if message.Type != openCodeMessageTypeUser {
			continue
		}
		if i >= switchIndex && fromId == "" {
			fromId = strings.TrimSpace(message.ID)
		}
		toId = strings.TrimSpace(message.ID)
	}
	return fromId, toId
}

func fetchOpenCodeAgentChatDiff(ctx context.Context, endpoint openCodeEndpoint, sessionId, fromId, toId string) ([]AgentChatDiffFile, error) {
	requestCtx, cancel := context.WithTimeout(ctx, openCodeDiffRequestTimeout)
	defer cancel()
	query := url.Values{
		"from":    {fromId},
		"context": {agentChatDiffContextLines},
	}
	if fromId != toId {
		query.Set("to", toId)
	}
	target := endpoint.baseURL + "/api/session/" + url.PathEscape(sessionId) + "/diff?" + query.Encode()
	req, err := http.NewRequestWithContext(requestCtx, http.MethodGet, target, nil)
	if err != nil {
		return nil, codedWrapErr(ErrCodeAgentChatFailed, err, "Failed to build OpenCode diff request")
	}
	req.SetBasicAuth("opencode", endpoint.password)
	resp, err := openCodeHTTPClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return nil, codedWrapErr(ErrCodeAgentChatFailed, err, "OpenCode diff request was canceled or timed out")
		}
		return nil, codedWrapErr(ErrCodeAgentServiceUnavailable, err, "Failed to reach OpenCode service")
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized:
		return nil, codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service rejected authentication")
	case http.StatusNotFound:
		return nil, openCodeResponseNotFoundFailure(resp, sessionId)
	default:
		if resp.StatusCode == http.StatusInternalServerError {
			return nil, codedWrapErr(ErrCodeAgentChatFailed, errOpenCodeDiffLocationRecovery, "OpenCode diff request returned status %d", resp.StatusCode)
		}
		return nil, codedErr(ErrCodeAgentChatFailed, "OpenCode diff request returned status %d", resp.StatusCode)
	}
	var envelope struct {
		Data *[]AgentChatDiffFile `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return nil, codedWrapErr(ErrCodeAgentChatFailed, err, "Failed to decode OpenCode diff response")
	}
	if envelope.Data == nil {
		return nil, codedErr(ErrCodeAgentChatFailed, "OpenCode diff response has no data")
	}
	files := *envelope.Data
	if files == nil {
		files = make([]AgentChatDiffFile, 0)
	}
	for i := range files {
		files[i].StatusLabel = agentChatDiffStatusLabel(files[i].Status)
	}
	return files, nil
}

func agentChatDiffStatusLabel(status string) string {
	trimmed := strings.TrimSpace(status)
	switch strings.ToLower(trimmed) {
	case openCodeDiffStatusAdded:
		return "Added"
	case openCodeDiffStatusDeleted:
		return "Deleted"
	case openCodeDiffStatusModified:
		return "Modified"
	default:
		return trimmed
	}
}
