package ticket

import (
	"encoding/base64"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"github.com/curtisnewbie/miso/util/idutil"
	"gorm.io/gorm"
)

const (
	TableTicketImage = "ticket_image"

	MaxImageSize          = 10 * 1024 * 1024
	MaxTicketImages       = 20
	MaxImageFilenameRunes = 255

	ImageTypePNG  = "image/png"
	ImageTypeJPEG = "image/jpeg"
	ImageTypeGIF  = "image/gif"
	ImageTypeWebP = "image/webp"
)

const ErrCodeTicketImageNotFound = "TICKET_IMAGE_NOT_FOUND"

var imageTypeExtensions = map[string]string{
	ImageTypePNG:  "png",
	ImageTypeJPEG: "jpg",
	ImageTypeGIF:  "gif",
	ImageTypeWebP: "webp",
}

var imageLifecycleLock sync.Mutex

// LockImageLifecycle serializes Ticket Image lifecycle work across the ticket and editdraft
// packages. Callers must not call Create or Update while holding it.
func LockImageLifecycle() func() {
	imageLifecycleLock.Lock()
	return imageLifecycleLock.Unlock
}

func ticketImageNotFoundErr(id string) error {
	return errs.NewErrfCode(ErrCodeTicketImageNotFound, "Ticket Image %s not found", id)
}

func ticketImageAttachedErr(id string) error {
	return validationErr("Ticket Image %s is already attached", id)
}

type TicketImage struct {
	RecordId    string `json:"id"`
	Filename    string `json:"filename"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
	Url         string `json:"url"`
}

type UploadImageParam struct {
	Filename string
	Data     []byte
}

type ticketImageRow struct {
	RecordId        string    `gorm:"primaryKey;size:27"`
	TicketRecordId  *string   `gorm:"index:idx_ticket_image_ticket_position,priority:1;index:idx_ticket_image_ticket_created,priority:1"`
	CommentRecordId *string   `gorm:"size:27;index:idx_ticket_image_comment_position,priority:1"`
	Position        int       `gorm:"not null;default:0;index:idx_ticket_image_ticket_position,priority:2;index:idx_ticket_image_comment_position,priority:2"`
	Filename        string    `gorm:"not null;size:255"`
	ContentType     string    `gorm:"not null;size:64"`
	Size            int64     `gorm:"not null"`
	Data            []byte    `gorm:"type:blob;not null"`
	CreatedAt       atom.Time `gorm:"autoCreateTime;not null;index:idx_ticket_image_ticket_created,priority:2"`
	UpdatedAt       atom.Time `gorm:"autoUpdateTime;not null"`
}

func (ticketImageRow) TableName() string {
	return TableTicketImage
}

func UploadImage(rail miso.Rail, db *gorm.DB, p UploadImageParam) (TicketImage, error) {
	if len(p.Data) > MaxImageSize {
		return TicketImage{}, validationErr("Ticket Image must be at most %d bytes (10 MiB)", MaxImageSize)
	}
	contentType := http.DetectContentType(p.Data)
	if !IsAllowedImageType(contentType) {
		return TicketImage{}, validationErr("Unsupported image type %q; allowed types are PNG, JPEG, GIF and WebP", contentType)
	}
	filename := SanitizeImageFilename(p.Filename, contentType)
	stored := p.Data
	if contentType == ImageTypePNG {
		stored = optimizePNG(rail, p.Data)
	}
	now := atom.Now()
	row := ticketImageRow{
		RecordId:    idutil.New(),
		Filename:    filename,
		ContentType: contentType,
		Size:        int64(len(stored)),
		Data:        stored,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if _, err := dbquery.NewQuery(rail, db).Table(TableTicketImage).Create(&row); err != nil {
		return TicketImage{}, errs.Wrapf(err, "failed to create Ticket Image")
	}
	return imageMeta(row), nil
}

type ImageDownload struct {
	TicketImage
	Data []byte
}

func (i ImageDownload) DataURL() string {
	return "data:" + i.ContentType + ";base64," + base64.StdEncoding.EncodeToString(i.Data)
}

func validateImageIds(ids []string) error {
	return validateImageIdsWithLimit(ids, "A Ticket")
}

func validateImageIdsWithLimit(ids []string, subject string) error {
	if len(ids) > MaxTicketImages {
		return validationErr("%s can have at most %d images", subject, MaxTicketImages)
	}
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if strings.TrimSpace(id) == "" {
			return validationErr("Ticket Image id is required")
		}
		if _, ok := seen[id]; ok {
			return validationErr("Duplicate Ticket Image id %s", id)
		}
		seen[id] = struct{}{}
	}
	return nil
}

func validateAndLoadImages(rail miso.Rail, db *gorm.DB, ids []string, ownerTicketId string) (map[string]ticketImageMetaRow, error) {
	byId, err := loadImageMetaRows(rail, db, ids)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		row, ok := byId[id]
		if !ok {
			return nil, ticketImageNotFoundErr(id)
		}
		if row.CommentRecordId != nil {
			return nil, ticketImageAttachedErr(id)
		}
		if row.TicketRecordId != nil && (ownerTicketId == "" || *row.TicketRecordId != ownerTicketId) {
			return nil, ticketImageAttachedErr(id)
		}
	}
	return byId, nil
}

func validateAndLoadCommentImages(rail miso.Rail, db *gorm.DB, ids []string, ownerCommentId string) (map[string]ticketImageMetaRow, error) {
	byId, err := loadImageMetaRows(rail, db, ids)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		row, ok := byId[id]
		if !ok {
			return nil, ticketImageNotFoundErr(id)
		}
		if row.TicketRecordId != nil {
			return nil, ticketImageAttachedErr(id)
		}
		if row.CommentRecordId != nil && (ownerCommentId == "" || *row.CommentRecordId != ownerCommentId) {
			return nil, ticketImageAttachedErr(id)
		}
	}
	return byId, nil
}

func loadImageMetaRows(rail miso.Rail, db *gorm.DB, ids []string) (map[string]ticketImageMetaRow, error) {
	byId := make(map[string]ticketImageMetaRow, len(ids))
	if len(ids) == 0 {
		return byId, nil
	}
	rows := make([]ticketImageMetaRow, 0, len(ids))
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableTicketImage).
		Select("record_id, ticket_record_id, comment_record_id, position, filename, content_type, size").
		In("record_id", ids).
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to load Ticket Images")
	}
	for _, row := range rows {
		byId[row.RecordId] = row
	}
	return byId, nil
}

func ResolveImages(rail miso.Rail, db *gorm.DB, ids []string) ([]TicketImage, error) {
	images := make([]TicketImage, 0, len(ids))
	if len(ids) == 0 {
		return images, nil
	}
	byId, err := loadImageMetaRows(rail, db, ids)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		row, ok := byId[id]
		if !ok {
			continue
		}
		images = append(images, imageMetaFromRow(row))
	}
	return images, nil
}

// ValidateUnsavedEditImageIds requires the caller to hold LockImageLifecycle.
func ValidateUnsavedEditImageIds(rail miso.Rail, db *gorm.DB, ticketId string, ids []string) error {
	if err := validateImageIds(ids); err != nil {
		return err
	}
	_, err := validateAndLoadImages(rail, db, ids, ticketId)
	return err
}

func applyTicketImages(rail miso.Rail, db *gorm.DB, ticketId string, ids []string, loaded map[string]ticketImageMetaRow, now atom.Time) error {
	for position, id := range ids {
		row := loaded[id]
		if row.TicketRecordId != nil && *row.TicketRecordId == ticketId && row.Position == position {
			continue
		}
		q := dbquery.NewQuery(rail, db).
			Table(TableTicketImage).
			Eq("record_id", id)
		if row.TicketRecordId == nil {
			q = q.IsNull("ticket_record_id").IsNull("comment_record_id")
		} else {
			q = q.Eq("ticket_record_id", ticketId)
		}
		affected, err := q.
			Set("ticket_record_id", ticketId).
			Set("position", position).
			Set("updated_at", now).
			Update()
		if err != nil {
			return errs.Wrapf(err, "failed to attach Ticket Image %s", id)
		}
		if affected != 1 {
			return ticketImageAttachedErr(id)
		}
	}
	remove := dbquery.NewQuery(rail, db).
		Table(TableTicketImage).
		Eq("ticket_record_id", ticketId)
	if len(ids) > 0 {
		remove = remove.NotIn("record_id", ids)
	}
	if _, err := remove.Delete(); err != nil {
		return errs.Wrapf(err, "failed to delete removed Ticket Images")
	}
	return nil
}

func attachImages(rail miso.Rail, db *gorm.DB, ticketId string, ids []string, loaded map[string]ticketImageMetaRow, now atom.Time) ([]TicketImage, error) {
	images := make([]TicketImage, 0, len(ids))
	for position, id := range ids {
		affected, err := dbquery.NewQuery(rail, db).
			Table(TableTicketImage).
			Eq("record_id", id).
			IsNull("ticket_record_id").
			IsNull("comment_record_id").
			Set("ticket_record_id", ticketId).
			Set("position", position).
			Set("updated_at", now).
			Update()
		if err != nil {
			return nil, errs.Wrapf(err, "failed to attach Ticket Image %s", id)
		}
		if affected != 1 {
			return nil, ticketImageAttachedErr(id)
		}
		row := loaded[id]
		images = append(images, ticketImageFromMeta(row.RecordId, row.Filename, row.ContentType, row.Size))
	}
	return images, nil
}

func applyCommentImages(rail miso.Rail, db *gorm.DB, commentId string, ids []string, loaded map[string]ticketImageMetaRow, now atom.Time) ([]TicketImage, error) {
	for position, id := range ids {
		row := loaded[id]
		if row.CommentRecordId != nil && *row.CommentRecordId == commentId && row.Position == position {
			continue
		}
		q := dbquery.NewQuery(rail, db).
			Table(TableTicketImage).
			Eq("record_id", id)
		if row.CommentRecordId == nil {
			q = q.IsNull("comment_record_id").IsNull("ticket_record_id")
		} else {
			q = q.Eq("comment_record_id", commentId).IsNull("ticket_record_id")
		}
		affected, err := q.
			Set("comment_record_id", commentId).
			Set("position", position).
			Set("updated_at", now).
			Update()
		if err != nil {
			return nil, errs.Wrapf(err, "failed to attach Ticket Image %s", id)
		}
		if affected != 1 {
			return nil, ticketImageAttachedErr(id)
		}
	}
	detach := dbquery.NewQuery(rail, db).
		Table(TableTicketImage).
		Eq("comment_record_id", commentId)
	if len(ids) > 0 {
		detach = detach.NotIn("record_id", ids)
	}
	if _, err := detach.
		Set("comment_record_id", nil).
		Set("position", 0).
		Set("updated_at", now).
		Update(); err != nil {
		return nil, errs.Wrapf(err, "failed to detach removed comment Ticket Images")
	}
	return commentImagesFromMeta(ids, loaded), nil
}

func commentImagesFromMeta(ids []string, loaded map[string]ticketImageMetaRow) []TicketImage {
	images := make([]TicketImage, 0, len(ids))
	for _, id := range ids {
		images = append(images, imageMetaFromRow(loaded[id]))
	}
	return images
}

func deleteCommentImages(rail miso.Rail, db *gorm.DB, commentId string) error {
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableTicketImage).
		Eq("comment_record_id", commentId).
		Delete(); err != nil {
		return errs.Wrapf(err, "failed to delete comment Ticket Images")
	}
	return nil
}

// DeleteUnboundImages requires the caller to hold LockImageLifecycle and a transaction.
func DeleteUnboundImages(rail miso.Rail, db *gorm.DB, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableTicketImage).
		In("record_id", ids).
		IsNull("ticket_record_id").
		IsNull("comment_record_id").
		Delete(); err != nil {
		return errs.Wrapf(err, "failed to delete unbound Ticket Images")
	}
	return nil
}

// DeleteUnboundImagesBefore requires the caller to hold LockImageLifecycle and a transaction.
func DeleteUnboundImagesBefore(rail miso.Rail, db *gorm.DB, cutoffMillis int64, keep map[string]struct{}) error {
	type ageRow struct {
		RecordId  string
		CreatedAt atom.Time
	}
	rows := make([]ageRow, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableTicketImage).
		Select("record_id, created_at").
		IsNull("ticket_record_id").
		IsNull("comment_record_id").
		Scan(&rows); err != nil {
		return errs.Wrapf(err, "failed to load unbound Ticket Images")
	}
	cutoff := time.UnixMilli(cutoffMillis)
	ids := make([]string, 0)
	for _, row := range rows {
		if _, ok := keep[row.RecordId]; ok {
			continue
		}
		if row.CreatedAt.Time.Before(cutoff) {
			ids = append(ids, row.RecordId)
		}
	}
	return DeleteUnboundImages(rail, db, ids)
}

func DownloadImage(rail miso.Rail, db *gorm.DB, recordId string) (ImageDownload, error) {
	if strings.TrimSpace(recordId) == "" {
		return ImageDownload{}, validationErr("Ticket Image id is required")
	}
	var row ticketImageRow
	n, err := dbquery.NewQuery(rail, db).Table(TableTicketImage).Eq("record_id", recordId).Scan(&row)
	if err != nil {
		return ImageDownload{}, errs.Wrapf(err, "failed to load Ticket Image %s", recordId)
	}
	if n < 1 {
		return ImageDownload{}, ticketImageNotFoundErr(recordId)
	}
	return ImageDownload{TicketImage: imageMeta(row), Data: row.Data}, nil
}

func IsAllowedImageType(contentType string) bool {
	_, ok := imageTypeExtensions[contentType]
	return ok
}

func SanitizeImageFilename(name string, contentType string) string {
	name = strings.ReplaceAll(name, `\`, "/")
	if i := strings.LastIndexByte(name, '/'); i >= 0 {
		name = name[i+1:]
	}
	var b strings.Builder
	for _, r := range name {
		if unicode.IsControl(r) || r == '/' || r == '\\' {
			continue
		}
		b.WriteRune(r)
	}
	name = strings.TrimSpace(b.String())
	if name == "" || name == "." || name == ".." {
		name = "image." + imageExtension(contentType)
	}
	if utf8.RuneCountInString(name) > MaxImageFilenameRunes {
		name = string([]rune(name)[:MaxImageFilenameRunes])
	}
	return name
}

func imageExtension(contentType string) string {
	if ext, ok := imageTypeExtensions[contentType]; ok {
		return ext
	}
	return "bin"
}

func imageUrl(recordId string) string {
	return "/ticket/image?id=" + recordId
}

func ticketImageFromMeta(recordId, filename, contentType string, size int64) TicketImage {
	return TicketImage{
		RecordId:    recordId,
		Filename:    filename,
		ContentType: contentType,
		Size:        size,
		Url:         imageUrl(recordId),
	}
}

func imageMeta(row ticketImageRow) TicketImage {
	return ticketImageFromMeta(row.RecordId, row.Filename, row.ContentType, row.Size)
}

func imageMetaFromRow(row ticketImageMetaRow) TicketImage {
	return ticketImageFromMeta(row.RecordId, row.Filename, row.ContentType, row.Size)
}

type ticketImageMetaRow struct {
	RecordId        string
	TicketRecordId  *string
	CommentRecordId *string
	Position        int
	Filename        string
	ContentType     string
	Size            int64
}

func loadTicketImages(rail miso.Rail, db *gorm.DB, ticketId string) ([]TicketImage, error) {
	byTicket, err := loadImagesForTickets(rail, db, []string{ticketId})
	if err != nil {
		return nil, err
	}
	images := byTicket[ticketId]
	if images == nil {
		images = make([]TicketImage, 0)
	}
	return images, nil
}

func loadImagesForTickets(rail miso.Rail, db *gorm.DB, ticketIds []string) (map[string][]TicketImage, error) {
	byTicket := make(map[string][]TicketImage, len(ticketIds))
	if len(ticketIds) == 0 {
		return byTicket, nil
	}
	rows := make([]ticketImageMetaRow, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableTicketImage).
		Select("record_id, ticket_record_id, comment_record_id, position, filename, content_type, size").
		In("ticket_record_id", ticketIds).
		Order("ticket_record_id").
		OrderAsc("position").
		OrderAsc("record_id").
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to load Ticket Images")
	}
	for _, row := range rows {
		if row.TicketRecordId == nil {
			continue
		}
		ticketId := *row.TicketRecordId
		byTicket[ticketId] = append(byTicket[ticketId], imageMetaFromRow(row))
	}
	return byTicket, nil
}

func loadImagesForComments(rail miso.Rail, db *gorm.DB, commentIds []string) (map[string][]TicketImage, error) {
	byComment := make(map[string][]TicketImage, len(commentIds))
	if len(commentIds) == 0 {
		return byComment, nil
	}
	rows := make([]ticketImageMetaRow, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableTicketImage).
		Select("record_id, ticket_record_id, comment_record_id, position, filename, content_type, size").
		In("comment_record_id", commentIds).
		Order("comment_record_id").
		OrderAsc("position").
		OrderAsc("record_id").
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to load comment Ticket Images")
	}
	for _, row := range rows {
		if row.CommentRecordId == nil {
			continue
		}
		commentId := *row.CommentRecordId
		byComment[commentId] = append(byComment[commentId], imageMetaFromRow(row))
	}
	return byComment, nil
}

// LoadAgentChatImages requires the caller to hold LockImageLifecycle.
func LoadAgentChatImages(rail miso.Rail, db *gorm.DB, ids []string) ([]ImageDownload, error) {
	images := make([]ImageDownload, 0, len(ids))
	if len(ids) == 0 {
		return images, nil
	}
	if err := validateImageIdsWithLimit(ids, "A message"); err != nil {
		return nil, err
	}
	type agentChatImageRow struct {
		RecordId        string
		TicketRecordId  *string
		CommentRecordId *string
		Filename        string
		ContentType     string
		Size            int64
		Data            []byte
	}
	rows := make([]agentChatImageRow, 0, len(ids))
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableTicketImage).
		Select("record_id, ticket_record_id, comment_record_id, filename, content_type, size, data").
		In("record_id", ids).
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to load Agent Chat Images")
	}
	byId := make(map[string]agentChatImageRow, len(rows))
	for _, row := range rows {
		byId[row.RecordId] = row
	}
	for _, id := range ids {
		row, ok := byId[id]
		if !ok {
			return nil, ticketImageNotFoundErr(id)
		}
		if row.TicketRecordId != nil || row.CommentRecordId != nil {
			return nil, ticketImageAttachedErr(id)
		}
		images = append(images, ImageDownload{
			TicketImage: ticketImageFromMeta(row.RecordId, row.Filename, row.ContentType, row.Size),
			Data:        row.Data,
		})
	}
	return images, nil
}
