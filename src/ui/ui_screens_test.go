package ui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"container-tui/src/models"
	"container-tui/src/services"
)

type fakeExecutor struct {
	listOutput string
}

func (f fakeExecutor) Execute(cmd models.Command) (models.Result, error) {
	if len(cmd.Args) > 0 && cmd.Args[0] == "list" {
		return models.Result{Stdout: f.listOutput, Status: models.ResultSuccess}, nil
	}
	return models.Result{Status: models.ResultSuccess}, nil
}

func TestFilePickerEsc(t *testing.T) {
	screen := NewFilePickerScreen(fakeExecutor{})
	_, cmd := screen.Update(tea.KeyMsg{Type: tea.KeyEscape})
	if cmd == nil {
		t.Fatalf("expected command")
	}
	msg := cmd()
	if _, ok := msg.(BackToListMsg); !ok {
		t.Fatalf("unexpected message: %#v", msg)
	}
}

func TestImagePullPreview(t *testing.T) {
	screen := NewImagePullScreen(fakeExecutor{})
	screen.input.SetValue("nginx:latest")
	updated, _ := screen.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if updated.preview == nil {
		t.Fatalf("expected preview")
	}
}

func TestBuildScreenPreview(t *testing.T) {
	screen := NewBuildScreen(fakeExecutor{}, "./Containerfile")
	screen.input.SetValue("my-image:latest")
	updated, _ := screen.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if updated.preview == nil {
		t.Fatalf("expected preview")
	}
}

func TestDaemonControlConfirm(t *testing.T) {
	screen := NewDaemonControlScreen(fakeExecutor{})
	updated, _ := screen.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	if updated.confirm == nil {
		t.Fatalf("expected confirm modal")
	}
}

func TestContainerListCache(t *testing.T) {
	screen := NewContainerListScreen(fakeExecutor{})
	screen.hasLoaded = true
	if cmd := screen.fetchContainersCmd(false); cmd != nil {
		t.Fatalf("expected nil cmd when cached")
	}
}

func TestContainerListFetch(t *testing.T) {
	output := "CONTAINER ID  IMAGE  COMMAND  CREATED  STATUS  PORTS\n" +
		"abc123        nginx  web     1m      running  \n"
	screen := NewContainerListScreen(fakeExecutor{listOutput: output})
	cmd := screen.fetchContainersCmd(true)
	if cmd == nil {
		t.Fatalf("expected fetch cmd")
	}
	msg := cmd()
	loaded, ok := msg.(containerListLoadedMsg)
	if !ok || loaded.err != nil || len(loaded.containers) != 1 {
		t.Fatalf("unexpected load: %#v", msg)
	}
}

func TestContainerListSelectedContainerEmpty(t *testing.T) {
	screen := NewContainerListScreen(fakeExecutor{})
	if _, ok := screen.selectedContainer(); ok {
		t.Fatalf("expected no selection")
	}
}

type imageListExecutor struct {
	commands []models.Command
	result   models.Result
	err      error
}

func (e *imageListExecutor) Execute(cmd models.Command) (models.Result, error) {
	e.commands = append(e.commands, cmd)
	return e.result, e.err
}

func TestImageListWarningTolerance(t *testing.T) {
	exec := &imageListExecutor{result: models.Result{
		Status: models.ResultSuccess,
		Stdout: "NAME   TAG     DIGEST\nnginx  latest  sha256:abc\n",
		Stderr: "warning: skipped 1 unreadable image\n",
	}}
	screen := NewImageListScreen(exec)
	loaded, ok := screen.fetchImagesCmd()().(imageListLoadedMsg)
	if !ok || loaded.err != nil || loaded.warning == "" || len(loaded.images) != 1 {
		t.Fatalf("unexpected image list load: %#v", loaded)
	}
	updated, _ := screen.Update(loaded)
	if updated.errorMsg != "" || !strings.Contains(updated.warningMsg, "skipped 1 unreadable image") {
		t.Fatalf("expected non-fatal warning, got error=%q warning=%q", updated.errorMsg, updated.warningMsg)
	}
	if view := updated.View(); !strings.Contains(view, "skipped 1 unreadable image") {
		t.Fatalf("expected warning in view, got %q", view)
	}

	exec.result.Stderr = ""
	loaded = updated.fetchImagesCmd()().(imageListLoadedMsg)
	cleared, _ := updated.Update(loaded)
	if cleared.warningMsg != "" {
		t.Fatalf("expected warning cleared on warning-free success, got %q", cleared.warningMsg)
	}

	failing := &imageListExecutor{result: models.Result{Status: models.ResultError, Stderr: "boom"}, err: errors.New("boom")}
	failedScreen := NewImageListScreen(failing)
	failedMsg := failedScreen.fetchImagesCmd()()
	failedUpdated, _ := failedScreen.Update(failedMsg)
	if failedUpdated.errorMsg == "" {
		t.Fatalf("expected non-zero failure to set errorMsg")
	}

	emptyExec := &imageListExecutor{result: models.Result{Status: models.ResultSuccess, Stdout: "NAME  TAG  DIGEST\n"}}
	emptyScreen := NewImageListScreen(emptyExec)
	emptyMsg := emptyScreen.fetchImagesCmd()()
	emptyUpdated, _ := emptyScreen.Update(emptyMsg)
	if !strings.Contains(emptyUpdated.errorMsg, "No images found") {
		t.Fatalf("expected empty-state message, got %q", emptyUpdated.errorMsg)
	}
}

func TestServicesImports(t *testing.T) {
	_ = services.ListContainersBuilder{}
}
