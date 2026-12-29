package spawn

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

type contextUsageResult struct {
	Usage          *ticket.AgentChatContextUsage
	TransientError bool
}

type openCodeContextUsageEnvelope struct {
	Data *struct {
		EstimatedTotal int64 `json:"estimatedTotal"`
		Window         *struct {
			Limit int64 `json:"limit"`
		} `json:"window"`
		Cache *struct {
			Last *struct {
				Input      int64 `json:"input"`
				CacheRead  int64 `json:"cacheRead"`
				CacheWrite int64 `json:"cacheWrite"`
			} `json:"last"`
		} `json:"cache"`
	} `json:"data"`
}

func openCodeStatusTransient(status int) bool {
	switch {
	case status == 0, status == http.StatusUnauthorized, status == http.StatusForbidden,
		status == http.StatusRequestTimeout, status == http.StatusTooManyRequests,
		status >= 500 && status != http.StatusNotImplemented:
		return true
	default:
		return false
	}
}

func fetchOpenCodeContextUsage(rail miso.Rail, sessionId string) contextUsageResult {
	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return contextUsageResult{TransientError: true}
	}
	oc := openCodeClient{ctx: rail, rail: rail, endpoint: endpoint}
	path := "/api/experimental/session/" + url.PathEscape(strings.TrimSpace(sessionId)) + "/context/usage"
	var envelope openCodeContextUsageEnvelope
	status, ok := oc.getJSONStatus(path, url.Values{"topItems": {"1"}, "includeText": {"false"}}, &envelope)
	if !ok {
		if openCodeStatusTransient(status) {
			return contextUsageResult{TransientError: true}
		}
		return contextUsageResult{}
	}
	if envelope.Data == nil || envelope.Data.Window == nil ||
		envelope.Data.EstimatedTotal <= 0 || envelope.Data.Window.Limit <= 0 {
		return contextUsageResult{}
	}
	usage := &ticket.AgentChatContextUsage{
		UsedTokens:  envelope.Data.EstimatedTotal,
		LimitTokens: envelope.Data.Window.Limit,
	}
	if envelope.Data.Cache != nil && envelope.Data.Cache.Last != nil {
		last := envelope.Data.Cache.Last
		if last.Input >= 0 && last.CacheRead >= 0 && last.CacheWrite >= 0 &&
			last.Input+last.CacheRead+last.CacheWrite > 0 {
			input, cacheRead, cacheWrite := last.Input, last.CacheRead, last.CacheWrite
			usage.InputTokens = &input
			usage.CacheReadTokens = &cacheRead
			usage.CacheWriteTokens = &cacheWrite
		}
	}
	return contextUsageResult{Usage: usage}
}
