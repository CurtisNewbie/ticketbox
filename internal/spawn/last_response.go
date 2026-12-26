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
		Output    int64 `json:"output"`
		Reasoning int64 `json:"reasoning"`
	} `json:"tokens"`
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

func fetchOpenCodeLastResponse(rail miso.Rail, sessionId string) *ticket.AgentChatLastResponse {
	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return nil
	}
	oc := openCodeClient{ctx: rail, rail: rail, endpoint: endpoint}
	path := "/api/session/" + url.PathEscape(strings.TrimSpace(sessionId)) + "/message"
	seen := map[string]bool{}
	cursor := ""
	for {
		if seen[cursor] {
			return nil
		}
		seen[cursor] = true
		var query url.Values
		if cursor != "" {
			query = url.Values{"cursor": {cursor}}
		}
		var page openCodeLastResponsePage
		if _, ok := oc.getJSONStatus(path, query, &page); !ok {
			return nil
		}
		for _, message := range page.Data {
			if openCodeMessageCompletedAssistant(message) {
				if response := openCodeLastResponseFromMessage(message); response != nil {
					return response
				}
			}
		}
		cursor = strings.TrimSpace(page.Cursor.Next)
		if cursor == "" {
			return nil
		}
	}
}
