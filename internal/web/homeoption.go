package web

import (
	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/CurtisNewbie/ticketbox/internal/worker"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
)

type CreateHomeOptionReq struct {
	Name         string `json:"name"`
	AbsolutePath string `json:"absolutePath"`
	ExtraPrompt  string `json:"extraPrompt"`
	MaxWorkers   *int   `json:"maxWorkers"`
}

type ListHomeOptionReq struct {
	Page int    `json:"page" form:"page"`
	Size int    `json:"size" form:"size"`
	Q    string `json:"q" form:"q"`
}

type ListHomeOptionRes struct {
	Page        int                `json:"page"`
	Size        int                `json:"size"`
	Total       int64              `json:"total"`
	MaxNameLen  int                `json:"maxNameLen"`
	HomeOptions []homeoption.Entry `json:"homeOptions"`
}

type UpdateHomeOptionReq struct {
	RecordId     string `json:"id"`
	Name         string `json:"name"`
	AbsolutePath string `json:"absolutePath"`
	ExtraPrompt  string `json:"extraPrompt"`
	MaxWorkers   *int   `json:"maxWorkers"`
}

type HomeOptionIDReq struct {
	RecordId string `json:"id"`
}

// misoapi-http: GET /home-option/list
// misoapi-desc: List active Home Options, paged and searched
func ListHomeOptions(inb *miso.Inbound, req ListHomeOptionReq) (ListHomeOptionRes, error) {
	res, err := homeoption.List(inb.Rail(), sqlite.GetDB(), homeoption.ListParam{
		Page:    req.Page,
		Size:    req.Size,
		Keyword: req.Q,
	})
	if err != nil {
		return ListHomeOptionRes{}, err
	}
	return ListHomeOptionRes{
		Page:        res.Page,
		Size:        res.Size,
		Total:       res.Total,
		MaxNameLen:  homeoption.MaxNameLen,
		HomeOptions: res.HomeOptions,
	}, nil
}

// misoapi-http: POST /home-option/create
// misoapi-desc: Create a Home Option; maxWorkers is optional and defaults to 1 when omitted or null, otherwise it must be an integer from 1 to 10
func CreateHomeOption(inb *miso.Inbound, req CreateHomeOptionReq) (homeoption.Entry, error) {
	entry, err := homeoption.Create(inb.Rail(), sqlite.GetDB(), homeoption.CreateParam{
		Name:         req.Name,
		AbsolutePath: req.AbsolutePath,
		ExtraPrompt:  req.ExtraPrompt,
		MaxWorkers:   req.MaxWorkers,
	})
	if err != nil {
		return homeoption.Entry{}, err
	}
	notifyHomeOptionWorkerChange()
	return entry, nil
}

// misoapi-http: POST /home-option/update
// misoapi-desc: Update an active Home Option; maxWorkers is optional and preserves the current value when omitted or null, otherwise it must be an integer from 1 to 10
func UpdateHomeOption(inb *miso.Inbound, req UpdateHomeOptionReq) (homeoption.Entry, error) {
	entry, err := homeoption.Update(inb.Rail(), sqlite.GetDB(), homeoption.UpdateParam{
		RecordId:     req.RecordId,
		Name:         req.Name,
		AbsolutePath: req.AbsolutePath,
		ExtraPrompt:  req.ExtraPrompt,
		MaxWorkers:   req.MaxWorkers,
	})
	if err != nil {
		return homeoption.Entry{}, err
	}
	notifyHomeOptionWorkerChange()
	return entry, nil
}

// misoapi-http: POST /home-option/delete
// misoapi-desc: Delete a Home Option; fails with HOME_OPTION_WORKER_ACTIVE and changes nothing when the target Home Option's Worker is started or has an unfinished Worker Session
func DeleteHomeOption(inb *miso.Inbound, req HomeOptionIDReq) (homeoption.Entry, error) {
	entry, err := worker.DeleteHomeOption(inb.Rail(), sqlite.GetDB(), req.RecordId)
	if err != nil {
		return homeoption.Entry{}, err
	}
	notifyHomeOptionWorkerChange()
	return entry, nil
}

func notifyHomeOptionWorkerChange() {
	workerService.Wake()
	ticket.NotifyWorkersChanged()
}
