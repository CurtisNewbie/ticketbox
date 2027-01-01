package web

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/remote"
	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
)

type CreateTicketReq struct {
	Title               string   `json:"title"`
	Home                string   `json:"home"`
	Description         string   `json:"description"`
	Status              string   `json:"status"`
	ImageIds            []string `json:"imageIds"`
	FollowUpOf          string   `json:"followUpOf"`
	Recurrence          string   `json:"recurrence"`
	RecurrenceWeekday   int      `json:"recurrenceWeekday"`
	RecurrenceMonthDay  int      `json:"recurrenceMonthDay"`
	RecurrenceStartTime string   `json:"recurrenceStartTime"`
	RecurrenceEndTime   string   `json:"recurrenceEndTime"`
}

type ListTicketReq struct {
	Page     int      `json:"page" form:"page"`
	Size     int      `json:"size" form:"size"`
	Q        string   `json:"q" form:"q"`
	Home     string   `json:"home" form:"home"`
	Statuses []string `json:"status" form:"status"`
}

type ListTicketRes struct {
	Page        int             `json:"page"`
	Size        int             `json:"size"`
	Total       int64           `json:"total"`
	Statuses    []ticket.Status `json:"statuses"`
	MaxTitleLen int             `json:"maxTitleLen"`
	MaxHomeLen  int             `json:"maxHomeLen"`
	Tickets     []ticket.Entry  `json:"tickets"`
}

type StatusTicketReq struct {
	RecordId string `json:"id"`
	Status   string `json:"status"`
	Remark   string `json:"remark"`
}

type UpdateTicketReq struct {
	RecordId            string   `json:"id"`
	Title               string   `json:"title"`
	Home                string   `json:"home"`
	Description         string   `json:"description"`
	Prioritized         *bool    `json:"prioritized"`
	ImageIds            []string `json:"imageIds"`
	Recurrence          string   `json:"recurrence"`
	RecurrenceWeekday   int      `json:"recurrenceWeekday"`
	RecurrenceMonthDay  int      `json:"recurrenceMonthDay"`
	RecurrenceStartTime string   `json:"recurrenceStartTime"`
	RecurrenceEndTime   string   `json:"recurrenceEndTime"`
}

type TicketIDReq struct {
	RecordId string `json:"id"`
}

type GetTicketReq struct {
	RecordId string `json:"id" form:"id"`
}

type CommentTicketReq struct {
	RecordId string   `json:"id"`
	Content  string   `json:"content"`
	Source   string   `json:"source"`
	ImageIds []string `json:"imageIds"`
}

type UpdateCommentReq struct {
	RecordId  string   `json:"id"`
	CommentId string   `json:"commentId"`
	Content   string   `json:"content"`
	ImageIds  []string `json:"imageIds"`
}

type DeleteCommentReq struct {
	RecordId  string `json:"id"`
	CommentId string `json:"commentId"`
}

type DeleteCommentRes struct {
	RecordId           string `json:"id"`
	CommentCount       int    `json:"commentCount"`
	UnreadCommentCount int    `json:"unreadCommentCount"`
}

type ListTicketCommentsReq struct {
	RecordId string `json:"id" form:"id"`
}

type TicketAttachmentReq struct {
	RecordId string `json:"id" form:"id"`
}

type TicketAttachmentRes struct {
	AgentAttachment    *ticket.AgentAttachment `json:"agentAttachment"`
	AgentChatSessionId string                  `json:"agentChatSessionId"`
}

type ListTicketCommentsRes struct {
	Comments  []ticket.Comment `json:"comments"`
	MaxImages int              `json:"maxImages"`
}

type MarkCommentsReadRes struct {
	RecordId           string `json:"id"`
	UnreadCommentCount int    `json:"unreadCommentCount"`
}

// misoapi-http: GET /ticket/events
// misoapi-desc: Stream Ticket change signals
// misoapi-raw
func TicketEvents(inb *miso.Inbound) {
	changes, unsubscribe := ticket.SubscribeTicketChanges()
	defer unsubscribe()
	agentChanges, unsubscribeAgent := ticket.SubscribeAgentAttachmentChanges()
	defer unsubscribeAgent()
	agentStateChanges, unsubscribeAgentState := ticket.SubscribeAgentAttachmentStateChanges()
	defer unsubscribeAgentState()
	agentChatChanges, unsubscribeAgentChat := ticket.SubscribeAgentChatChanges()
	defer unsubscribeAgentChat()
	agentChatEvents, unsubscribeAgentChatEvents := ticket.SubscribeAgentChatEvents()
	defer unsubscribeAgentChatEvents()
	workerChanges, unsubscribeWorker := ticket.SubscribeWorkerChanges()
	defer unsubscribeWorker()
	linkUsed, unsubscribeLinkUsed := remote.SubscribeLinkUsed()
	defer unsubscribeLinkUsed()

	w := inb.Writer()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)
	flusher, _ := w.(http.Flusher)
	if flusher != nil {
		flusher.Flush()
	}
	writeEvent := func(eventName, label string, payload []byte) bool {
		if _, err := w.Write([]byte("event: " + eventName + "\ndata: " + string(payload) + "\n\n")); err != nil {
			inb.Rail().Warnf("failed to write %s event: %v", label, err)
			return false
		}
		if flusher != nil {
			flusher.Flush()
		}
		return true
	}
	writeAgentAttachmentsChanged := func(ticketIds []string) bool {
		payload, err := json.Marshal(ticket.AgentAttachmentsChanged{TicketIds: ticketIds})
		if err != nil {
			inb.Rail().Warnf("failed to encode agent attachment change event: %v", err)
			return true
		}
		return writeEvent(ticket.EventAgentAttachmentsChanged, "agent attachment change", payload)
	}
	writeAgentChatsChanged := func(sessionIds []string) bool {
		payload, err := json.Marshal(ticket.AgentChatsChanged{SessionIds: sessionIds})
		if err != nil {
			inb.Rail().Warnf("failed to encode agent chat change event: %v", err)
			return true
		}
		return writeEvent(ticket.EventAgentChatsChanged, "agent chat change", payload)
	}
	writeAgentChatEvent := func(event ticket.AgentChatEvent) bool {
		var payload []byte
		var err error
		if event.Type == ticket.AgentChatEventDelta {
			payload, err = json.Marshal(struct {
				SessionId          string `json:"sessionId"`
				Type               string `json:"type"`
				AssistantMessageId string `json:"assistantMessageId"`
				Ordinal            int    `json:"ordinal"`
				Delta              string `json:"delta"`
			}{event.SessionId, event.Type, event.AssistantMessageId, event.Ordinal, event.Delta})
		} else {
			payload, err = json.Marshal(struct {
				SessionId string `json:"sessionId"`
				Type      string `json:"type"`
			}{event.SessionId, event.Type})
		}
		if err != nil {
			inb.Rail().Warnf("failed to encode agent chat event: %v", err)
			return true
		}
		return writeEvent(ticket.EventAgentChat, "agent chat", payload)
	}

	ctx := inb.Request().Context()
	sessionEnded := watchRemoteSession(inb.Rail(), inb.Request())
	for {
		select {
		case <-ctx.Done():
			return
		case <-sessionEnded:
			return
		case _, ok := <-changes:
			if !ok || ctx.Err() != nil {
				return
			}
			if !writeEvent(ticket.EventTicketsChanged, "ticket change", []byte("changed")) {
				return
			}
		case ticketIds, ok := <-agentChanges:
			if !ok || ctx.Err() != nil {
				return
			}
			if !writeAgentAttachmentsChanged(ticketIds) {
				return
			}
		case ticketIds, ok := <-agentStateChanges:
			if !ok || ctx.Err() != nil {
				return
			}
			if !writeAgentAttachmentsChanged(ticketIds) {
				return
			}
		case sessionIds, ok := <-agentChatChanges:
			if !ok || ctx.Err() != nil {
				return
			}
			if !writeAgentChatsChanged(sessionIds) {
				return
			}
		case event, ok := <-agentChatEvents:
			if !ok || ctx.Err() != nil {
				return
			}
			if !writeAgentChatEvent(event) {
				return
			}
		case _, ok := <-workerChanges:
			if !ok || ctx.Err() != nil {
				return
			}
			if !writeEvent(ticket.EventWorkersChanged, "worker change", []byte("changed")) {
				return
			}
		case _, ok := <-linkUsed:
			if !ok || ctx.Err() != nil {
				return
			}
			if !writeEvent(remote.EventLinkUsed, "remote link used", []byte("used")) {
				return
			}
		}
	}
}

const remoteExpiryCheckInterval = 200 * time.Millisecond

func watchRemoteSession(rail miso.Rail, r *http.Request) <-chan struct{} {
	if remote.IsLoopbackRequest(r) {
		return nil
	}
	authSession, ok := remoteAuthSessionFromRequest(r)
	ended := make(chan struct{})
	if !ok {
		rail.Warnf("Missing authenticated Remote Session for event stream")
		close(ended)
		return ended
	}
	revoked, unsubscribe := remote.SubscribeSessionRevocation(authSession.Session.ID)
	go func() {
		defer unsubscribe()
		defer close(ended)
		active, err := remote.SessionActive(rail, sqlite.GetDB(), authSession.Token, remoteNow())
		if err != nil {
			rail.Warnf("Failed to validate Remote Session for event stream: %v", err)
			return
		}
		if !active {
			return
		}
		expiresAt := authSession.Session.ExpiresAt
		if remoteNow() >= expiresAt {
			return
		}
		ticker := time.NewTicker(remoteExpiryCheckInterval)
		defer ticker.Stop()
		for {
			select {
			case <-r.Context().Done():
				return
			case <-revoked:
				return
			case <-ticker.C:
				if remoteNow() >= expiresAt {
					return
				}
			}
		}
	}()
	return ended
}

// misoapi-http: POST /ticket/create
// misoapi-desc: Create a ticket in draft or ready; optional followUpOf names an existing non-deleted Previous Ticket record id; optional recurrence is daily, weekly or monthly with recurrenceWeekday (1-7, Monday-Sunday; weekly only), recurrenceMonthDay (1-31; monthly only), recurrenceStartTime and recurrenceEndTime (HH:MM, end after start), requires draft status; the response exposes the computed next recurrence window
func CreateTicket(inb *miso.Inbound, req CreateTicketReq) (ticket.Entry, error) {
	return ticket.Create(inb.Rail(), sqlite.GetDB(), ticket.CreateParam{
		Title:               req.Title,
		Home:                req.Home,
		Description:         req.Description,
		Status:              req.Status,
		ImageIds:            req.ImageIds,
		FollowUpOf:          req.FollowUpOf,
		Recurrence:          req.Recurrence,
		RecurrenceWeekday:   req.RecurrenceWeekday,
		RecurrenceMonthDay:  req.RecurrenceMonthDay,
		RecurrenceStartTime: req.RecurrenceStartTime,
		RecurrenceEndTime:   req.RecurrenceEndTime,
	})
}

// misoapi-http: GET /ticket/get
// misoapi-desc: Fetch one ticket Entry by record id, including deleted tickets with restorable true
func GetTicket(inb *miso.Inbound, req GetTicketReq) (ticket.Entry, error) {
	return spawn.GetTicket(inb.Rail(), sqlite.GetDB(), req.RecordId, spawnChecker)
}

// misoapi-http: POST /ticket/status
// misoapi-desc: Move a ticket to another status
func StatusTicket(inb *miso.Inbound, req StatusTicketReq) (ticket.Entry, error) {
	return ticket.Transition(inb.Rail(), sqlite.GetDB(), req.RecordId, req.Status, req.Remark)
}

// misoapi-http: POST /ticket/update
// misoapi-desc: Edit a ticket title, home, description, prioritized flag (omitted preserves it) and draft recurrence fields (recurrence, recurrenceWeekday, recurrenceMonthDay, recurrenceStartTime, recurrenceEndTime); recurrence changes require draft status and recompute the next recurrence window, unchanged schedule fields keep the stored window; omitted or null imageIds keeps attached Ticket Images, [] removes all, a list replaces the ordered set
func UpdateTicket(inb *miso.Inbound, req UpdateTicketReq) (ticket.Entry, error) {
	return ticket.Update(inb.Rail(), sqlite.GetDB(), ticket.UpdateParam{
		RecordId:            req.RecordId,
		Title:               req.Title,
		Home:                req.Home,
		Description:         req.Description,
		Prioritized:         req.Prioritized,
		ImageIds:            req.ImageIds,
		Recurrence:          req.Recurrence,
		RecurrenceWeekday:   req.RecurrenceWeekday,
		RecurrenceMonthDay:  req.RecurrenceMonthDay,
		RecurrenceStartTime: req.RecurrenceStartTime,
		RecurrenceEndTime:   req.RecurrenceEndTime,
	})
}

// misoapi-http: POST /ticket/comment
// misoapi-desc: Append a comment to a ticket; optional source is agent (default) or user; optional imageIds binds ordered unbound Ticket Images (at most 20); content may be empty only when imageIds is non-empty; response includes the created comment with sourceLabel and ordered images[] metadata
func CommentTicket(inb *miso.Inbound, req CommentTicketReq) (ticket.Comment, error) {
	comment, err := ticket.AppendCommentWithImages(inb.Rail(), sqlite.GetDB(), ticket.AppendCommentParam{
		RecordId: req.RecordId,
		Content:  req.Content,
		Source:   req.Source,
		ImageIds: req.ImageIds,
	})
	if err != nil {
		return ticket.Comment{}, err
	}
	if comment.Source == ticket.CommentSourceUser {
		spawn.DispatchCommentEvent(inb.Rail(), sqlite.GetDB(), strings.TrimSpace(req.RecordId), comment)
	}
	return comment, nil
}

// misoapi-http: POST /ticket/comment/update
// misoapi-desc: Edit a comment's content and images; imageIds omitted or null keeps attached comment Ticket Images, [] removes all, a list replaces the ordered set; keeps source, sourceLabel and original time and sets editedAt to server now; resulting empty content with no images is rejected
func UpdateComment(inb *miso.Inbound, req UpdateCommentReq) (ticket.Comment, error) {
	return ticket.UpdateComment(inb.Rail(), sqlite.GetDB(), ticket.UpdateCommentParam{
		RecordId:  req.RecordId,
		CommentId: req.CommentId,
		Content:   req.Content,
		ImageIds:  req.ImageIds,
	})
}

// misoapi-http: POST /ticket/comment/delete
// misoapi-desc: Permanently delete a comment and its images; returns id, commentCount and unreadCommentCount
func DeleteComment(inb *miso.Inbound, req DeleteCommentReq) (DeleteCommentRes, error) {
	res, err := ticket.DeleteComment(inb.Rail(), sqlite.GetDB(), ticket.DeleteCommentParam{
		RecordId:  req.RecordId,
		CommentId: req.CommentId,
	})
	if err != nil {
		return DeleteCommentRes{}, err
	}
	return DeleteCommentRes{
		RecordId:           res.RecordId,
		CommentCount:       res.CommentCount,
		UnreadCommentCount: res.UnreadCommentCount,
	}, nil
}

// misoapi-http: GET /ticket/comments
// misoapi-desc: List a ticket's comments, newest first, with the per-comment image cap in maxImages; each comment includes id, content, time, source, sourceLabel, optional editedAt and ordered images[] metadata {id, filename, contentType, size, url} with [] when none; editedAt is omitted until the comment is edited; comment images download through GET /ticket/image?id=<imageId>
func ListTicketComments(inb *miso.Inbound, req ListTicketCommentsReq) (ListTicketCommentsRes, error) {
	comments, err := ticket.ListComments(inb.Rail(), sqlite.GetDB(), req.RecordId)
	if err != nil {
		return ListTicketCommentsRes{}, err
	}
	return ListTicketCommentsRes{Comments: comments, MaxImages: ticket.MaxTicketImages}, nil
}

// misoapi-http: POST /ticket/comments/read
// misoapi-desc: Mark a ticket's comments read
func MarkCommentsRead(inb *miso.Inbound, req TicketIDReq) (MarkCommentsReadRes, error) {
	res, err := ticket.MarkCommentsRead(inb.Rail(), sqlite.GetDB(), req.RecordId)
	if err != nil {
		return MarkCommentsReadRes{}, err
	}
	return MarkCommentsReadRes{RecordId: res.RecordId, UnreadCommentCount: res.UnreadCommentCount}, nil
}

// misoapi-http: GET /ticket/attachment
// misoapi-desc: Fetch a ticket's current Agent Attachment
func GetTicketAttachment(inb *miso.Inbound, req TicketAttachmentReq) (TicketAttachmentRes, error) {
	attachment, err := spawn.GetTicketAttachment(inb.Rail(), sqlite.GetDB(), req.RecordId, spawnChecker)
	if err != nil {
		return TicketAttachmentRes{}, err
	}
	return TicketAttachmentRes{AgentAttachment: attachment.AgentAttachment, AgentChatSessionId: attachment.AgentChatSessionId}, nil
}

// misoapi-http: GET /ticket/list
// misoapi-desc: List tickets, paged and filtered
func ListTickets(inb *miso.Inbound, req ListTicketReq) (ListTicketRes, error) {
	return listTickets(inb.Rail(), req, false)
}

// misoapi-http: GET /ticket/deleted
// misoapi-desc: List deleted tickets, paged and filtered
func ListDeletedTickets(inb *miso.Inbound, req ListTicketReq) (ListTicketRes, error) {
	return listTickets(inb.Rail(), req, true)
}

// misoapi-http: POST /ticket/delete
// misoapi-desc: Delete a ticket
func DeleteTicket(inb *miso.Inbound, req TicketIDReq) (ticket.Entry, error) {
	return ticket.Delete(inb.Rail(), sqlite.GetDB(), req.RecordId)
}

// misoapi-http: POST /ticket/restore
// misoapi-desc: Restore a deleted ticket
func RestoreTicket(inb *miso.Inbound, req TicketIDReq) (ticket.Entry, error) {
	return ticket.Restore(inb.Rail(), sqlite.GetDB(), req.RecordId)
}

func listTickets(rail miso.Rail, req ListTicketReq, deleted bool) (ListTicketRes, error) {
	param := ticket.ListParam{
		Page:     req.Page,
		Size:     req.Size,
		Keyword:  strings.TrimSpace(req.Q),
		Home:     strings.TrimSpace(req.Home),
		Statuses: req.Statuses,
	}
	res, err := spawn.ListTickets(rail, sqlite.GetDB(), param, deleted, spawnChecker)
	if err != nil {
		return ListTicketRes{}, err
	}
	return ListTicketRes{
		Page:        res.Page,
		Size:        res.Size,
		Total:       res.Total,
		Statuses:    ticket.Statuses(),
		MaxTitleLen: ticket.MaxTitleLen,
		MaxHomeLen:  ticket.MaxHomeLen,
		Tickets:     res.Tickets,
	}, nil
}
