package spawn

import (
	"fmt"
	"net/url"
	"sort"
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
	ID      string `json:"id"`
	Type    string `json:"type"`
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Time struct {
		Created    int64  `json:"created"`
		FirstToken *int64 `json:"firstToken"`
		Streamed   *int64 `json:"streamed"`
		Completed  int64  `json:"completed"`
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

const openCodeMaxDecodeTokensPerSecond = 3000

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

func openCodeContributionCompletedAssistant(c agentChatMessageContribution) bool {
	return c.Type == openCodeMessageTypeAssistant && c.Completed > 0 && c.Completed > c.Created
}

const openCodeIDLessKeyPrefix = "\x00idless:"

func openCodeMessageContributionKey(message openCodeLastResponseMessage, idlessIndex int) (string, bool) {
	if id := strings.TrimSpace(message.ID); id != "" {
		return id, false
	}
	return fmt.Sprintf("%s%d", openCodeIDLessKeyPrefix, idlessIndex), true
}

func openCodeTurnInputIndex(history []agentChatMessageContribution, end int, legacy bool) int {
	input := -1
	for i := end - 1; i >= 0; i-- {
		switch history[i].Type {
		case openCodeMessageTypeIdle:
			return input
		case openCodeMessageTypeUser, openCodeMessageTypeSynthetic:
			if legacy {
				return i
			}
			input = i
		}
	}
	return input
}

func openCodeStepHiddenReasoning(step agentChatMessageContribution) bool {
	if step.TokensReasoning <= 0 || !step.ContentPresent {
		return false
	}
	return step.ReasoningChars < step.TokensReasoning
}

func openCodeLastResponseFromHistory(history []agentChatMessageContribution) *ticket.AgentChatLastResponse {
	targetIndex := -1
	for i := len(history) - 1; i >= 0; i-- {
		if openCodeContributionCompletedAssistant(history[i]) {
			targetIndex = i
			break
		}
	}
	if targetIndex < 0 {
		return nil
	}
	target := history[targetIndex]
	response := &ticket.AgentChatLastResponse{}
	if modelId := strings.TrimSpace(target.ModelId); modelId != "" {
		response.ModelId = modelId
	}
	legacy := true
	for _, item := range history {
		if item.Type == openCodeMessageTypeIdle {
			legacy = false
			break
		}
	}
	inputIndex := openCodeTurnInputIndex(history, targetIndex, legacy)
	startCreated := target.Created
	if inputIndex >= 0 {
		startCreated = history[inputIndex].Created
	}
	if durationMs := max(target.Completed-startCreated, 0); durationMs > 0 {
		response.DurationMs = durationMs
	}
	var outputTokens, speedDurationMs int64
	allStreamed := true
	stepCount := 0
	for i := inputIndex + 1; i <= targetIndex; i++ {
		step := history[i]
		if step.Type != openCodeMessageTypeAssistant {
			continue
		}
		stepCount++
		stepTokens := step.TokensOutput + step.TokensReasoning
		outputTokens += stepTokens
		if step.Streamed == nil {
			allStreamed = false
			continue
		}
		request := max(*step.Streamed-step.Created, 0)
		window := request
		if step.FirstToken != nil && !openCodeStepHiddenReasoning(step) {
			decode := max(*step.Streamed-*step.FirstToken, 0)
			if float64(stepTokens) <= (float64(decode)/1000)*openCodeMaxDecodeTokensPerSecond {
				window = decode
			}
		}
		speedDurationMs += window
	}
	if outputTokens > 0 {
		response.OutputTokens = outputTokens
	}
	if stepCount > 0 && allStreamed && outputTokens > 0 && speedDurationMs > 0 {
		response.SpeedDurationMs = speedDurationMs
	}
	if response.ModelId == "" && response.DurationMs == 0 && response.OutputTokens == 0 && response.SpeedDurationMs == 0 {
		return nil
	}
	return response
}

func openCodeLastResponseFromContributions(contributions map[string]agentChatMessageContribution) *ticket.AgentChatLastResponse {
	history := make([]agentChatMessageContribution, 0, len(contributions))
	for _, contribution := range contributions {
		history = append(history, contribution)
	}
	sort.Slice(history, func(i, j int) bool {
		return history[i].Order > history[j].Order
	})
	return openCodeLastResponseFromHistory(history)
}

func openCodeLastResponseFromPartialFetch(fetched map[string]agentChatMessageContribution, fetchedOrder []string) *ticket.AgentChatLastResponse {
	history := make([]agentChatMessageContribution, len(fetchedOrder))
	for i, key := range fetchedOrder {
		history[len(fetchedOrder)-1-i] = fetched[key]
	}
	return openCodeLastResponseFromHistory(history)
}

func fetchOpenCodeSessionMessages(rail miso.Rail, sessionId string, known map[string]agentChatMessageContribution) openCodeSessionMessagesResult {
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
	fetched := map[string]agentChatMessageContribution{}
	fetchedOrder := make([]string, 0)
	for {
		if seen[cursor] {
			return openCodeSessionMessagesResult{LastResponse: openCodeLastResponseFromPartialFetch(fetched, fetchedOrder), CursorCycle: true}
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
				return openCodeSessionMessagesResult{LastResponse: openCodeLastResponseFromPartialFetch(fetched, fetchedOrder), TransientError: true}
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
			if _, exists := fetched[key]; !exists {
				fetchedOrder = append(fetchedOrder, key)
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
		remaining := make([]string, 0, len(known))
		for key := range known {
			if _, inFetched := fetched[key]; !inFetched {
				remaining = append(remaining, key)
			}
		}
		sort.Slice(remaining, func(i, j int) bool {
			a, b := known[remaining[i]].Order, known[remaining[j]].Order
			if a != b {
				return a < b
			}
			return remaining[i] < remaining[j]
		})
		for i, key := range fetchedOrder {
			c := combined[key]
			c.Order = int64(i)
			combined[key] = c
		}
		for j, key := range remaining {
			c := combined[key]
			c.Order = int64(len(fetchedOrder) + j)
			combined[key] = c
		}
		return openCodeSessionMessagesResult{
			LastResponse:  openCodeLastResponseFromContributions(combined),
			Usage:         agentChatUsageFromContributions(combined),
			Contributions: combined,
		}
	}
	for i, key := range fetchedOrder {
		c := fetched[key]
		c.Order = int64(i)
		fetched[key] = c
	}
	return openCodeSessionMessagesResult{
		LastResponse:  openCodeLastResponseFromContributions(fetched),
		Usage:         agentChatUsageFromContributions(fetched),
		Contributions: fetched,
	}
}
