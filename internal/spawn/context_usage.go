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
	} `json:"data"`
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
		switch {
		case status == 0, status == http.StatusUnauthorized, status == http.StatusForbidden,
			status == http.StatusRequestTimeout, status == http.StatusTooManyRequests,
			status >= 500 && status != http.StatusNotImplemented:
			return contextUsageResult{TransientError: true}
		default:
			return contextUsageResult{}
		}
	}
	if envelope.Data == nil || envelope.Data.Window == nil ||
		envelope.Data.EstimatedTotal <= 0 || envelope.Data.Window.Limit <= 0 {
		return contextUsageResult{}
	}
	return contextUsageResult{Usage: &ticket.AgentChatContextUsage{
		UsedTokens:  envelope.Data.EstimatedTotal,
		LimitTokens: envelope.Data.Window.Limit,
	}}
}
