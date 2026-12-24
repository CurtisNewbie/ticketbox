package web

import (
	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
)

var (
	spawnLauncher spawn.Launcher         = spawn.NewSystemLauncher()
	spawnTerminal spawn.TerminalLauncher = spawn.NewSystemTerminalLauncher()
	spawnChecker  *spawn.Checker         = spawn.NewChecker()
)

type SpawnTicketReq struct {
	RecordId  string   `json:"id"`
	TicketIds []string `json:"ticketIds"`
	Agent     string   `json:"agent"`
}

// misoapi-http: POST /ticket/spawn
// misoapi-desc: Spawn an agent on one or more ready tickets
func SpawnTicket(inb *miso.Inbound, req SpawnTicketReq) (spawn.Result, error) {
	return spawn.Spawn(inb.Rail(), sqlite.GetDB(), spawn.Param{
		TicketId:  req.RecordId,
		TicketIds: req.TicketIds,
		Agent:     req.Agent,
	}, spawnLauncher)
}

// misoapi-http: POST /ticket/agent/show
// misoapi-desc: Display the attached agent's tmux window
func ShowAgentTicket(inb *miso.Inbound, req TicketIDReq) (spawn.ShowResult, error) {
	return spawn.ShowAgent(inb.Rail(), sqlite.GetDB(), req.RecordId, spawnLauncher, spawnTerminal, spawnChecker)
}

// misoapi-http: GET /ticket/agent-summary
// misoapi-desc: Summarize attached agents by session status across the ticket box
func GetAgentSummary(inb *miso.Inbound) (spawn.AgentSummary, error) {
	if err := spawnChecker.ReconcileHomeChats(inb.Rail(), sqlite.GetDB(), spawnLauncher); err != nil {
		return spawn.AgentSummary{}, err
	}
	return spawnChecker.Summarize(inb.Rail(), sqlite.GetDB())
}

func StartAgentChecker(rail miso.Rail) func() {
	return spawnChecker.Start(rail, sqlite.GetDB(), spawnLauncher)
}

func StartAgentChatEvents(rail miso.Rail) func() {
	return spawn.StartOpenCodeEventSubscriber(rail, sqlite.GetDB())
}
