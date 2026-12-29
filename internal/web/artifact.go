package web

import (
	"io"
	"mime"
	"net/http"
	"strconv"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
)

const uploadArtifactFieldName = "file"

const uploadArtifactSessionFieldName = "sessionId"

func artifactValidationErr(msg string, args ...any) error {
	return errs.NewErrfCode(ticket.ErrCodeValidationFailed, msg, args...)
}

func readUploadedArtifact(r *http.Request) (string, []byte, string, error) {
	mr, err := r.MultipartReader()
	if err != nil {
		return "", nil, "", artifactValidationErr("Request must be multipart/form-data with one file part")
	}
	var filename string
	var data []byte
	var sessionId string
	found := false
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", nil, "", artifactValidationErr("Failed to read multipart form")
		}
		if part.FormName() == uploadArtifactSessionFieldName {
			raw, readErr := io.ReadAll(io.LimitReader(part, 1024))
			_ = part.Close()
			if readErr != nil {
				return "", nil, "", artifactValidationErr("Failed to read multipart form")
			}
			sessionId = string(raw)
			continue
		}
		if part.FormName() != uploadArtifactFieldName || part.FileName() == "" {
			_ = part.Close()
			continue
		}
		if found {
			_ = part.Close()
			return "", nil, "", artifactValidationErr("Only one file part is allowed")
		}
		found = true
		filename = part.FileName()
		data, err = io.ReadAll(io.LimitReader(part, ticket.MaxArtifactSize+1))
		_ = part.Close()
		if err != nil {
			return "", nil, "", artifactValidationErr("Failed to read uploaded file")
		}
	}
	if !found {
		return "", nil, "", artifactValidationErr("A file part is required")
	}
	return filename, data, sessionId, nil
}

// misoapi-http: POST /ticket/artifact
// misoapi-desc: Upload a Ticket Artifact as multipart/form-data with one file part (self-contained HTML or a raster image: PNG, JPEG, GIF or WebP, up to 10 MiB); the type is detected from bytes with no trust in filename or client MIME type, and unsupported types fail validation; optional sessionId names the Agent Chat session (for example $OPENCODE_SESSION_ID), attaches the artifact to that chat and triggers its refresh when the session resolves to an Agent Chat, and an unknown or unresolvable session leaves the artifact unbound without failing the upload; uploads never bind to a ticket or comment; returns immutable Ticket Artifact metadata {id, filename, contentType, size, url} in the standard JSON envelope; bind it later through artifactIds
// misoapi-raw
// misoapi-json-resp-type: ticket.TicketArtifact
// misoapi-multipart: file: Ticket Artifact HTML or image file
func UploadTicketArtifact(inb *miso.Inbound) {
	filename, data, sessionId, err := readUploadedArtifact(inb.Request())
	if err != nil {
		inb.HandleResult(nil, err)
		return
	}
	artifact, err := ticket.UploadArtifact(inb.Rail(), sqlite.GetDB(), ticket.UploadArtifactParam{
		Filename:  filename,
		Data:      data,
		SessionId: sessionId,
	})
	if err != nil {
		inb.HandleResult(nil, err)
		return
	}
	inb.HandleResult(artifact, nil)
}

type RemoveAgentChatArtifactReq struct {
	SessionId  string `json:"sessionId"`
	ArtifactId string `json:"artifactId"`
}

type RemoveAgentChatArtifactRes struct {
	SessionId  string `json:"sessionId"`
	ArtifactId string `json:"artifactId"`
}

// misoapi-http: POST /ticket/agent-chats/artifacts/remove
// misoapi-desc: Remove one Ticket Artifact from an Agent Chat as the user-side prototype removal; trims sessionId and artifactId, requires a known Agent Chat and a Ticket Artifact linked to that chat, deletes the artifact row and file when the artifact has no Ticket or Comment owner, clears only the Agent Chat link and keeps the row and file when a Ticket or Comment still owns it, notifies the Agent Chat refresh on success, and returns {sessionId, artifactId}; blank fields or an artifact not linked to the named chat return VALIDATION_FAILED, an unknown chat returns AGENT_CHAT_NOT_FOUND and an unknown artifact returns TICKET_ARTIFACT_NOT_FOUND
func RemoveAgentChatArtifact(inb *miso.Inbound, req RemoveAgentChatArtifactReq) (RemoveAgentChatArtifactRes, error) {
	res, err := ticket.RemoveAgentChatArtifact(inb.Rail(), sqlite.GetDB(), req.SessionId, req.ArtifactId)
	if err != nil {
		return RemoveAgentChatArtifactRes{}, err
	}
	return RemoveAgentChatArtifactRes{SessionId: res.SessionId, ArtifactId: res.ArtifactId}, nil
}

// misoapi-http: GET /ticket/artifact
// misoapi-desc: Download a Ticket Artifact's exact uploaded bytes with its stored Content-Type (text/html; charset=utf-8 for HTML, or image/png, image/jpeg, image/gif or image/webp for images), Content-Length, an inline Content-Disposition carrying the sanitized filename, X-Content-Type-Options nosniff and Referrer-Policy no-referrer; HTML responses additionally carry the sandbox Content-Security-Policy that isolates previews and direct navigation, while image responses omit it; failures use the standard JSON envelope. Every Ticket entry lists description artifacts[] ordered by position, each with relative url /ticket/artifact?id=<id>. An agent downloads each artifact by resolving its url against the box base URL, e.g. curl -sk 'https://127.0.0.1:7788/ticket/artifact?id=<id>' -o <tmp>/<filename>.
// misoapi-query: id: Ticket Artifact id
// misoapi-raw
func DownloadTicketArtifact(inb *miso.Inbound) {
	h := inb.Writer().Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	artifact, err := ticket.DownloadArtifact(inb.Rail(), sqlite.GetDB(), inb.Query("id"))
	if err != nil {
		inb.HandleResult(nil, err)
		return
	}
	if err := writeArtifactDownload(inb, artifact.Filename, artifact.ContentType, artifact.Data); err != nil {
		inb.Rail().Warnf("Failed to write Ticket Artifact %s: %v", artifact.RecordId, err)
	}
}

func writeArtifactDownload(inb *miso.Inbound, filename, contentType string, data []byte) error {
	disposition := mime.FormatMediaType("inline", map[string]string{"filename": filename})
	if disposition == "" {
		disposition = "inline"
	}
	h := inb.Writer().Header()
	if ticket.IsHTMLArtifactType(contentType) {
		h.Set("Content-Security-Policy", ticket.ArtifactContentSecurityPolicy)
	}
	h.Set("Content-Type", contentType)
	h.Set("Content-Length", strconv.Itoa(len(data)))
	h.Set("Content-Disposition", disposition)
	inb.Writer().WriteHeader(http.StatusOK)
	_, err := inb.Writer().Write(data)
	return err
}
