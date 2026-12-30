package ticket

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"github.com/curtisnewbie/miso/util/idutil"
	"gorm.io/gorm"
)

const (
	TableTicketArtifact = "ticket_artifact"

	MaxArtifactSize          = 10 * 1024 * 1024
	MaxTicketArtifacts       = 20
	MaxArtifactFilenameRunes = 255

	ArtifactContentType = "text/html; charset=utf-8"

	ArtifactContentSecurityPolicy = "sandbox allow-scripts; default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data: blob:; font-src data:; media-src data: blob:; frame-ancestors 'self'; base-uri 'none'; form-action 'none'"
)

const ErrCodeTicketArtifactNotFound = "TICKET_ARTIFACT_NOT_FOUND"

type TicketArtifact struct {
	RecordId    string `json:"id"`
	Filename    string `json:"filename"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
	Url         string `json:"url"`
	CreatedAt   int64  `json:"createdAt,omitempty"`
}

type UploadArtifactParam struct {
	Filename  string
	Data      []byte
	SessionId string
}

type ticketArtifactRow struct {
	RecordId           string    `gorm:"primaryKey;size:27"`
	TicketRecordId     *string   `gorm:"size:27;index:idx_ticket_artifact_ticket_position,priority:1"`
	CommentRecordId    *string   `gorm:"size:27;index:idx_ticket_artifact_comment_position,priority:1"`
	AgentChatSessionId *string   `gorm:"index:idx_ticket_artifact_chat_created,priority:1"`
	Position           int       `gorm:"not null;default:0;index:idx_ticket_artifact_ticket_position,priority:2;index:idx_ticket_artifact_comment_position,priority:2"`
	Filename           string    `gorm:"not null;size:255"`
	ContentType        string    `gorm:"not null;size:64"`
	Size               int64     `gorm:"not null"`
	CreatedAt          atom.Time `gorm:"autoCreateTime;not null;index:idx_ticket_artifact_chat_created,priority:2"`
	UpdatedAt          atom.Time `gorm:"autoUpdateTime;not null"`
}

func (ticketArtifactRow) TableName() string {
	return TableTicketArtifact
}

func IsHTMLArtifactType(contentType string) bool {
	return contentType == ArtifactContentType
}

func ArtifactDir() string {
	dbFile := miso.GetPropStr(sqlite.PropSqliteFile)
	return filepath.Join(filepath.Dir(dbFile), "artifacts")
}

func EnsureArtifactDir() error {
	if err := os.MkdirAll(ArtifactDir(), 0o755); err != nil {
		return errs.Wrapf(err, "failed to create artifact dir: %v", ArtifactDir())
	}
	return nil
}

func artifactFilePath(recordId string) string {
	return filepath.Join(ArtifactDir(), recordId)
}

func ticketArtifactNotFoundErr(id string) error {
	return errs.NewErrfCode(ErrCodeTicketArtifactNotFound, "Ticket Artifact %s not found", id)
}

func ticketArtifactAttachedErr(id string) error {
	return validationErr("Ticket Artifact %s is already attached", id)
}

func UploadArtifact(rail miso.Rail, db *gorm.DB, p UploadArtifactParam) (TicketArtifact, error) {
	if len(p.Data) == 0 {
		return TicketArtifact{}, validationErr("Ticket Artifact must not be empty")
	}
	if len(p.Data) > MaxArtifactSize {
		return TicketArtifact{}, validationErr("Ticket Artifact must be at most %d bytes (10 MiB)", MaxArtifactSize)
	}
	contentType := http.DetectContentType(p.Data)
	if !IsHTMLArtifactType(contentType) && !IsAllowedImageType(contentType) {
		return TicketArtifact{}, validationErr("Unsupported artifact type %q; allowed types are HTML and PNG, JPEG, GIF or WebP images", contentType)
	}
	filename := SanitizeArtifactFilename(p.Filename, contentType)
	sessionId := strings.TrimSpace(p.SessionId)
	if sessionId != "" {
		resolved, err := ObserveAgentChatSession(rail, db, sessionId)
		if err != nil {
			return TicketArtifact{}, err
		}
		if !resolved {
			sessionId = ""
		}
	}
	id := idutil.New()
	if err := EnsureArtifactDir(); err != nil {
		return TicketArtifact{}, err
	}
	path := artifactFilePath(id)
	if err := os.WriteFile(path, p.Data, 0o644); err != nil {
		return TicketArtifact{}, errs.Wrapf(err, "failed to write Ticket Artifact %s", id)
	}
	now := atom.Now()
	row := ticketArtifactRow{
		RecordId:    id,
		Filename:    filename,
		ContentType: contentType,
		Size:        int64(len(p.Data)),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if sessionId != "" {
		row.AgentChatSessionId = &sessionId
	}
	if _, err := dbquery.NewQuery(rail, db).Table(TableTicketArtifact).Create(&row); err != nil {
		if removeErr := os.Remove(path); removeErr != nil && !os.IsNotExist(removeErr) {
			rail.Warnf("Failed to remove Ticket Artifact file %s after insert failure: %v", path, removeErr)
		}
		return TicketArtifact{}, errs.Wrapf(err, "failed to create Ticket Artifact")
	}
	if sessionId != "" {
		NotifyAgentChatRefresh(sessionId)
	}
	return artifactMeta(row), nil
}

type ArtifactDownload struct {
	TicketArtifact
	Data []byte
}

func DownloadArtifact(rail miso.Rail, db *gorm.DB, recordId string) (ArtifactDownload, error) {
	id := strings.TrimSpace(recordId)
	if id == "" {
		return ArtifactDownload{}, ticketArtifactNotFoundErr(recordId)
	}
	var row ticketArtifactRow
	n, err := dbquery.NewQuery(rail, db).Table(TableTicketArtifact).Eq("record_id", id).Scan(&row)
	if err != nil {
		return ArtifactDownload{}, errs.Wrapf(err, "failed to load Ticket Artifact %s", id)
	}
	if n < 1 {
		return ArtifactDownload{}, ticketArtifactNotFoundErr(id)
	}
	data, err := os.ReadFile(artifactFilePath(id))
	if err != nil {
		return ArtifactDownload{}, errs.Wrapf(err, "failed to read Ticket Artifact %s", id)
	}
	return ArtifactDownload{TicketArtifact: artifactMeta(row), Data: data}, nil
}

func SanitizeFilename(name, fallback string) string {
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
		name = fallback
	}
	if utf8.RuneCountInString(name) > MaxArtifactFilenameRunes {
		name = string([]rune(name)[:MaxArtifactFilenameRunes])
	}
	return name
}

func SanitizeArtifactFilename(name string, contentType string) string {
	return SanitizeFilename(name, "artifact."+artifactExtension(contentType))
}

func artifactExtension(contentType string) string {
	if IsHTMLArtifactType(contentType) {
		return "html"
	}
	return imageExtension(contentType)
}

func artifactUrl(recordId string) string {
	return "/ticket/artifact?id=" + recordId
}

func ticketArtifactFromMeta(recordId, filename, contentType string, size int64) TicketArtifact {
	return TicketArtifact{
		RecordId:    recordId,
		Filename:    filename,
		ContentType: contentType,
		Size:        size,
		Url:         artifactUrl(recordId),
	}
}

func artifactMeta(row ticketArtifactRow) TicketArtifact {
	return ticketArtifactFromMeta(row.RecordId, row.Filename, row.ContentType, row.Size)
}

type ticketArtifactMetaRow struct {
	RecordId        string
	TicketRecordId  *string
	CommentRecordId *string
	Position        int
	Filename        string
	ContentType     string
	Size            int64
}

func artifactMetaFromRow(row ticketArtifactMetaRow) TicketArtifact {
	return ticketArtifactFromMeta(row.RecordId, row.Filename, row.ContentType, row.Size)
}

func ticketArtifactTicketOwner(row ticketArtifactMetaRow) *string {
	return row.TicketRecordId
}

func ticketArtifactCommentOwner(row ticketArtifactMetaRow) *string {
	return row.CommentRecordId
}

func validateArtifactIds(ids []string) error {
	return validateArtifactIdsWithLimit(ids, "A Ticket")
}

func validateCommentArtifactIds(ids []string) error {
	return validateArtifactIdsWithLimit(ids, "A Comment")
}

func validateArtifactIdsWithLimit(ids []string, subject string) error {
	if len(ids) > MaxTicketArtifacts {
		return validationErr("%s can have at most %d artifacts", subject, MaxTicketArtifacts)
	}
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if strings.TrimSpace(id) == "" {
			return validationErr("Ticket Artifact id is required")
		}
		if _, ok := seen[id]; ok {
			return validationErr("Duplicate Ticket Artifact id %s", id)
		}
		seen[id] = struct{}{}
	}
	return nil
}

func loadArtifactMetaRows(rail miso.Rail, db *gorm.DB, ids []string) (map[string]ticketArtifactMetaRow, error) {
	byId := make(map[string]ticketArtifactMetaRow, len(ids))
	if len(ids) == 0 {
		return byId, nil
	}
	rows := make([]ticketArtifactMetaRow, 0, len(ids))
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableTicketArtifact).
		Select("record_id, ticket_record_id, comment_record_id, position, filename, content_type, size").
		In("record_id", ids).
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to load Ticket Artifacts")
	}
	for _, row := range rows {
		byId[row.RecordId] = row
	}
	return byId, nil
}

func validateAndLoadArtifacts(rail miso.Rail, db *gorm.DB, ids []string, ownerTicketId string) (map[string]ticketArtifactMetaRow, error) {
	return validateAndLoadArtifactsForOwner(rail, db, ids, ownerTicketId, ticketArtifactTicketOwner, ticketArtifactCommentOwner)
}

func validateAndLoadCommentArtifacts(rail miso.Rail, db *gorm.DB, ids []string, ownerCommentId string) (map[string]ticketArtifactMetaRow, error) {
	return validateAndLoadArtifactsForOwner(rail, db, ids, ownerCommentId, ticketArtifactCommentOwner, ticketArtifactTicketOwner)
}

func validateAndLoadArtifactsForOwner(rail miso.Rail, db *gorm.DB, ids []string, ownerId string, ownerOf, otherOf func(ticketArtifactMetaRow) *string) (map[string]ticketArtifactMetaRow, error) {
	byId, err := loadArtifactMetaRows(rail, db, ids)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		row, ok := byId[id]
		if !ok {
			return nil, ticketArtifactNotFoundErr(id)
		}
		if otherOf(row) != nil {
			return nil, ticketArtifactAttachedErr(id)
		}
		if owner := ownerOf(row); owner != nil && (ownerId == "" || *owner != ownerId) {
			return nil, ticketArtifactAttachedErr(id)
		}
	}
	return byId, nil
}

func attachTicketArtifacts(rail miso.Rail, db *gorm.DB, ticketId string, ids []string, loaded map[string]ticketArtifactMetaRow, now atom.Time) ([]TicketArtifact, error) {
	artifacts := make([]TicketArtifact, 0, len(ids))
	for position, id := range ids {
		if err := attachArtifactToOwner(rail, db, id, ticketId, "ticket_record_id", "comment_record_id", position, now); err != nil {
			return nil, err
		}
		artifacts = append(artifacts, artifactMetaFromRow(loaded[id]))
	}
	return artifacts, nil
}

func applyTicketArtifacts(rail miso.Rail, db *gorm.DB, ticketId string, ids []string, loaded map[string]ticketArtifactMetaRow, now atom.Time) ([]string, error) {
	for position, id := range ids {
		row := loaded[id]
		if row.TicketRecordId != nil && *row.TicketRecordId == ticketId && row.Position == position {
			continue
		}
		q := dbquery.NewQuery(rail, db).
			Table(TableTicketArtifact).
			Eq("record_id", id)
		if row.TicketRecordId == nil {
			q = q.IsNull("ticket_record_id").IsNull("comment_record_id")
		} else {
			q = q.Eq("ticket_record_id", ticketId).IsNull("comment_record_id")
		}
		affected, err := q.
			Set("ticket_record_id", ticketId).
			Set("position", position).
			Set("updated_at", now).
			Update()
		if err != nil {
			return nil, errs.Wrapf(err, "failed to attach Ticket Artifact %s", id)
		}
		if affected != 1 {
			return nil, ticketArtifactAttachedErr(id)
		}
	}
	allowed := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		allowed[id] = struct{}{}
	}
	type idRow struct {
		RecordId string `gorm:"column:record_id"`
	}
	rows := make([]idRow, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableTicketArtifact).
		Select("record_id").
		Eq("ticket_record_id", ticketId).
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to load attached Ticket Artifacts")
	}
	removed := make([]string, 0)
	for _, row := range rows {
		if _, ok := allowed[row.RecordId]; !ok {
			removed = append(removed, row.RecordId)
		}
	}
	if len(removed) > 0 {
		if _, err := dbquery.NewQuery(rail, db).
			Table(TableTicketArtifact).
			In("record_id", removed).
			Eq("ticket_record_id", ticketId).
			Delete(); err != nil {
			return nil, errs.Wrapf(err, "failed to delete removed Ticket Artifacts")
		}
	}
	return removed, nil
}

func attachCommentArtifact(rail miso.Rail, db *gorm.DB, commentId string, id string, position int, now atom.Time) error {
	return attachArtifactToOwner(rail, db, id, commentId, "comment_record_id", "ticket_record_id", position, now)
}

func attachArtifactToOwner(rail miso.Rail, db *gorm.DB, id, ownerId, ownerColumn, otherColumn string, position int, now atom.Time) error {
	affected, err := dbquery.NewQuery(rail, db).
		Table(TableTicketArtifact).
		Eq("record_id", id).
		IsNull(ownerColumn).
		IsNull(otherColumn).
		Set(ownerColumn, ownerId).
		Set("position", position).
		Set("updated_at", now).
		Update()
	if err != nil {
		return errs.Wrapf(err, "failed to attach Ticket Artifact %s", id)
	}
	if affected != 1 {
		return ticketArtifactAttachedErr(id)
	}
	return nil
}

func applyCommentArtifacts(rail miso.Rail, db *gorm.DB, commentId string, ids []string, loaded map[string]ticketArtifactMetaRow, now atom.Time) ([]TicketArtifact, error) {
	for position, id := range ids {
		row := loaded[id]
		if row.CommentRecordId != nil && *row.CommentRecordId == commentId && row.Position == position {
			continue
		}
		if row.CommentRecordId == nil {
			if err := attachCommentArtifact(rail, db, commentId, id, position, now); err != nil {
				return nil, err
			}
			continue
		}
		affected, err := dbquery.NewQuery(rail, db).
			Table(TableTicketArtifact).
			Eq("record_id", id).
			Eq("comment_record_id", commentId).
			IsNull("ticket_record_id").
			Set("comment_record_id", commentId).
			Set("position", position).
			Set("updated_at", now).
			Update()
		if err != nil {
			return nil, errs.Wrapf(err, "failed to attach Ticket Artifact %s", id)
		}
		if affected != 1 {
			return nil, ticketArtifactAttachedErr(id)
		}
	}
	detach := dbquery.NewQuery(rail, db).
		Table(TableTicketArtifact).
		Eq("comment_record_id", commentId)
	if len(ids) > 0 {
		detach = detach.NotIn("record_id", ids)
	}
	if _, err := detach.
		Set("comment_record_id", nil).
		Set("position", 0).
		Set("updated_at", now).
		Update(); err != nil {
		return nil, errs.Wrapf(err, "failed to detach removed comment Ticket Artifacts")
	}
	artifacts := make([]TicketArtifact, 0, len(ids))
	for _, id := range ids {
		artifacts = append(artifacts, artifactMetaFromRow(loaded[id]))
	}
	return artifacts, nil
}

func loadArtifactsForComments(rail miso.Rail, db *gorm.DB, commentIds []string) (map[string][]TicketArtifact, error) {
	return loadArtifactsForOwner(rail, db, commentIds, "comment_record_id", ticketArtifactCommentOwner)
}

func deleteCommentArtifacts(rail miso.Rail, db *gorm.DB, commentId string) ([]string, error) {
	type idRow struct {
		RecordId string `gorm:"column:record_id"`
	}
	rows := make([]idRow, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableTicketArtifact).
		Select("record_id").
		Eq("comment_record_id", commentId).
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to load comment Ticket Artifacts")
	}
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.RecordId)
	}
	if len(ids) == 0 {
		return ids, nil
	}
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableTicketArtifact).
		Eq("comment_record_id", commentId).
		Delete(); err != nil {
		return nil, errs.Wrapf(err, "failed to delete comment Ticket Artifacts")
	}
	return ids, nil
}

func loadTicketArtifacts(rail miso.Rail, db *gorm.DB, ticketId string) ([]TicketArtifact, error) {
	byTicket, err := loadArtifactsForTickets(rail, db, []string{ticketId})
	if err != nil {
		return nil, err
	}
	artifacts := byTicket[ticketId]
	if artifacts == nil {
		artifacts = make([]TicketArtifact, 0)
	}
	return artifacts, nil
}

func loadArtifactsForTickets(rail miso.Rail, db *gorm.DB, ticketIds []string) (map[string][]TicketArtifact, error) {
	return loadArtifactsForOwner(rail, db, ticketIds, "ticket_record_id", ticketArtifactTicketOwner)
}

func loadArtifactsForOwner(rail miso.Rail, db *gorm.DB, ownerIds []string, ownerColumn string, ownerOf func(ticketArtifactMetaRow) *string) (map[string][]TicketArtifact, error) {
	byOwner := make(map[string][]TicketArtifact, len(ownerIds))
	if len(ownerIds) == 0 {
		return byOwner, nil
	}
	rows := make([]ticketArtifactMetaRow, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableTicketArtifact).
		Select("record_id, ticket_record_id, comment_record_id, position, filename, content_type, size").
		In(ownerColumn, ownerIds).
		Order(ownerColumn).
		OrderAsc("position").
		OrderAsc("record_id").
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to load Ticket Artifacts")
	}
	for _, row := range rows {
		owner := ownerOf(row)
		if owner == nil {
			continue
		}
		byOwner[*owner] = append(byOwner[*owner], artifactMetaFromRow(row))
	}
	return byOwner, nil
}

// DeleteUnboundArtifactsBeforeTx requires the caller to hold LockImageLifecycle and a transaction.
func DeleteUnboundArtifactsBeforeTx(rail miso.Rail, db *gorm.DB, cutoffMillis int64) ([]string, error) {
	type ageRow struct {
		RecordId  string
		CreatedAt atom.Time
	}
	rows := make([]ageRow, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableTicketArtifact).
		Select("record_id, created_at").
		IsNull("ticket_record_id").
		IsNull("comment_record_id").
		IsNull("agent_chat_session_id").
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to load unbound Ticket Artifacts")
	}
	cutoff := time.UnixMilli(cutoffMillis)
	ids := make([]string, 0)
	for _, row := range rows {
		if row.CreatedAt.Time.Before(cutoff) {
			ids = append(ids, row.RecordId)
		}
	}
	if len(ids) == 0 {
		return ids, nil
	}
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableTicketArtifact).
		In("record_id", ids).
		IsNull("ticket_record_id").
		IsNull("comment_record_id").
		IsNull("agent_chat_session_id").
		Delete(); err != nil {
		return nil, errs.Wrapf(err, "failed to delete unbound Ticket Artifacts")
	}
	return ids, nil
}

func RemoveArtifactFiles(rail miso.Rail, ids []string) {
	for _, id := range ids {
		if strings.TrimSpace(id) == "" {
			continue
		}
		path := artifactFilePath(id)
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			rail.Warnf("Failed to remove Ticket Artifact file %s: %v", path, err)
		}
	}
}

func RemoveAgentChatArtifactsBeforeTx(rail miso.Rail, tx *gorm.DB, sessionId string) ([]string, error) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return make([]string, 0), nil
	}
	rows := make([]struct {
		RecordId string `gorm:"column:record_id"`
	}, 0)
	if _, err := dbquery.NewQuery(rail, tx).
		Table(TableTicketArtifact).
		Select("record_id").
		Eq("agent_chat_session_id", id).
		IsNull("ticket_record_id").
		IsNull("comment_record_id").
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to load Agent Chat Ticket Artifacts")
	}
	removed := make([]string, 0, len(rows))
	for _, row := range rows {
		removed = append(removed, row.RecordId)
	}
	if len(removed) > 0 {
		if _, err := dbquery.NewQuery(rail, tx).
			Table(TableTicketArtifact).
			Eq("agent_chat_session_id", id).
			IsNull("ticket_record_id").
			IsNull("comment_record_id").
			Delete(); err != nil {
			return nil, errs.Wrapf(err, "failed to delete Agent Chat Ticket Artifacts")
		}
	}
	if err := dbquery.NewQuery(rail, tx).
		Table(TableTicketArtifact).
		Eq("agent_chat_session_id", id).
		NotInsertModelFields().
		Set("agent_chat_session_id", nil).
		Set("updated_at", atom.Now()).
		UpdateAny(); err != nil {
		return nil, errs.Wrapf(err, "failed to clear Agent Chat Ticket Artifact attachments")
	}
	return removed, nil
}

type RemoveAgentChatArtifactResult struct {
	SessionId  string
	ArtifactId string
}

func RemoveAgentChatArtifact(rail miso.Rail, db *gorm.DB, sessionId, artifactId string) (RemoveAgentChatArtifactResult, error) {
	session := strings.TrimSpace(sessionId)
	if session == "" {
		return RemoveAgentChatArtifactResult{}, validationErr("Session id is required")
	}
	artifact := strings.TrimSpace(artifactId)
	if artifact == "" {
		return RemoveAgentChatArtifactResult{}, validationErr("Ticket Artifact id is required")
	}
	unlock := agentChatLocks.Lock(session)
	_, found, err := FindAgentChatRow(rail, db, session)
	if err != nil {
		unlock()
		return RemoveAgentChatArtifactResult{}, err
	}
	if !found {
		unlock()
		return RemoveAgentChatArtifactResult{}, errs.NewErrfCode(ErrCodeAgentChatNotFound, "Agent Chat %s not found", session)
	}
	unlockImages := LockImageLifecycle()
	var removed []string
	err = db.Transaction(func(tx *gorm.DB) error {
		var row struct {
			RecordId           string  `gorm:"column:record_id"`
			TicketRecordId     *string `gorm:"column:ticket_record_id"`
			CommentRecordId    *string `gorm:"column:comment_record_id"`
			AgentChatSessionId *string `gorm:"column:agent_chat_session_id"`
		}
		n, err := dbquery.NewQuery(rail, tx).
			Table(TableTicketArtifact).
			Select("record_id, ticket_record_id, comment_record_id, agent_chat_session_id").
			Eq("record_id", artifact).
			Scan(&row)
		if err != nil {
			return errs.Wrapf(err, "failed to load Ticket Artifact %s", artifact)
		}
		if n < 1 {
			return ticketArtifactNotFoundErr(artifact)
		}
		if row.AgentChatSessionId == nil || *row.AgentChatSessionId != session {
			return validationErr("Ticket Artifact %s is not linked to Agent Chat %s", artifact, session)
		}
		if row.TicketRecordId == nil && row.CommentRecordId == nil {
			affected, err := dbquery.NewQuery(rail, tx).
				Table(TableTicketArtifact).
				Eq("record_id", artifact).
				Eq("agent_chat_session_id", session).
				IsNull("ticket_record_id").
				IsNull("comment_record_id").
				Delete()
			if err != nil {
				return errs.Wrapf(err, "failed to delete Ticket Artifact %s", artifact)
			}
			if affected != 1 {
				return ticketArtifactNotFoundErr(artifact)
			}
			removed = append(removed, artifact)
			return nil
		}
		if err := dbquery.NewQuery(rail, tx).
			Table(TableTicketArtifact).
			Eq("record_id", artifact).
			Eq("agent_chat_session_id", session).
			NotInsertModelFields().
			Set("agent_chat_session_id", nil).
			Set("updated_at", atom.Now()).
			UpdateAny(); err != nil {
			return errs.Wrapf(err, "failed to detach Ticket Artifact %s from Agent Chat", artifact)
		}
		return nil
	})
	if err != nil {
		unlockImages()
		unlock()
		return RemoveAgentChatArtifactResult{}, err
	}
	RemoveArtifactFiles(rail, removed)
	unlockImages()
	unlock()
	NotifyAgentChatRefresh(session)
	return RemoveAgentChatArtifactResult{SessionId: session, ArtifactId: artifact}, nil
}

func ListChatArtifacts(rail miso.Rail, db *gorm.DB, sessionId string) ([]TicketArtifact, error) {
	artifacts := make([]TicketArtifact, 0)
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return artifacts, nil
	}
	rows := make([]ticketArtifactRow, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableTicketArtifact).
		Eq("agent_chat_session_id", id).
		OrderDesc("created_at").
		OrderDesc("record_id").
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to list Agent Chat Ticket Artifacts")
	}
	for _, row := range rows {
		meta := artifactMeta(row)
		meta.CreatedAt = row.CreatedAt.UnixMilli()
		artifacts = append(artifacts, meta)
	}
	return artifacts, nil
}
