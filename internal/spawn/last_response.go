package spawn

import (
	"fmt"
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
	ID   string `json:"id"`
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
	Contributions  map[string]agentChatMessageContribution
	TransientError bool
	DefinitiveFail bool
	CursorCycle    bool
}

func openCodeMessageCompletedAssistant(message openCodeLastResponseMessage) bool {
	return message.Type == openCodeMessageTypeAssistant &&
		message.Time.Completed > 0 && message.Time.Completed > message.Time.Created
}

const openCodeIDLessKeyPrefix = "\x00idless:"

func openCodeMessageContributionKey(message openCodeLastResponseMessage, idlessIndex int) (string, bool) {
	if id := strings.TrimSpace(message.ID); id != "" {
		return id, false
	}
	return fmt.Sprintf("%s%d", openCodeIDLessKeyPrefix, idlessIndex), true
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

func fetchOpenCodeSessionMessages(rail miso.Rail, sessionId string, known map[string]agentChatMessageContribution, cachedLastResponse *ticket.AgentChatLastResponse) openCodeSessionMessagesResult {
	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return openCodeSessionMessagesResult{TransientError: true}
	}
	oc := openCodeClient{ctx: rail, rail: rail, endpoint: endpoint}
	path := "/api/session/" + url.PathEscape(strings.TrimSpace(sessionId)) + "/message"
	seen := map[string]bool{}
	cursor := ""
	overlap := false
	forceRebuild := false
	for key := range known {
		if strings.HasPrefix(key, openCodeIDLessKeyPrefix) {
			forceRebuild = true
			break
		}
	}
	idlessIndex := 0
	var walkLastResponse *ticket.AgentChatLastResponse
	fetched := map[string]agentChatMessageContribution{}
	for {
		if seen[cursor] {
			return openCodeSessionMessagesResult{LastResponse: walkLastResponse, CursorCycle: true}
		}
		seen[cursor] = true
		var query url.Values
		if cursor != "" {
			query = url.Values{"cursor": {cursor}}
		}
		var page openCodeLastResponsePage
		status, ok := oc.getJSONStatus(path, query, &page)
		if !ok {
			if openCodeStatusTransient(status) {
				return openCodeSessionMessagesResult{LastResponse: walkLastResponse, TransientError: true}
			}
			return openCodeSessionMessagesResult{DefinitiveFail: true}
		}
		for _, message := range page.Data {
			key, idless := openCodeMessageContributionKey(message, idlessIndex)
			if idless {
				forceRebuild = true
				idlessIndex++
			} else if _, cached := known[key]; cached {
				overlap = true
			}
			if !openCodeMessageCompletedAssistant(message) {
				fetched[key] = agentChatMessageContribution{}
				continue
			}
			if walkLastResponse == nil {
				walkLastResponse = openCodeLastResponseFromMessage(message)
			}
			fetched[key] = openCodeMessageContribution(message)
		}
		cursor = strings.TrimSpace(page.Cursor.Next)
		if cursor == "" || (overlap && !forceRebuild) {
			break
		}
	}
	if overlap && !forceRebuild {
		combined := make(map[string]agentChatMessageContribution, len(known)+len(fetched))
		for key, contribution := range known {
			combined[key] = contribution
		}
		for key, contribution := range fetched {
			combined[key] = contribution
		}
		lastResponse := cachedLastResponse
		if walkLastResponse != nil {
			lastResponse = walkLastResponse
		}
		return openCodeSessionMessagesResult{
			LastResponse:  lastResponse,
			Usage:         agentChatUsageFromContributions(combined),
			Contributions: combined,
		}
	}
	return openCodeSessionMessagesResult{
		LastResponse:  walkLastResponse,
		Usage:         agentChatUsageFromContributions(fetched),
		Contributions: fetched,
	}
}
