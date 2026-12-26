// Seam: Spawn domain service — Spawn prompt asked to rename the opencode session, observed through
// the launched tmux WindowRequest against a real temporary SQLite database and a recording launcher.
package spawn

import (
	"testing"
)

const singleRenamePromptLine = "Once you have read the ticket content, rename this opencode session to a short meaningful title that you derive from the ticket (summarize if helpful) using the opencode session rename tool (opencode_session_rename, or tools.opencode.session.rename in Code Mode)."

const batchRenamePromptLine = "Once you have read the tickets' contents, rename this opencode session to a short meaningful title that you derive from the tickets (summarize if helpful) using the opencode session rename tool (opencode_session_rename, or tools.opencode.session.rename in Code Mode)."

const wantBuiltinTicketboxPrompt = "This session is initiated by Ticketbox. Follow the ticketbox skill to manage the session conversation. When you create or use a worktree, or modify another repository, report its directory to Ticketbox with the ticketbox skill so Branch diff can include it."

func TestSpawnSinglePromptAsksAgentToRenameSession(t *testing.T) {
	rail, db, launcher, _ := setupBatchSpawn(t)
	tk := createReadyTicket(t, rail, db, "ticketbox", "Single title")

	if _, err := Spawn(rail, db, Param{TicketIds: []string{tk.RecordId}, Agent: AgentOpencode}, launcher); err != nil {
		t.Fatalf("spawn: %v", err)
	}
	wantPrompt := wantBuiltinTicketboxPrompt + "\n" +
		"Load ticketbox skill, work on ticket " + tk.RecordId + " (Single title)\n" +
		singleRenamePromptLine + "\n" +
		"Update the ticket as \"followed\" with remark.\n" +
		"extra line\n" +
		"Once you are done, set the ticket from ticketbox as done with remark."
	if got := launcher.windows[0].Env[2]; got != "TICKETBOX_PROMPT="+wantPrompt {
		t.Fatalf("prompt env = %q, want %q", got, "TICKETBOX_PROMPT="+wantPrompt)
	}
}

func TestSpawnBatchPromptAsksAgentToRenameSession(t *testing.T) {
	rail, db, launcher, _ := setupBatchSpawn(t)
	first := createReadyTicket(t, rail, db, "ticketbox", "Alpha title")
	second := createReadyTicket(t, rail, db, "ticketbox", "Beta title")

	if _, err := Spawn(rail, db, Param{TicketIds: []string{first.RecordId, second.RecordId}, Agent: AgentOpencode}, launcher); err != nil {
		t.Fatalf("spawn: %v", err)
	}
	wantPrompt := wantBuiltinTicketboxPrompt + "\n" +
		"Load ticketbox skill, work on tickets " +
		first.RecordId + " (Alpha title), " + second.RecordId + " (Beta title)\n" +
		batchRenamePromptLine + "\n" +
		"Update all of the tickets as \"followed\" with remark before starting.\n" +
		"Work through the tickets one at a time in this order; if tickets belong together, you may merge them and work on them together in a single spec. As each ticket's work is verified, set it from ticketbox as done with remark.\n" +
		"extra line"
	if got := launcher.windows[0].Env[2]; got != "TICKETBOX_PROMPT="+wantPrompt {
		t.Fatalf("prompt env = %q, want %q", got, "TICKETBOX_PROMPT="+wantPrompt)
	}
}
