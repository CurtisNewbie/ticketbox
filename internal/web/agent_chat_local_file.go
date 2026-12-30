package web

import (
	"mime"
	"net/http"
	"strconv"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/curtisnewbie/miso/miso"
)

const agentChatLocalContentSecurityPolicy = "sandbox allow-scripts; default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data: blob:; font-src data:; media-src data: blob:; frame-ancestors 'self'; base-uri 'none'; form-action 'none'"

func writeAgentChatLocalFileDownload(inb *miso.Inbound, filename, contentType string, data []byte) error {
	disposition := mime.FormatMediaType("inline", map[string]string{"filename": filename})
	if disposition == "" {
		disposition = "inline"
	}
	h := inb.Writer().Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	if contentType == spawn.AgentChatLocalHTMLContentType {
		h.Set("Content-Security-Policy", agentChatLocalContentSecurityPolicy)
	}
	h.Set("Content-Type", contentType)
	h.Set("Content-Length", strconv.Itoa(len(data)))
	h.Set("Content-Disposition", disposition)
	inb.Writer().WriteHeader(http.StatusOK)
	_, err := inb.Writer().Write(data)
	return err
}
