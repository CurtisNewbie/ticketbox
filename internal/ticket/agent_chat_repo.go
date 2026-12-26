package ticket

import (
	"strings"

	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"gorm.io/gorm"
)

const TableAgentChatRepo = "agent_chat_repo"

type AgentChatRepo struct {
	SessionId string    `json:"sessionId" gorm:"not null;uniqueIndex:idx_agent_chat_repo_session_directory,priority:1"`
	Directory string    `json:"directory" gorm:"not null;uniqueIndex:idx_agent_chat_repo_session_directory,priority:2"`
	CreatedAt atom.Time `json:"createdAt" gorm:"not null"`
}

func (AgentChatRepo) TableName() string {
	return TableAgentChatRepo
}

func AddAgentChatRepositories(rail miso.Rail, db *gorm.DB, sessionId string, directories []string) ([]AgentChatRepo, error) {
	id := strings.TrimSpace(sessionId)
	if id == "" {
		return nil, validationErr("Session id is required")
	}
	unlock := agentChatLocks.Lock(id)
	_, found, err := FindAgentChatRow(rail, db, id)
	if err != nil {
		unlock()
		return nil, err
	}
	if !found {
		unlock()
		return nil, errs.NewErrfCode(ErrCodeAgentChatNotFound, "Agent Chat %s not found", id)
	}
	if err := db.Transaction(func(tx *gorm.DB) error {
		existing, err := ListAgentChatRepos(rail, tx, id)
		if err != nil {
			return err
		}
		seen := make(map[string]bool, len(existing))
		for _, row := range existing {
			seen[row.Directory] = true
		}
		for _, directory := range directories {
			if seen[directory] {
				continue
			}
			row := AgentChatRepo{
				SessionId: id,
				Directory: directory,
				CreatedAt: atom.Now(),
			}
			if _, err := dbquery.NewQuery(rail, tx).Table(TableAgentChatRepo).Create(&row); err != nil {
				return errs.Wrapf(err, "failed to store Agent Chat repository %s", directory)
			}
			seen[directory] = true
		}
		return nil
	}); err != nil {
		unlock()
		return nil, err
	}
	rows, err := ListAgentChatRepos(rail, db, id)
	unlock()
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func ListAgentChatRepos(rail miso.Rail, db *gorm.DB, sessionId string) ([]AgentChatRepo, error) {
	rows := make([]AgentChatRepo, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableAgentChatRepo).
		Eq("session_id", sessionId).
		Order("directory").
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to list Agent Chat repositories for %s", sessionId)
	}
	return rows, nil
}

func deleteAgentChatRepositories(rail miso.Rail, tx *gorm.DB, sessionId string) error {
	if err := dbquery.NewQuery(rail, tx).
		Table(TableAgentChatRepo).
		Eq("session_id", sessionId).
		DeleteAny(); err != nil {
		return errs.Wrapf(err, "failed to delete Agent Chat repositories for %s", sessionId)
	}
	return nil
}
