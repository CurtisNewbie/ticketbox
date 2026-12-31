// Seam: Spawn domain service — multi-ticket batch validation, ordering, prompt and window naming
// against a real temporary SQLite database and a recording launcher.
package spawn

import (
	"slices"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

type recordingLauncher struct {
	tmuxPath     string
	opencodePath string
	sessions     []Session
	windows      []WindowRequest
}

func newRecordingLauncher() *recordingLauncher {
	return &recordingLauncher{
		tmuxPath:     "/fake/bin/tmux",
		opencodePath: "/fake/bin/opencode",
		sessions:     []Session{{Name: "dev", Activity: 1}},
	}
}

func (f *recordingLauncher) ResolveBinary(tool string) (string, error) {
	if tool == "tmux" {
		return f.tmuxPath, nil
	}
	return f.opencodePath, nil
}

func (f *recordingLauncher) ListSessions(string) ([]Session, error) {
	return append([]Session(nil), f.sessions...), nil
}

func (f *recordingLauncher) NewWindow(req WindowRequest) (string, error) {
	f.windows = append(f.windows, req)
	return "@1", nil
}

func (f *recordingLauncher) NewSessionWindow(req WindowRequest) (string, error) {
	return f.NewWindow(req)
}

func (f *recordingLauncher) KillSession(string, string) error {
	return nil
}

func (f *recordingLauncher) ListWindows(string) ([]AgentWindow, error) {
	return nil, nil
}

func (f *recordingLauncher) ListProcesses() ([]AgentProcess, error) {
	return nil, nil
}

func (f *recordingLauncher) ListClients(string) ([]string, error) {
	return nil, nil
}

func (f *recordingLauncher) SelectWindow(string, string, string) error {
	return nil
}

func (f *recordingLauncher) SwitchClient(string, string, string) error {
	return nil
}

func (f *recordingLauncher) KillWindow(string, string) error {
	return nil
}

func setupBatchSpawn(t *testing.T) (miso.Rail, *gorm.DB, *recordingLauncher, string) {
	t.Helper()
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	workDir := t.TempDir()
	if _, err := homeoption.Create(rail, db, homeoption.CreateParam{
		Name: "ticketbox", AbsolutePath: workDir, ExtraPrompt: "extra line",
	}); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	return rail, db, newRecordingLauncher(), workDir
}

func createReadyTicket(t *testing.T, rail miso.Rail, db *gorm.DB, home, title string) ticket.Entry {
	t.Helper()
	created, err := createSpawnTestTicket(t, rail, db, ticket.CreateParam{
		Title: title, Home: home, Description: "d", Status: ticket.StatusReady,
	})
	if err != nil {
		t.Fatalf("create ticket: %v", err)
	}
	return created
}

func TestSpawnBatchCreatesOneWindowWithOrderedIdsAndBatchPrompt(t *testing.T) {
	rail, db, launcher, workDir := setupBatchSpawn(t)
	first := createReadyTicket(t, rail, db, "Ticketbox", "First title")
	second := createReadyTicket(t, rail, db, "ticketbox", "Second title")
	third := createReadyTicket(t, rail, db, "  TICKETBOX  ", "Third title")

	res, err := Spawn(rail, db, Param{
		TicketIds: []string{" " + second.RecordId + " ", first.RecordId, first.RecordId, third.RecordId},
		Agent:     AgentOpencode,
	}, launcher)
	if err != nil {
		t.Fatalf("spawn: %v", err)
	}
	wantIds := []string{second.RecordId, first.RecordId, third.RecordId}
	if !slices.Equal(res.TicketIds, wantIds) {
		t.Fatalf("ticketIds = %v, want %v", res.TicketIds, wantIds)
	}
	wantWindowName := "ticketbox-" + second.RecordId[len(second.RecordId)-8:] + ", " +
		first.RecordId[len(first.RecordId)-8:] + ", " +
		third.RecordId[len(third.RecordId)-8:]
	if res.WindowName != wantWindowName {
		t.Fatalf("windowName = %q, want %q", res.WindowName, wantWindowName)
	}
	if res.TmuxSession != "dev" {
		t.Fatalf("tmuxSession = %q, want dev", res.TmuxSession)
	}
	if len(launcher.windows) != 1 {
		t.Fatalf("windows = %d, want 1", len(launcher.windows))
	}
	w := launcher.windows[0]
	if w.WorkDir != workDir || w.WindowName != wantWindowName || w.Session != "dev" {
		t.Fatalf("window = %+v, want workdir %q, window %q in dev", w, workDir, wantWindowName)
	}
	wantPrompt := wantBuiltinTicketboxPrompt + "\n" +
		"Load ticketbox skill, work on tickets " +
		second.RecordId + " (Second title), " + first.RecordId + " (First title), " + third.RecordId + " (Third title)\n" +
		batchRenamePromptLine + "\n" +
		"Update all of the tickets as \"followed\" with remark before starting.\n" +
		"Work through the tickets one at a time in this order; if tickets belong together, you may merge them and work on them together in a single spec. As each ticket's work is verified, set it from ticketbox as done with remark.\n" +
		"extra line"
	wantEnv := []string{
		"TICKETBOX_OPENCODE=" + launcher.opencodePath,
		"TICKETBOX_SESSION_ID=" + res.SessionId,
		"TICKETBOX_PROMPT=" + wantPrompt,
	}
	if !slices.Equal(w.Env, wantEnv) {
		t.Fatalf("window env = %q, want %q", w.Env, wantEnv)
	}
}

func TestSpawnBatchOmitsEmptyExtraPrompt(t *testing.T) {
	rail, db, launcher, _ := setupBatchSpawn(t)
	if err := db.Exec("UPDATE home_option SET extra_prompt = ? WHERE name = ?", "   ", "ticketbox").Error; err != nil {
		t.Fatalf("clear extra prompt: %v", err)
	}
	first := createReadyTicket(t, rail, db, "ticketbox", "Alpha title")
	second := createReadyTicket(t, rail, db, "ticketbox", "Beta title")

	res, err := Spawn(rail, db, Param{TicketIds: []string{first.RecordId, second.RecordId}, Agent: AgentOpencode}, launcher)
	if err != nil {
		t.Fatalf("spawn: %v", err)
	}
	wantPrompt := wantBuiltinTicketboxPrompt + "\n" +
		"Load ticketbox skill, work on tickets " +
		first.RecordId + " (Alpha title), " + second.RecordId + " (Beta title)\n" +
		batchRenamePromptLine + "\n" +
		"Update all of the tickets as \"followed\" with remark before starting.\n" +
		"Work through the tickets one at a time in this order; if tickets belong together, you may merge them and work on them together in a single spec. As each ticket's work is verified, set it from ticketbox as done with remark."
	if got := launcher.windows[0].Env[2]; got != "TICKETBOX_PROMPT="+wantPrompt {
		t.Fatalf("prompt env = %q, want %q", got, "TICKETBOX_PROMPT="+wantPrompt)
	}
	wantWindowName := "ticketbox-" + first.RecordId[len(first.RecordId)-8:] + ", " + second.RecordId[len(second.RecordId)-8:]
	if res.WindowName != wantWindowName {
		t.Fatalf("windowName = %q, want %q", res.WindowName, wantWindowName)
	}
}

func TestSpawnBatchRejectsMixedHomes(t *testing.T) {
	rail, db, launcher, _ := setupBatchSpawn(t)
	first := createReadyTicket(t, rail, db, "ticketbox", "t")
	second := createReadyTicket(t, rail, db, "other", "t")

	_, err := Spawn(rail, db, Param{TicketIds: []string{first.RecordId, second.RecordId}, Agent: AgentOpencode}, launcher)
	if spawnErrorCode(err) != ErrCodeMixedHomes {
		t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), ErrCodeMixedHomes)
	}
	msg := spawnErrorMessage(t, err)
	if !strings.Contains(msg, "ticketbox") || !strings.Contains(msg, "other") {
		t.Fatalf("error msg = %q, want it to name both homes", msg)
	}
	if len(launcher.windows) != 0 {
		t.Fatalf("windows = %+v, want none", launcher.windows)
	}
}

func TestSpawnBatchRejectsInvalidTicketsBeforeLaunching(t *testing.T) {
	rail, db, launcher, _ := setupBatchSpawn(t)
	ready := createReadyTicket(t, rail, db, "ticketbox", "t")
	otherHome := createReadyTicket(t, rail, db, "other", "t")
	draft, err := createSpawnTestTicket(t, rail, db, ticket.CreateParam{
		Title: "d", Home: "ticketbox", Description: "d", Status: ticket.StatusDraft,
	})
	if err != nil {
		t.Fatalf("create draft: %v", err)
	}
	deleted := createReadyTicket(t, rail, db, "ticketbox", "t")
	if err := db.Exec("UPDATE ticket SET deleted = ? WHERE record_id = ?", true, deleted.RecordId).Error; err != nil {
		t.Fatalf("mark deleted: %v", err)
	}
	attached := createReadyTicket(t, rail, db, "ticketbox", "t")
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds: []string{attached.RecordId}, Agent: AgentOpencode, SessionId: "ses_1",
		TmuxSession: "dev", TmuxWindowId: "@1", TmuxWindowName: "win",
	}); err != nil {
		t.Fatalf("record attachment: %v", err)
	}
	_ = otherHome

	cases := []struct {
		name string
		ids  []string
		code string
	}{
		{"empty", nil, ErrCodeValidationFailed},
		{"blank item", []string{ready.RecordId, "   "}, ErrCodeValidationFailed},
		{"legacy and array", []string{ready.RecordId}, ErrCodeValidationFailed},
		{"unknown second", []string{ready.RecordId, "nosuch"}, ErrCodeTicketNotFound},
		{"draft second", []string{ready.RecordId, draft.RecordId}, ErrCodeTicketNotReady},
		{"deleted second", []string{ready.RecordId, deleted.RecordId}, ErrCodeTicketNotReady},
		{"attached second", []string{ready.RecordId, attached.RecordId}, ErrCodeAgentAttached},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := Param{TicketIds: c.ids, Agent: AgentOpencode}
			if c.name == "legacy and array" {
				p.TicketId = ready.RecordId
			}
			_, err := Spawn(rail, db, p, launcher)
			if spawnErrorCode(err) != c.code {
				t.Fatalf("error = %v (code %q), want %q", err, spawnErrorCode(err), c.code)
			}
			if len(launcher.windows) != 0 {
				t.Fatalf("windows = %+v, want none", launcher.windows)
			}
		})
	}
}

func TestSpawnBatchSingleKeepsSingleWindowNameAndPrompt(t *testing.T) {
	rail, db, launcher, _ := setupBatchSpawn(t)
	tk := createReadyTicket(t, rail, db, "ticketbox", "Single title")

	res, err := Spawn(rail, db, Param{TicketIds: []string{tk.RecordId}, Agent: AgentOpencode}, launcher)
	if err != nil {
		t.Fatalf("spawn: %v", err)
	}
	if res.WindowName != "ticketbox-Single title" {
		t.Fatalf("windowName = %q, want %q", res.WindowName, "ticketbox-Single title")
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

func TestSpawnBatchExtraPromptWithMetacharactersStaysInEnv(t *testing.T) {
	rail, db, launcher, _ := setupBatchSpawn(t)
	extra := "do 'this' \"now\" $(echo hi) ; rm -rf /"
	if err := db.Exec("UPDATE home_option SET extra_prompt = ? WHERE name = ?", "  "+extra+"  ", "ticketbox").Error; err != nil {
		t.Fatalf("store extra prompt: %v", err)
	}
	first := createReadyTicket(t, rail, db, "ticketbox", "t")
	second := createReadyTicket(t, rail, db, "ticketbox", "t")

	if _, err := Spawn(rail, db, Param{TicketIds: []string{first.RecordId, second.RecordId}, Agent: AgentOpencode}, launcher); err != nil {
		t.Fatalf("spawn: %v", err)
	}
	w := launcher.windows[0]
	if !strings.HasSuffix(w.Env[2], "\n"+extra) {
		t.Fatalf("prompt env = %q, want trimmed extra prompt line", w.Env[2])
	}
	if strings.Contains(w.Command, extra) {
		t.Fatalf("window command = %q, must not interpolate extra prompt", w.Command)
	}
}

func TestSpawnSingleTitleWithMetacharactersStaysLiteralInEnv(t *testing.T) {
	rail, db, launcher, _ := setupBatchSpawn(t)
	title := `fix "quotes" (parens) $(echo hi) ; nl` + "\nsecond line"
	tk := createReadyTicket(t, rail, db, "ticketbox", title)

	if _, err := Spawn(rail, db, Param{TicketIds: []string{tk.RecordId}, Agent: AgentOpencode}, launcher); err != nil {
		t.Fatalf("spawn: %v", err)
	}
	w := launcher.windows[0]
	wantPrompt := wantBuiltinTicketboxPrompt + "\n" +
		"Load ticketbox skill, work on ticket " + tk.RecordId + " (" + title + ")\n" +
		singleRenamePromptLine + "\n" +
		"Update the ticket as \"followed\" with remark.\n" +
		"extra line\n" +
		"Once you are done, set the ticket from ticketbox as done with remark."
	if w.Env[2] != "TICKETBOX_PROMPT="+wantPrompt {
		t.Fatalf("prompt env = %q, want %q", w.Env[2], "TICKETBOX_PROMPT="+wantPrompt)
	}
	if strings.Contains(w.Command, title) {
		t.Fatalf("window command = %q, must not interpolate title", w.Command)
	}
}
