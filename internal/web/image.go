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

const uploadImageFieldName = "file"

func imageValidationErr(msg string, args ...any) error {
	return errs.NewErrfCode(ticket.ErrCodeValidationFailed, msg, args...)
}

func readUploadedImage(r *http.Request) (string, []byte, error) {
	mr, err := r.MultipartReader()
	if err != nil {
		return "", nil, imageValidationErr("Request must be multipart/form-data with one file part")
	}
	var filename string
	var data []byte
	found := false
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", nil, imageValidationErr("Failed to read multipart form")
		}
		if part.FormName() != uploadImageFieldName {
			_ = part.Close()
			continue
		}
		if found {
			_ = part.Close()
			return "", nil, imageValidationErr("Only one file part is allowed")
		}
		found = true
		filename = part.FileName()
		data, err = io.ReadAll(io.LimitReader(part, ticket.MaxImageSize+1))
		_ = part.Close()
		if err != nil {
			return "", nil, imageValidationErr("Failed to read uploaded file")
		}
	}
	if !found {
		return "", nil, imageValidationErr("A file part is required")
	}
	return filename, data, nil
}

// misoapi-http: POST /ticket/image
// misoapi-desc: Upload a Ticket Image as multipart/form-data with one file part (PNG, JPEG, GIF or WebP up to 10 MiB); returns unbound Ticket Image metadata {id, filename, contentType, size, url} in the standard JSON envelope; bind it later through a ticket's imageIds or a comment's imageIds
// misoapi-raw
// misoapi-json-resp-type: ticket.TicketImage
// misoapi-multipart: file: Ticket Image file
func UploadTicketImage(inb *miso.Inbound) {
	filename, data, err := readUploadedImage(inb.Request())
	if err != nil {
		inb.HandleResult(nil, err)
		return
	}
	img, err := ticket.UploadImage(inb.Rail(), sqlite.GetDB(), ticket.UploadImageParam{
		Filename: filename,
		Data:     data,
	})
	if err != nil {
		inb.HandleResult(nil, err)
		return
	}
	inb.HandleResult(img, nil)
}

// misoapi-http: GET /ticket/image
// misoapi-desc: Download a Ticket Image's raw bytes with its stored Content-Type, Content-Length and inline Content-Disposition; failures use the standard JSON envelope. Every Ticket entry lists description images[] and every comment lists its images[] ordered by position, each with relative url /ticket/image?id=<id>; comment images are excluded from the ticket description images[] but download through the same endpoint. An agent downloads each image by resolving its url against the box base URL and curling it into a temporary folder, e.g. curl -sk 'https://127.0.0.1:7788/ticket/image?id=<id>' -o <tmp>/<filename>.
// misoapi-query: id: Ticket Image id
// misoapi-raw
func DownloadTicketImage(inb *miso.Inbound) {
	img, err := ticket.DownloadImage(inb.Rail(), sqlite.GetDB(), inb.Query("id"))
	if err != nil {
		inb.HandleResult(nil, err)
		return
	}
	if err := writeImageDownload(inb, img.Filename, img.ContentType, img.Data); err != nil {
		inb.Rail().Warnf("Failed to write Ticket Image %s: %v", img.RecordId, err)
	}
}

func writeImageDownload(inb *miso.Inbound, filename, contentType string, data []byte) error {
	disposition := mime.FormatMediaType("inline", map[string]string{"filename": filename})
	if disposition == "" {
		disposition = "inline"
	}
	h := inb.Writer().Header()
	h.Set("Content-Type", contentType)
	h.Set("Content-Length", strconv.Itoa(len(data)))
	h.Set("Content-Disposition", disposition)
	inb.Writer().WriteHeader(http.StatusOK)
	_, err := inb.Writer().Write(data)
	return err
}
