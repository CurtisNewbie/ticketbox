package spawn

import "github.com/CurtisNewbie/ticketbox/internal/ticket"

func addOpenCodeMessageUsage(usage *ticket.AgentChatUsage, message openCodeLastResponseMessage) {
	if durationMs := message.Time.Completed - message.Time.Created; durationMs > 0 {
		usage.DurationMs += durationMs
	}
	if message.Tokens == nil {
		return
	}
	usage.Responses++
	if message.Tokens.Input > 0 {
		usage.InputTokens += message.Tokens.Input
	}
	if message.Tokens.Output > 0 {
		usage.OutputTokens += message.Tokens.Output
	}
	if message.Tokens.Reasoning > 0 {
		usage.OutputTokens += message.Tokens.Reasoning
	}
	if message.Tokens.Cache.Read > 0 {
		usage.CacheReadTokens += message.Tokens.Cache.Read
	}
	if message.Tokens.Cache.Write > 0 {
		usage.CacheWriteTokens += message.Tokens.Cache.Write
	}
}
