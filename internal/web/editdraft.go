package web

import (
	"github.com/CurtisNewbie/ticketbox/internal/editdraft"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
)

type SaveTicketEditReq struct {
	RecordId            string   `json:"recordId"`
	TicketId            string   `json:"ticketId"`
	Title               string   `json:"title"`
	Home                string   `json:"home"`
	Description         string   `json:"description"`
	Prioritized         bool     `json:"prioritized"`
	EditedAt            int64    `json:"editedAt"`
	ImageIds            []string `json:"imageIds"`
	Recurrence          string   `json:"recurrence"`
	RecurrenceWeekday   int      `json:"recurrenceWeekday"`
	RecurrenceMonthDay  int      `json:"recurrenceMonthDay"`
	RecurrenceStartTime string   `json:"recurrenceStartTime"`
	RecurrenceEndTime   string   `json:"recurrenceEndTime"`
}

type GetTicketEditReq struct {
	TicketId string `json:"ticketId" form:"ticketId"`
}

type DiscardTicketEditReq struct {
	RecordId string `json:"recordId"`
}

type SaveNewTicketEditReq struct {
	RecordId            string   `json:"recordId"`
	Title               string   `json:"title"`
	Home                string   `json:"home"`
	Description         string   `json:"description"`
	Status              string   `json:"status"`
	EditedAt            int64    `json:"editedAt"`
	ImageIds            []string `json:"imageIds"`
	FollowUpOf          string   `json:"followUpOf"`
	Recurrence          string   `json:"recurrence"`
	RecurrenceWeekday   int      `json:"recurrenceWeekday"`
	RecurrenceMonthDay  int      `json:"recurrenceMonthDay"`
	RecurrenceStartTime string   `json:"recurrenceStartTime"`
	RecurrenceEndTime   string   `json:"recurrenceEndTime"`
}

type ListTicketEditsReq struct{}

type ListTicketEditsRes struct {
	Edits []editdraft.TicketEditEntry `json:"edits"`
}

type ListNewTicketEditsReq struct{}

type ListNewTicketEditsRes struct {
	Edits []editdraft.NewTicketEditEntry `json:"edits"`
}

type DiscardNewTicketEditReq struct {
	RecordId string `json:"recordId"`
}

type EmptyRes struct{}

// misoapi-http: POST /edit-draft/ticket/save
// misoapi-desc: Save an existing ticket's unsaved edit
func SaveTicketEdit(inb *miso.Inbound, req SaveTicketEditReq) (editdraft.TicketEditEntry, error) {
	return editdraft.SaveTicketEdit(inb.Rail(), sqlite.GetDB(), editdraft.TicketEditParam{
		RecordId:            req.RecordId,
		TicketId:            req.TicketId,
		Title:               req.Title,
		Home:                req.Home,
		Description:         req.Description,
		Prioritized:         req.Prioritized,
		EditedAt:            req.EditedAt,
		ImageIds:            req.ImageIds,
		Recurrence:          req.Recurrence,
		RecurrenceWeekday:   req.RecurrenceWeekday,
		RecurrenceMonthDay:  req.RecurrenceMonthDay,
		RecurrenceStartTime: req.RecurrenceStartTime,
		RecurrenceEndTime:   req.RecurrenceEndTime,
	})
}

// misoapi-http: GET /edit-draft/ticket
// misoapi-desc: Get an existing ticket's unsaved edit
func GetTicketEdit(inb *miso.Inbound, req GetTicketEditReq) (*editdraft.TicketEditEntry, error) {
	return editdraft.GetTicketEdit(inb.Rail(), sqlite.GetDB(), req.TicketId)
}

// misoapi-http: POST /edit-draft/ticket/discard
// misoapi-desc: Discard an existing ticket's unsaved edit
func DiscardTicketEdit(inb *miso.Inbound, req DiscardTicketEditReq) (EmptyRes, error) {
	if err := editdraft.DiscardTicketEdit(inb.Rail(), sqlite.GetDB(), req.RecordId); err != nil {
		return EmptyRes{}, err
	}
	return EmptyRes{}, nil
}

// misoapi-http: GET /edit-draft/ticket/list
// misoapi-desc: List existing ticket unsaved edits
func ListTicketEdits(inb *miso.Inbound, req ListTicketEditsReq) (ListTicketEditsRes, error) {
	edits, err := editdraft.ListTicketEdits(inb.Rail(), sqlite.GetDB())
	if err != nil {
		return ListTicketEditsRes{}, err
	}
	return ListTicketEditsRes{Edits: edits}, nil
}

// misoapi-http: POST /edit-draft/new/save
// misoapi-desc: Save a new ticket's unsaved edit
func SaveNewTicketEdit(inb *miso.Inbound, req SaveNewTicketEditReq) (editdraft.NewTicketEditEntry, error) {
	return editdraft.SaveNewTicketEdit(inb.Rail(), sqlite.GetDB(), editdraft.NewTicketEditParam{
		RecordId:            req.RecordId,
		Title:               req.Title,
		Home:                req.Home,
		Description:         req.Description,
		Status:              req.Status,
		EditedAt:            req.EditedAt,
		ImageIds:            req.ImageIds,
		FollowUpOf:          req.FollowUpOf,
		Recurrence:          req.Recurrence,
		RecurrenceWeekday:   req.RecurrenceWeekday,
		RecurrenceMonthDay:  req.RecurrenceMonthDay,
		RecurrenceStartTime: req.RecurrenceStartTime,
		RecurrenceEndTime:   req.RecurrenceEndTime,
	})
}

// misoapi-http: GET /edit-draft/new/list
// misoapi-desc: List new ticket unsaved edits
func ListNewTicketEdits(inb *miso.Inbound, req ListNewTicketEditsReq) (ListNewTicketEditsRes, error) {
	edits, err := editdraft.ListNewTicketEdits(inb.Rail(), sqlite.GetDB())
	if err != nil {
		return ListNewTicketEditsRes{}, err
	}
	return ListNewTicketEditsRes{Edits: edits}, nil
}

// misoapi-http: POST /edit-draft/new/discard
// misoapi-desc: Discard a new ticket's unsaved edit
func DiscardNewTicketEdit(inb *miso.Inbound, req DiscardNewTicketEditReq) (EmptyRes, error) {
	if err := editdraft.DiscardNewTicketEdit(inb.Rail(), sqlite.GetDB(), req.RecordId); err != nil {
		return EmptyRes{}, err
	}
	return EmptyRes{}, nil
}
