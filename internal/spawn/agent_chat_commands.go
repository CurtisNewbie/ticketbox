package spawn

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const (
	openCodeCommandListPath = "/api/command"

	agentChatCompactCommand = "compact"
	agentChatModelsCommand  = "models"
	agentChatRedoCommand    = "redo"
	agentChatUndoCommand    = "undo"
)

var agentChatLocalCommands = []string{agentChatCompactCommand, agentChatModelsCommand, agentChatRedoCommand, agentChatUndoCommand}

type AgentChatCommand struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
}

type AgentChatCommands struct {
	SessionId string             `json:"sessionId"`
	Commands  []AgentChatCommand `json:"commands"`
}

type openCodeCommand struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

func ListAgentChatCommands(rail miso.Rail, db *gorm.DB, sessionId string) (AgentChatCommands, error) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return AgentChatCommands{}, codedErr(ErrCodeValidationFailed, "Session id is required")
	}
	observed, err := ticket.ObserveAgentChatSession(rail, db, id)
	if err != nil {
		return AgentChatCommands{}, err
	}
	if !observed {
		return AgentChatCommands{}, errs.NewErrfCode(ticket.ErrCodeAgentChatNotFound, "Agent Chat %s not found", id)
	}

	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return AgentChatCommands{}, codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service is unavailable")
	}
	return withAgentChatLocationRecovery(rail, db, endpoint, id, func() (AgentChatCommands, error) {
		session, err := fetchOpenCodeSession(endpoint, id)
		if err != nil {
			return AgentChatCommands{}, err
		}
		upstream, err := fetchOpenCodeCommands(endpoint, session.Location.Directory)
		if err != nil {
			return AgentChatCommands{}, err
		}
		return AgentChatCommands{SessionId: id, Commands: mergeAgentChatCommands(upstream)}, nil
	})
}

func fetchOpenCodeCommands(endpoint openCodeEndpoint, directory string) ([]openCodeCommand, error) {
	ctx, cancel := context.WithTimeout(context.Background(), openCodeRequestTimeout)
	defer cancel()
	directory = strings.TrimSpace(directory)
	target := endpoint.baseURL + openCodeCommandListPath
	if directory != "" {
		target += "?" + url.Values{"location[directory]": {directory}}.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, codedWrapErr(ErrCodeAgentChatFailed, err, "Failed to build OpenCode command list request")
	}
	req.SetBasicAuth("opencode", endpoint.password)
	resp, err := openCodeHTTPClient.Do(req)
	if err != nil {
		return nil, codedWrapErr(ErrCodeAgentServiceUnavailable, err, "Failed to reach OpenCode service")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return nil, codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service rejected authentication")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, codedErr(ErrCodeAgentChatFailed, "OpenCode command list request returned status %d", resp.StatusCode)
	}
	var envelope struct {
		Data *[]openCodeCommand `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return nil, codedWrapErr(ErrCodeAgentChatFailed, err, "Failed to decode OpenCode command list response")
	}
	if envelope.Data == nil {
		return nil, codedErr(ErrCodeAgentChatFailed, "OpenCode command list response has no data")
	}
	return *envelope.Data, nil
}

func mergeAgentChatCommands(upstream []openCodeCommand) []AgentChatCommand {
	local := agentChatLocalCommands
	commands := make([]AgentChatCommand, 0, len(upstream)+len(local))
	seen := make(map[string]bool, len(local))
	for _, name := range local {
		seen[name] = true
		commands = append(commands, AgentChatCommand{Name: name})
	}
	for _, cmd := range upstream {
		name := strings.TrimSpace(cmd.Name)
		name = strings.TrimSpace(strings.TrimPrefix(name, "/"))
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		commands = append(commands, AgentChatCommand{Name: name, Description: cmd.Description})
	}
	sort.Slice(commands, func(i, j int) bool {
		li, lj := strings.ToLower(commands[i].Name), strings.ToLower(commands[j].Name)
		if li != lj {
			return li < lj
		}
		return commands[i].Name < commands[j].Name
	})
	return commands
}
