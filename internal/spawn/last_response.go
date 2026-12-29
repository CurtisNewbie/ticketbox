package spawn

import (
	"net/url"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

type openCodeLastResponsePage struct {
	Data   []openCodeLastResponseMessage `json:"data"`
	Cursor struct {
		Next string `json:"next"`
	} `json:"cursor"`
}

type openCodeLastResponseMessage struct {
	Type string `json:"type"`
	Time struct {
		Created   int64 `json:"created"`
		Completed int64 `json:"completed"`
	} `json:"time"`
	Model *struct {
		ID string `json:"id"`
	} `json:"model"`
	Tokens *struct {
		Input     int64 `json:"input"`
		Output    int64 `json:"output"`
		Reasoning int64 `json:"reasoning"`
		Cache     struct {
			Read  int64 `json:"read"`
			Write int64 `json:"write"`
		} `json:"cache"`
	} `json:"tokens"`
}

type openCodeSessionMessagesResult struct {
	LastResponse   *ticket.AgentChatLastResponse
	Usage          *ticket.AgentChatUsage
	TransientError bool
}

func openCodeMessageCompletedAssistant(message openCodeLastResponseMessage) bool {
	return message.Type == openCodeMessageTypeAssistant &&
		message.Time.Completed > 0 && message.Time.Completed > message.Time.Created
}

func openCodeLastResponseFromMessage(message openCodeLastResponseMessage) *ticket.AgentChatLastResponse {
	response := &ticket.AgentChatLastResponse{}
	usable := false
	if message.Model != nil {
		if modelId := strings.TrimSpace(message.Model.ID); modelId != "" {
			response.ModelId = modelId
			usable = true
		}
	}
	if durationMs := message.Time.Completed - message.Time.Created; durationMs > 0 {
		response.DurationMs = durationMs
		usable = true
	}
	if message.Tokens != nil {
		if outputTokens := message.Tokens.Output + message.Tokens.Reasoning; outputTokens > 0 {
			response.OutputTokens = outputTokens
			usable = true
		}
	}
	if !usable {
		return nil
	}
	return response
}

func fetchOpenCodeSessionMessages(rail miso.Rail, sessionId string) openCodeSessionMessagesResult {
	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return openCodeSessionMessagesResult{TransientError: true}
	}
	oc := openCodeClient{ctx: rail, rail: rail, endpoint: endpoint}
	path := "/api/session/" + url.PathEscape(strings.TrimSpace(sessionId)) + "/message"
	seen := map[string]bool{}
	cursor := ""
	var lastResponse *ticket.AgentChatLastResponse
	usage := &ticket.AgentChatUsage{}
	for {
		if seen[cursor] {
			return openCodeSessionMessagesResult{LastResponse: lastResponse}
		}
		seen[cursor] = true
		var query url.Values
		if cursor != "" {
			query = url.Values{"cursor": {cursor}}
		}
		var page openCodeLastResponsePage
		status, ok := oc.getJSONStatus(path, query, &page)
		if !ok {
			return openCodeSessionMessagesResult{
				LastResponse:   lastResponse,
				TransientError: openCodeStatusTransient(status),
			}
		}
		for _, message := range page.Data {
			if !openCodeMessageCompletedAssistant(message) {
				continue
			}
			if lastResponse == nil {
				lastResponse = openCodeLastResponseFromMessage(message)
			}
			addOpenCodeMessageUsage(usage, message)
		}
		cursor = strings.TrimSpace(page.Cursor.Next)
		if cursor == "" {
			break
		}
	}
	result := openCodeSessionMessagesResult{LastResponse: lastResponse}
	if usage.Responses > 0 || usage.OutputTokens > 0 || usage.InputTokens > 0 ||
		usage.CacheReadTokens > 0 || usage.CacheWriteTokens > 0 || usage.DurationMs > 0 {
		result.Usage = usage
	}
	return result
}
