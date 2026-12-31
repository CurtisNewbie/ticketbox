package spawn

import (
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/idutil"
	"gorm.io/gorm"
)

func createSpawnTestTicket(t *testing.T, rail miso.Rail, db *gorm.DB, p ticket.CreateParam) (ticket.Entry, error) {
	t.Helper()
	home := strings.TrimSpace(p.Home)
	opt, found, err := homeoption.FindActiveByName(rail, db, home)
	if err != nil {
		return ticket.Entry{}, err
	}
	if found {
		p.Home = opt.Name
		entry, err := ticket.Create(rail, db, p)
		if err != nil {
			return ticket.Entry{}, err
		}
		if home != opt.Name {
			if err := db.Exec("UPDATE "+ticket.TableTicket+" SET home = ? WHERE record_id = ?", home, entry.RecordId).Error; err != nil {
				t.Fatalf("set ticket home %q: %v", home, err)
			}
			entry.Home = home
		}
		return entry, nil
	}
	zero := 0
	tk := ticket.Ticket{
		RecordId:             idutil.New(),
		Title:                strings.TrimSpace(p.Title),
		Home:                 home,
		Description:          strings.TrimSpace(p.Description),
		Status:               p.Status,
		FollowUpOf:           strings.TrimSpace(p.FollowUpOf),
		CommentCount:         &zero,
		LastReadCommentCount: &zero,
	}
	if err := db.Create(&tk).Error; err != nil {
		return ticket.Entry{}, err
	}
	entry := ticket.Entry{
		RecordId:    tk.RecordId,
		Title:       tk.Title,
		Home:        tk.Home,
		Description: tk.Description,
		Status:      tk.Status,
		FollowUpOf:  tk.FollowUpOf,
	}
	if len(p.ImageIds) > 0 {
		return ticket.Update(rail, db, ticket.UpdateParam{
			RecordId:    tk.RecordId,
			Title:       tk.Title,
			Home:        tk.Home,
			Description: tk.Description,
			ImageIds:    p.ImageIds,
		})
	}
	return entry, nil
}
