package tui

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/huketo/herdr-cron/internal/daemon"
	"github.com/huketo/herdr-cron/internal/model"
	"github.com/huketo/herdr-cron/internal/store"
)

// Bubble Tea v2 names the space key "space", never " ". The toggle was bound to " " alone,
// so pressing space never paused or resumed a job; only a click on the glyph did.
func TestSpaceTogglesTheCursorJobFromTheKeyboard(t *testing.T) {
	m := newSized(t, 110, 32)
	space := tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	if space.String() != "space" {
		t.Fatalf("space key stringifies as %q", space.String())
	}
	_, cmd := m.Update(space)
	if cmd == nil {
		t.Fatal("space produced no command")
	}
	if done, ok := cmd().(actionDoneMsg); !ok || done.err != nil {
		t.Fatalf("space produced %#v", cmd())
	}
	ov, err := store.New(m.roots).LoadOverrides()
	if err != nil {
		t.Fatal(err)
	}
	if len(ov.Overrides) != 1 {
		t.Fatalf("overrides = %+v, want the cursor job paused", ov.Overrides)
	}
}

func TestCopyJobNameAndPrompt(t *testing.T) {
	m := newSized(t, 110, 32)
	job := m.snap.Jobs[m.jobs.Cursor()].Job
	job.Name = "Résumé\nFollow-up"
	prompt := "Review the changes.\n  Include the tests."
	job.Payload = model.AgentPayload{Prompt: prompt}

	nameKey := tea.KeyPressMsg{Code: 'c', Text: "c"}
	promptKey := tea.KeyPressMsg{Code: 'C', Text: "C"}
	shiftedPromptKey := tea.KeyPressMsg{Code: 'c', Mod: tea.ModShift}
	assertCopy := func(key tea.KeyPressMsg, want string) {
		t.Helper()
		_, cmd := m.Update(key)
		if cmd == nil {
			t.Fatalf("%s on screen %v produced no clipboard command", key, m.screen)
		}
		if got := cmd(); got != tea.SetClipboard(want)() {
			t.Errorf("%s on screen %v copied %q, want %q", key, m.screen, got, want)
		}
	}

	assertCopy(nameKey, job.Name)
	assertCopy(promptKey, prompt)
	assertCopy(shiftedPromptKey, prompt)
	m.openJob(job.ID)
	m.jobs.Move(1)
	assertCopy(nameKey, job.Name)
	assertCopy(promptKey, prompt)

	job.Name = ""
	job.Payload = model.ShellPayload{}
	assertCopy(nameKey, job.ID)
	if _, cmd := m.Update(promptKey); cmd != nil || m.status != "this job has no prompt" {
		t.Fatal("a shell job should report that it has no prompt without copying")
	}
}

// y copies the id on the list and, on the detail, the record `job get` reports, whose
// enabled state is the effective one: the override here is not in jobs.yaml.
func TestCopyKeyCopiesTheJobIDThenTheResolvedJob(t *testing.T) {
	m := newSized(t, 110, 32)
	id := m.cursorJob()
	_, pause := m.Update(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	pause()
	m.Update(snapshotMsg(Load(m.roots)))
	copyKey := tea.KeyPressMsg{Code: 'y', Text: "y"}

	_, cmd := m.Update(copyKey)
	if cmd == nil || cmd() != tea.SetClipboard(id)() {
		t.Fatalf("y on the job list did not copy the id %q", id)
	}

	m.openJob(id)
	_, cmd = m.Update(copyKey)
	if cmd == nil {
		t.Fatal("y on the job detail produced no clipboard command")
	}
	var got model.Resolved
	if err := json.Unmarshal([]byte(fmt.Sprint(cmd())), &got); err != nil {
		t.Fatalf("y on the job detail did not copy JSON: %v", err)
	}
	if got.ID != id || got.Enabled || got.EnabledSource != "override" {
		t.Errorf("copied id=%q enabled=%v source=%q, want %q paused by an override",
			got.ID, got.Enabled, got.EnabledSource, id)
	}
}

// The help bar advertises x on the run history, so it has to ask for the cancel there too.
func TestCancelKeyWorksOnTheRunHistory(t *testing.T) {
	m := newSized(t, 110, 32)
	id := m.cursorJob()
	m.openJob(id)
	m.gotoScreen(screenRuns, "pane.runs")

	_, cmd := m.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	if cmd == nil {
		t.Fatal("x on the run history requested nothing")
	}
	// Withdrawing the request stands in for the daemon that claims it, so the command
	// returns at once instead of waiting out the grace period.
	done := make(chan tea.Msg, 1)
	go func() { done <- cmd() }()
	var path string
	for deadline := time.Now().Add(5 * time.Second); path == ""; {
		if time.Now().After(deadline) {
			t.Fatal("x on the run history wrote no trigger file")
		}
		if found, _ := filepath.Glob(filepath.Join(m.roots.TriggersDir(), "*.json")); len(found) > 0 {
			path = found[0]
		}
		time.Sleep(5 * time.Millisecond)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var tr daemon.Trigger
	if err := json.Unmarshal(b, &tr); err != nil {
		t.Fatal(err)
	}
	if tr.Action != "cancel" || tr.JobID != id {
		t.Errorf("x on the run history requested %q for %q, want cancel for %q", tr.Action, tr.JobID, id)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	<-done
}
