package spawn

import (
	"unicode/utf16"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

func openCodeMessageContribution(message openCodeLastResponseMessage) agentChatMessageContribution {
	contribution := agentChatMessageContribution{
		Type:           message.Type,
		Created:        message.Time.Created,
		Completed:      message.Time.Completed,
		FirstToken:     message.Time.FirstToken,
		Streamed:       message.Time.Streamed,
		ContentPresent: message.Content != nil,
	}
	for _, part := range message.Content {
		if part.Type == openCodeContentPartTypeReasoning {
			contribution.ReasoningChars += int64(len(utf16.Encode([]rune(part.Text))))
		}
	}
	if message.Model != nil {
		contribution.ModelId = message.Model.ID
	}
	if message.Tokens != nil {
		contribution.TokensOutput = message.Tokens.Output
		contribution.TokensReasoning = message.Tokens.Reasoning
	}
	if openCodeMessageCompletedAssistant(message) {
		contribution.DurationMs = max(message.Time.Completed-message.Time.Created, 0)
		if message.Tokens != nil {
			contribution.Responses = 1
			contribution.InputTokens = max(message.Tokens.Input, 0)
			contribution.OutputTokens = max(message.Tokens.Output, 0) + max(message.Tokens.Reasoning, 0)
			contribution.CacheReadTokens = max(message.Tokens.Cache.Read, 0)
			contribution.CacheWriteTokens = max(message.Tokens.Cache.Write, 0)
		}
	}
	return contribution
}

func agentChatUsageFromContributions(contributions map[string]agentChatMessageContribution) *ticket.AgentChatUsage {
	usage := &ticket.AgentChatUsage{}
	for _, contribution := range contributions {
		usage.Responses += contribution.Responses
		usage.OutputTokens += contribution.OutputTokens
		usage.InputTokens += contribution.InputTokens
		usage.CacheReadTokens += contribution.CacheReadTokens
		usage.CacheWriteTokens += contribution.CacheWriteTokens
		usage.DurationMs += contribution.DurationMs
	}
	if usage.Responses > 0 || usage.OutputTokens > 0 || usage.InputTokens > 0 ||
		usage.CacheReadTokens > 0 || usage.CacheWriteTokens > 0 || usage.DurationMs > 0 {
		return usage
	}
	return nil
}
