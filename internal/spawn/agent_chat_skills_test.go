// Seam: spawn Agent Chat skills domain — persistent loaded-skills tail over the OpenCode V2
// message pages and root session revert state against an httptest fake opencode server with a
// temporary SQLite database.
package spawn

import (
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func installAgentChatSkillsService(t *testing.T, oc *fakeAgentChatOpenCode) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	u, err := url.Parse(oc.server.URL)
	if err != nil {
		t.Fatalf("parse server url: %v", err)
	}
	writeServiceFile(t, home, u.String(), oc.password)
}

func TestTailAgentChatSkillsFindsSkillOnOlderMessagePage(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_skills_older")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_4","time":{"created":4000},"type":"assistant","content":[{"type":"text","text":"Latest answer"}]},
				{"id":"msg_3","time":{"created":3000},"type":"user","text":"Latest question"}
			],
			"cursor": {"next":"older-page"}
		}`
		f.pages["older-page"] = `{
			"data": [
				{"id":"msg_2","time":{"created":2000},"type":"assistant","content":[
					{"type":"tool","id":"call_skill","name":"skill","state":{"status":"completed","input":{"id":"browse:browse"}}}
				]},
				{"id":"msg_1","time":{"created":1000},"type":"user","text":"Start"}
			],
			"cursor": {"next":""}
		}`
	})
	installAgentChatSkillsService(t, oc)

	changed, err := tailAgentChatSkills(rail, db, "ses_skills_older")
	if err != nil {
		t.Fatalf("tailAgentChatSkills: %v", err)
	}
	if !changed {
		t.Fatal("changed = false, want true")
	}
	row, found, err := ticket.FindAgentChatRow(rail, db, "ses_skills_older")
	if err != nil || !found {
		t.Fatalf("FindAgentChatRow found=%v err=%v", found, err)
	}
	if row.LoadedSkills != `["browse:browse"]` {
		t.Fatalf("loaded_skills = %q, want [\"browse:browse\"]", row.LoadedSkills)
	}
	if row.SkillsWatermark != "msg_4" {
		t.Fatalf("skills_watermark = %q, want msg_4", row.SkillsWatermark)
	}
	if row.SkillsRevertBoundary != "" {
		t.Fatalf("skills_revert_boundary = %q, want empty", row.SkillsRevertBoundary)
	}
	entry, err := GetAgentChatEntry(rail, db, NewChecker(), "ses_skills_older")
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	if len(entry.LoadedSkills) != 1 || entry.LoadedSkills[0] != "browse:browse" {
		t.Fatalf("entry.loadedSkills = %+v, want [browse:browse]", entry.LoadedSkills)
	}
}

func seedAgentChatSkillState(t *testing.T, db *gorm.DB, sessionId, loadedSkills, watermark, revertBoundary string) {
	t.Helper()
	seedAgentChatRow(t, db, sessionId)
	if err := ticket.UpdateAgentChatSkills(miso.EmptyRail(), db, sessionId, ticket.ParseAgentChatLoadedSkills(loadedSkills), watermark, revertBoundary); err != nil {
		t.Fatalf("seed skill state %s: %v", sessionId, err)
	}
}

func TestTailAgentChatSkillsAppliesNewMessagesAfterWatermarkInFirstLoadedOrder(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatSkillState(t, db, "ses_skills_inc", `["ticketbox"]`, "msg_old", "")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_new","time":{"created":3000},"type":"assistant","content":[
					{"type":"tool","id":"call_1","name":"skill","state":{"status":"completed","input":{"id":" miso "}}},
					{"type":"tool","id":"call_2","name":"skill","state":{"status":"completed","input":{"id":"ticketbox"}}},
					{"type":"tool","id":"call_3","name":"skill","state":{"status":"completed","input":{"id":"miso"}}},
					{"type":"tool","id":"call_4","name":"skill","state":{"status":"running","input":{"id":"running-skill"}}},
					{"type":"tool","id":"call_5","name":"skill","state":{"status":"error","input":{"id":"failed-skill"}}},
					{"type":"tool","id":"call_6","name":"skill","state":{"status":"completed","input":{"id":"  "}}},
					{"type":"tool","id":"call_7","name":"skill","state":{"status":"completed","input":{"id":123}}},
					{"type":"tool","id":"call_8","name":"read","state":{"status":"completed","input":{"id":"not-a-skill"}}}
				]},
				{"id":"msg_old","time":{"created":2000},"type":"assistant","content":[{"type":"text","text":"old"}]},
				{"id":"msg_older","time":{"created":1000},"type":"assistant","content":[
					{"type":"tool","id":"call_older","name":"skill","state":{"status":"completed","input":{"id":"older-skill"}}}
				]}
			],
			"cursor": {"next":""}
		}`
	})
	installAgentChatSkillsService(t, oc)

	changed, err := tailAgentChatSkills(rail, db, "ses_skills_inc")
	if err != nil {
		t.Fatalf("tailAgentChatSkills: %v", err)
	}
	if !changed {
		t.Fatal("changed = false, want true")
	}
	row, _, _ := ticket.FindAgentChatRow(rail, db, "ses_skills_inc")
	if row.LoadedSkills != `["ticketbox","miso"]` {
		t.Fatalf("loaded_skills = %q, want [ticketbox,miso]", row.LoadedSkills)
	}
	if row.SkillsWatermark != "msg_new" {
		t.Fatalf("skills_watermark = %q, want msg_new", row.SkillsWatermark)
	}
	requests := 0
	for _, req := range oc.snapshotRequests() {
		if req.Path == "/api/session/ses_skills_inc/message" {
			requests++
		}
	}
	if requests != 1 {
		t.Fatalf("message page requests = %d, want 1 (stop at watermark)", requests)
	}
}

func TestTailAgentChatSkillsAppliesSkillCompletedInsideWatermarkMessage(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_skills_watermark")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_skill","time":{"created":2000},"type":"assistant","content":[
					{"type":"tool","id":"call_1","name":"skill","state":{"status":"completed","input":{"id":"ticketbox"}}},
					{"type":"tool","id":"call_2","name":"skill","state":{"status":"running","input":{"id":"miso"}}}
				]}
			],
			"cursor": {"next":""}
		}`
	})
	installAgentChatSkillsService(t, oc)

	changed, err := tailAgentChatSkills(rail, db, "ses_skills_watermark")
	if err != nil {
		t.Fatalf("first tailAgentChatSkills: %v", err)
	}
	if !changed {
		t.Fatal("first changed = false, want true")
	}
	row, _, _ := ticket.FindAgentChatRow(rail, db, "ses_skills_watermark")
	if row.LoadedSkills != `["ticketbox"]` {
		t.Fatalf("loaded_skills after first tail = %q, want [ticketbox]", row.LoadedSkills)
	}
	if row.SkillsWatermark != "msg_skill" {
		t.Fatalf("skills_watermark after first tail = %q, want msg_skill", row.SkillsWatermark)
	}

	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_skill","time":{"created":2000},"type":"assistant","content":[
					{"type":"tool","id":"call_1","name":"skill","state":{"status":"completed","input":{"id":"ticketbox"}}},
					{"type":"tool","id":"call_2","name":"skill","state":{"status":"completed","input":{"id":"miso"}}}
				]}
			],
			"cursor": {"next":""}
		}`
	})
	changed, err = tailAgentChatSkills(rail, db, "ses_skills_watermark")
	if err != nil {
		t.Fatalf("second tailAgentChatSkills: %v", err)
	}
	if !changed {
		t.Fatal("second changed = false, want true when watermark message skill completes")
	}
	row, _, _ = ticket.FindAgentChatRow(rail, db, "ses_skills_watermark")
	if row.LoadedSkills != `["ticketbox","miso"]` {
		t.Fatalf("loaded_skills after second tail = %q, want [ticketbox,miso]", row.LoadedSkills)
	}
	if row.SkillsWatermark != "msg_skill" {
		t.Fatalf("skills_watermark after second tail = %q, want msg_skill", row.SkillsWatermark)
	}
	entry, err := GetAgentChatEntry(rail, db, NewChecker(), "ses_skills_watermark")
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	if len(entry.LoadedSkills) != 2 || entry.LoadedSkills[0] != "ticketbox" || entry.LoadedSkills[1] != "miso" {
		t.Fatalf("entry.loadedSkills = %+v, want [ticketbox miso]", entry.LoadedSkills)
	}

	changed, err = tailAgentChatSkills(rail, db, "ses_skills_watermark")
	if err != nil {
		t.Fatalf("repeat tailAgentChatSkills: %v", err)
	}
	if changed {
		t.Fatal("repeat changed = true, want false when watermark message rescanned unchanged")
	}
	row, _, _ = ticket.FindAgentChatRow(rail, db, "ses_skills_watermark")
	if row.LoadedSkills != `["ticketbox","miso"]` {
		t.Fatalf("loaded_skills after repeat tail = %q, want [ticketbox,miso]", row.LoadedSkills)
	}
}

func TestTailAgentChatSkillsClearsOnCompactionAndRebuildsAfterIt(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatSkillState(t, db, "ses_skills_comp", `["ticketbox"]`, "msg_old", "")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_skill","time":{"created":4000},"type":"assistant","content":[
					{"type":"tool","id":"call_1","name":"skill","state":{"status":"completed","input":{"id":"dev-flow"}}}
				]},
				{"id":"msg_comp","time":{"created":3000},"type":"compaction","status":"completed","summary":"Summary"},
				{"id":"msg_old","time":{"created":2000},"type":"assistant","content":[{"type":"text","text":"old"}]}
			],
			"cursor": {"next":""}
		}`
	})
	installAgentChatSkillsService(t, oc)

	changed, err := tailAgentChatSkills(rail, db, "ses_skills_comp")
	if err != nil {
		t.Fatalf("tailAgentChatSkills: %v", err)
	}
	if !changed {
		t.Fatal("changed = false, want true")
	}
	row, _, _ := ticket.FindAgentChatRow(rail, db, "ses_skills_comp")
	if row.LoadedSkills != `["dev-flow"]` {
		t.Fatalf("loaded_skills = %q, want [dev-flow]", row.LoadedSkills)
	}
	if row.SkillsWatermark != "msg_skill" {
		t.Fatalf("skills_watermark = %q, want msg_skill", row.SkillsWatermark)
	}

	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_comp_only","time":{"created":5000},"type":"compaction","status":"completed","summary":"Cleared"},
				{"id":"msg_skill","time":{"created":4000},"type":"assistant","content":[
					{"type":"tool","id":"call_1","name":"skill","state":{"status":"completed","input":{"id":"dev-flow"}}}
				]},
				{"id":"msg_comp","time":{"created":3000},"type":"compaction","status":"completed","summary":"Summary"}
			],
			"cursor": {"next":""}
		}`
	})
	changed, err = tailAgentChatSkills(rail, db, "ses_skills_comp")
	if err != nil {
		t.Fatalf("tailAgentChatSkills compaction only: %v", err)
	}
	if !changed {
		t.Fatal("changed = false, want true when compaction clears skills")
	}
	row, _, _ = ticket.FindAgentChatRow(rail, db, "ses_skills_comp")
	if row.LoadedSkills != `[]` {
		t.Fatalf("loaded_skills = %q, want []", row.LoadedSkills)
	}
	if row.SkillsWatermark != "msg_comp_only" {
		t.Fatalf("skills_watermark = %q, want msg_comp_only", row.SkillsWatermark)
	}
}

func TestTailAgentChatSkillsIgnoresRevertHiddenMessagesAndRebuildsWhenRevertChanges(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_skills_revert")
	oc := newFakeAgentChatOpenCode(t)
	page := `{
		"data": [
			{"id":"msg_hidden","time":{"created":4000},"type":"assistant","content":[
				{"type":"tool","id":"call_hidden","name":"skill","state":{"status":"completed","input":{"id":"miso"}}}
			]},
			{"id":"msg_boundary","time":{"created":3000},"type":"user","text":"Reverted"},
			{"id":"msg_visible","time":{"created":2000},"type":"assistant","content":[
				{"type":"tool","id":"call_visible","name":"skill","state":{"status":"completed","input":{"id":"ticketbox"}}}
			]},
			{"id":"msg_start","time":{"created":1000},"type":"user","text":"Start"}
		],
		"cursor": {"next":""}
	}`
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = page
		f.rootReverts["ses_skills_revert"] = "msg_boundary"
	})
	installAgentChatSkillsService(t, oc)

	if _, err := tailAgentChatSkills(rail, db, "ses_skills_revert"); err != nil {
		t.Fatalf("tailAgentChatSkills with revert: %v", err)
	}
	row, _, _ := ticket.FindAgentChatRow(rail, db, "ses_skills_revert")
	if row.LoadedSkills != `["ticketbox"]` {
		t.Fatalf("loaded_skills = %q, want [ticketbox]", row.LoadedSkills)
	}
	if row.SkillsWatermark != "msg_visible" {
		t.Fatalf("skills_watermark = %q, want msg_visible (must not advance across revert-hidden messages)", row.SkillsWatermark)
	}
	if row.SkillsRevertBoundary != "msg_boundary" {
		t.Fatalf("skills_revert_boundary = %q, want msg_boundary", row.SkillsRevertBoundary)
	}

	oc.set(func(f *fakeAgentChatOpenCode) { f.rootReverts["ses_skills_revert"] = "" })
	if _, err := tailAgentChatSkills(rail, db, "ses_skills_revert"); err != nil {
		t.Fatalf("tailAgentChatSkills after clearing revert: %v", err)
	}
	row, _, _ = ticket.FindAgentChatRow(rail, db, "ses_skills_revert")
	if row.LoadedSkills != `["ticketbox","miso"]` {
		t.Fatalf("loaded_skills = %q, want [ticketbox,miso]", row.LoadedSkills)
	}
	if row.SkillsWatermark != "msg_hidden" {
		t.Fatalf("skills_watermark = %q, want msg_hidden", row.SkillsWatermark)
	}
	if row.SkillsRevertBoundary != "" {
		t.Fatalf("skills_revert_boundary = %q, want empty", row.SkillsRevertBoundary)
	}

	oc.set(func(f *fakeAgentChatOpenCode) { f.rootReverts["ses_skills_revert"] = "msg_hidden" })
	if _, err := tailAgentChatSkills(rail, db, "ses_skills_revert"); err != nil {
		t.Fatalf("tailAgentChatSkills moving revert boundary: %v", err)
	}
	row, _, _ = ticket.FindAgentChatRow(rail, db, "ses_skills_revert")
	if row.LoadedSkills != `["ticketbox"]` {
		t.Fatalf("loaded_skills = %q, want [ticketbox] with boundary at hidden skill", row.LoadedSkills)
	}
	if row.SkillsWatermark != "msg_boundary" {
		t.Fatalf("skills_watermark = %q, want msg_boundary", row.SkillsWatermark)
	}

	oc.set(func(f *fakeAgentChatOpenCode) { f.rootReverts["ses_skills_revert"] = "msg_visible" })
	if _, err := tailAgentChatSkills(rail, db, "ses_skills_revert"); err != nil {
		t.Fatalf("tailAgentChatSkills moving revert boundary onto skill: %v", err)
	}
	row, _, _ = ticket.FindAgentChatRow(rail, db, "ses_skills_revert")
	if row.LoadedSkills != `[]` {
		t.Fatalf("loaded_skills = %q, want [] when boundary at skill message", row.LoadedSkills)
	}
	if row.SkillsWatermark != "msg_start" {
		t.Fatalf("skills_watermark = %q, want msg_start", row.SkillsWatermark)
	}
}

func TestTailAgentChatSkillsRebuildsWithoutWatermarkOrMissingWatermarkAndRetainsStateOnFailure(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatSkillState(t, db, "ses_skills_rebuild", `["stale"]`, "", "")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_skill","time":{"created":2000},"type":"assistant","content":[
					{"type":"tool","id":"call_1","name":"skill","state":{"status":"completed","input":{"id":"actual"}}}
				]}
			],
			"cursor": {"next":""}
		}`
	})
	installAgentChatSkillsService(t, oc)

	if _, err := tailAgentChatSkills(rail, db, "ses_skills_rebuild"); err != nil {
		t.Fatalf("tailAgentChatSkills without watermark: %v", err)
	}
	row, _, _ := ticket.FindAgentChatRow(rail, db, "ses_skills_rebuild")
	if row.LoadedSkills != `["actual"]` {
		t.Fatalf("loaded_skills = %q, want [actual]", row.LoadedSkills)
	}
	if row.SkillsWatermark != "msg_skill" {
		t.Fatalf("skills_watermark = %q, want msg_skill", row.SkillsWatermark)
	}

	if err := ticket.UpdateAgentChatSkills(rail, db, "ses_skills_rebuild", []string{"stale"}, "msg_gone", ""); err != nil {
		t.Fatalf("reset state: %v", err)
	}
	if _, err := tailAgentChatSkills(rail, db, "ses_skills_rebuild"); err != nil {
		t.Fatalf("tailAgentChatSkills missing watermark: %v", err)
	}
	row, _, _ = ticket.FindAgentChatRow(rail, db, "ses_skills_rebuild")
	if row.LoadedSkills != `["actual"]` {
		t.Fatalf("loaded_skills = %q, want rebuild [actual] for missing watermark", row.LoadedSkills)
	}

	if err := ticket.UpdateAgentChatSkills(rail, db, "ses_skills_rebuild", []string{"keep"}, "msg_skill", ""); err != nil {
		t.Fatalf("reset state for failure: %v", err)
	}
	oc.set(func(f *fakeAgentChatOpenCode) { f.messageStatus = http.StatusInternalServerError })
	if _, err := tailAgentChatSkills(rail, db, "ses_skills_rebuild"); err == nil {
		t.Fatal("tailAgentChatSkills error = nil, want failure")
	}
	row, _, _ = ticket.FindAgentChatRow(rail, db, "ses_skills_rebuild")
	if row.LoadedSkills != `["keep"]` || row.SkillsWatermark != "msg_skill" {
		t.Fatalf("state after failure loaded_skills=%q watermark=%q, want retained [keep]/msg_skill", row.LoadedSkills, row.SkillsWatermark)
	}
}

func TestTailAgentChatSkillsIgnoresFailedBlankCompactionPendingMessagesAndCursorLoops(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatSkillState(t, db, "ses_skills_skip", `["ticketbox"]`, "msg_old", "")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_pending","time":{"created":6000},"type":"assistant","status":"pending","content":[
					{"type":"tool","id":"call_pending","name":"skill","state":{"status":"completed","input":{"id":"pending-skill"}}}
				]},
				{"id":"msg_failed_comp","time":{"created":5000},"type":"compaction","status":"failed","summary":"Failed"},
				{"id":"msg_blank_comp","time":{"created":4000},"type":"compaction","status":"completed","summary":"   "},
				{"id":"msg_old","time":{"created":3000},"type":"assistant","content":[{"type":"text","text":"old"}]}
			],
			"cursor": {"next":""}
		}`
	})
	installAgentChatSkillsService(t, oc)

	if _, err := tailAgentChatSkills(rail, db, "ses_skills_skip"); err != nil {
		t.Fatalf("tailAgentChatSkills: %v", err)
	}
	row, _, _ := ticket.FindAgentChatRow(rail, db, "ses_skills_skip")
	if row.LoadedSkills != `["ticketbox"]` {
		t.Fatalf("loaded_skills = %q, want [ticketbox] retained across failed/blank compaction and pending messages", row.LoadedSkills)
	}
	if row.SkillsWatermark != "msg_failed_comp" {
		t.Fatalf("skills_watermark = %q, want msg_failed_comp before pending barrier", row.SkillsWatermark)
	}

	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_pending","time":{"created":6000},"type":"assistant","content":[
					{"type":"tool","id":"call_pending","name":"skill","state":{"status":"completed","input":{"id":"pending-skill"}}}
				]},
				{"id":"msg_failed_comp","time":{"created":5000},"type":"compaction","status":"failed","summary":"Failed"},
				{"id":"msg_old","time":{"created":3000},"type":"assistant","content":[{"type":"text","text":"old"}]}
			],
			"cursor": {"next":""}
		}`
	})
	if _, err := tailAgentChatSkills(rail, db, "ses_skills_skip"); err != nil {
		t.Fatalf("tailAgentChatSkills after pending settled: %v", err)
	}
	row, _, _ = ticket.FindAgentChatRow(rail, db, "ses_skills_skip")
	if row.LoadedSkills != `["ticketbox","pending-skill"]` {
		t.Fatalf("loaded_skills = %q, want pending message skill after it settled", row.LoadedSkills)
	}
	if row.SkillsWatermark != "msg_pending" {
		t.Fatalf("skills_watermark = %q, want msg_pending after settling", row.SkillsWatermark)
	}

	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{"data":[{"id":"msg_loop","time":{"created":7000},"type":"assistant","content":[]}],"cursor":{"next":"loop"}}`
		f.pages["loop"] = `{"data":[{"id":"msg_loop_2","time":{"created":6000},"type":"assistant","content":[]}],"cursor":{"next":"loop"}}`
	})
	if _, err := tailAgentChatSkills(rail, db, "ses_skills_skip"); err == nil {
		t.Fatal("tailAgentChatSkills error = nil, want cursor loop failure")
	}
	row, _, _ = ticket.FindAgentChatRow(rail, db, "ses_skills_skip")
	if row.LoadedSkills != `["ticketbox","pending-skill"]` || row.SkillsWatermark != "msg_pending" {
		t.Fatalf("state after cursor loop loaded_skills=%q watermark=%q, want retained", row.LoadedSkills, row.SkillsWatermark)
	}
}

func TestTailAgentChatSkillsSerializesConcurrentTriggersAndRerunsAfterHistoryMoves(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_skills_lock")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_skill","time":{"created":2000},"type":"assistant","content":[
					{"type":"tool","id":"call_1","name":"skill","state":{"status":"completed","input":{"id":"ticketbox"}}}
				]}
			],
			"cursor": {"next":""}
		}`
		f.messageDelay = 100 * time.Millisecond
	})
	installAgentChatSkillsService(t, oc)

	errs := make(chan error, 3)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, err := tailAgentChatSkills(rail, db, "ses_skills_lock")
		errs <- err
	}()
	deadline := time.Now().Add(2 * time.Second)
	for atomic.LoadInt32(&oc.messageInFlight) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for first skill tail to reach message page")
		}
		time.Sleep(5 * time.Millisecond)
	}
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.messageDelay = 20 * time.Millisecond
		f.pages[""] = `{
			"data": [
				{"id":"msg_new","time":{"created":3000},"type":"assistant","content":[
					{"type":"tool","id":"call_2","name":"skill","state":{"status":"completed","input":{"id":"miso"}}}
				]},
				{"id":"msg_skill","time":{"created":2000},"type":"assistant","content":[
					{"type":"tool","id":"call_1","name":"skill","state":{"status":"completed","input":{"id":"ticketbox"}}}
				]}
			],
			"cursor": {"next":""}
		}`
	})
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := tailAgentChatSkills(rail, db, "ses_skills_lock")
			errs <- err
		}()
	}
	time.Sleep(20 * time.Millisecond)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent tailAgentChatSkills: %v", err)
		}
	}
	if peak := atomic.LoadInt32(&oc.messageMaxInFlight); peak != 1 {
		t.Fatalf("max concurrent message requests = %d, want 1", peak)
	}
	row, _, _ := ticket.FindAgentChatRow(rail, db, "ses_skills_lock")
	if row.LoadedSkills != `["ticketbox","miso"]` {
		t.Fatalf("loaded_skills = %q, want rerun after history moved to [ticketbox,miso]", row.LoadedSkills)
	}
	if row.SkillsWatermark != "msg_new" {
		t.Fatalf("skills_watermark = %q, want msg_new", row.SkillsWatermark)
	}
	messageRequests := 0
	for _, req := range oc.snapshotRequests() {
		if strings.HasSuffix(req.Path, "/message") {
			messageRequests++
		}
	}
	if messageRequests != 2 {
		t.Fatalf("message page requests = %d, want 2 (in-flight scan plus one coalesced rerun)", messageRequests)
	}
}

func TestTailAgentChatSkillsAcceptsCompletedSkillWithDuplicatePartId(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_skills_dup")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_dup","time":{"created":2000},"type":"assistant","content":[
					{"type":"tool","id":"call_dup","name":"skill","state":{"status":"running","input":{"id":"dev-flow"}}},
					{"type":"tool","id":"call_dup","name":"skill","state":{"status":"completed","input":{"id":"dev-flow"}}}
				]}
			],
			"cursor": {"next":""}
		}`
	})
	installAgentChatSkillsService(t, oc)

	if _, err := tailAgentChatSkills(rail, db, "ses_skills_dup"); err != nil {
		t.Fatalf("tailAgentChatSkills: %v", err)
	}
	row, _, _ := ticket.FindAgentChatRow(rail, db, "ses_skills_dup")
	if row.LoadedSkills != `["dev-flow"]` {
		t.Fatalf("loaded_skills = %q, want [dev-flow] from the completed duplicate part", row.LoadedSkills)
	}
}

func TestTailAgentChatSkillsRetainsStateWhenRevertBoundaryIsMissing(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatSkillState(t, db, "ses_skills_boundary", `["keep"]`, "msg_old", "")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_new","time":{"created":3000},"type":"assistant","content":[
					{"type":"tool","id":"call_1","name":"skill","state":{"status":"completed","input":{"id":"miso"}}}
				]},
				{"id":"msg_old","time":{"created":2000},"type":"assistant","content":[{"type":"text","text":"old"}]}
			],
			"cursor": {"next":""}
		}`
		f.rootReverts["ses_skills_boundary"] = "msg_missing"
	})
	installAgentChatSkillsService(t, oc)

	if _, err := tailAgentChatSkills(rail, db, "ses_skills_boundary"); err == nil {
		t.Fatal("tailAgentChatSkills error = nil, want missing revert boundary failure")
	}
	row, _, _ := ticket.FindAgentChatRow(rail, db, "ses_skills_boundary")
	if row.LoadedSkills != `["keep"]` || row.SkillsWatermark != "msg_old" || row.SkillsRevertBoundary != "" {
		t.Fatalf("state after missing boundary loaded_skills=%q watermark=%q boundary=%q, want retained", row.LoadedSkills, row.SkillsWatermark, row.SkillsRevertBoundary)
	}
}

func TestAgentChatEventSubscriberIgnoresUnattachedSessionSkills(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	oc := newFakeOpenCodeEventStream(t)
	oc.set(func(f *fakeOpenCodeEventStream) {
		f.sessions["ses_unattached"] = fakeOpenCodeEventSession{Directory: "/work"}
		f.messagePages = map[string]string{"": `{
			"data": [
				{"id":"msg_skill","time":{"created":2000},"type":"assistant","content":[
					{"type":"tool","id":"call_1","name":"skill","state":{"status":"completed","input":{"id":"dev-flow"}}}
				]}
			],
			"cursor": {"next":""}
		}`}
		f.frames = [][]string{{
			openCodeSSEFrame(t, "session.tool.success", map[string]any{"sessionID": "ses_unattached", "assistantMessageID": "msg_skill", "id": "call_1"}),
		}}
		f.hold = []bool{true}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	events, unsubscribe := ticket.SubscribeAgentChatEvents()
	defer unsubscribe()
	sub := newOpenCodeEventSubscriber(rail, db)
	sub.minBackoff = 10 * time.Millisecond
	sub.maxBackoff = 50 * time.Millisecond
	stop := sub.start()
	defer stop()

	assertNoAgentChatEvent(t, events, 150*time.Millisecond)
	if _, found, err := ticket.FindAgentChatRow(rail, db, "ses_unattached"); err != nil || found {
		t.Fatalf("unattached row found=%v err=%v, want no row or state", found, err)
	}
	oc.mu.Lock()
	requests := append([]fakeOpenCodeEventRequest(nil), oc.requests...)
	oc.mu.Unlock()
	for _, req := range requests {
		if strings.HasSuffix(req.Path, "/message") {
			t.Fatalf("unattached session message request recorded: %+v", req)
		}
	}
}

func TestAgentChatEventSubscriberTailsSkillsBeforeRefreshNotification(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_skills_sse")
	oc := newFakeOpenCodeEventStream(t)
	oc.set(func(f *fakeOpenCodeEventStream) {
		f.sessions["ses_skills_sse"] = fakeOpenCodeEventSession{Directory: "/work"}
		f.messagePages = map[string]string{"": `{
			"data": [
				{"id":"msg_skill","time":{"created":2000},"type":"assistant","content":[
					{"type":"tool","id":"call_1","name":"skill","state":{"status":"completed","input":{"id":"dev-flow"}}}
				]}
			],
			"cursor": {"next":""}
		}`}
		f.frames = [][]string{{
			openCodeSSEFrame(t, "session.tool.success", map[string]any{"sessionID": "ses_skills_sse", "assistantMessageID": "msg_skill", "id": "call_1"}),
		}}
		f.hold = []bool{true}
	})
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	events, unsubscribe := ticket.SubscribeAgentChatEvents()
	defer unsubscribe()
	sub := newOpenCodeEventSubscriber(rail, db)
	sub.minBackoff = 10 * time.Millisecond
	sub.maxBackoff = 50 * time.Millisecond
	stop := sub.start()
	defer stop()

	event := nextAgentChatEvent(t, events)
	if event.SessionId != "ses_skills_sse" || event.Type != ticket.AgentChatEventRefresh {
		t.Fatalf("event = %+v, want ses_skills_sse refresh", event)
	}
	row, _, _ := ticket.FindAgentChatRow(rail, db, "ses_skills_sse")
	if row.LoadedSkills != `["dev-flow"]` {
		t.Fatalf("loaded_skills at refresh = %q, want [dev-flow] persisted before notify", row.LoadedSkills)
	}
}

func TestCheckerSweepTailsListedChatsAndNotifiesOnlyOnSkillChanges(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_skills_sweep")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_skill","time":{"created":2000},"type":"assistant","content":[
					{"type":"tool","id":"call_1","name":"skill","state":{"status":"completed","input":{"id":"ticketbox"}}}
				]}
			],
			"cursor": {"next":""}
		}`
	})
	installAgentChatSkillsService(t, oc)

	events, unsubscribe := ticket.SubscribeAgentChatEvents()
	defer unsubscribe()
	checker := NewChecker()
	checker.CheckAgentChatSkills(rail, db)
	event := nextAgentChatEvent(t, events)
	if event.SessionId != "ses_skills_sweep" || event.Type != ticket.AgentChatEventRefresh {
		t.Fatalf("sweep event = %+v, want refresh on skill change", event)
	}
	row, _, _ := ticket.FindAgentChatRow(rail, db, "ses_skills_sweep")
	if row.LoadedSkills != `["ticketbox"]` {
		t.Fatalf("loaded_skills = %q, want [ticketbox]", row.LoadedSkills)
	}

	checker.CheckAgentChatSkills(rail, db)
	assertNoAgentChatEvent(t, events, 150*time.Millisecond)
	for _, req := range oc.snapshotRequests() {
		if strings.Contains(req.Path, "unattached") {
			t.Fatalf("sweep requested unattached session: %+v", req)
		}
	}
}

func TestCheckerStartupSweepTailsAttachedChatImmediately(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_skills_start")
	oc := newFakeAgentChatOpenCode(t)
	oc.set(func(f *fakeAgentChatOpenCode) {
		f.pages[""] = `{
			"data": [
				{"id":"msg_skill","time":{"created":2000},"type":"assistant","content":[
					{"type":"tool","id":"call_1","name":"skill","state":{"status":"completed","input":{"id":"miso"}}}
				]}
			],
			"cursor": {"next":""}
		}`
	})
	installAgentChatSkillsService(t, oc)

	checker := NewChecker()
	stop := checker.Start(rail, db, &fakeTmuxLauncher{})
	defer stop()
	row, _, _ := ticket.FindAgentChatRow(rail, db, "ses_skills_start")
	if row.LoadedSkills != `["miso"]` {
		t.Fatalf("loaded_skills after startup = %q, want [miso]", row.LoadedSkills)
	}
}
