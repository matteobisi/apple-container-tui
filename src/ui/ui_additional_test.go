package ui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"

	"container-tui/src/models"
	"container-tui/src/services"
)

type statusExecutor struct {
	stdout string
	result models.Result
}

func (s statusExecutor) Execute(cmd models.Command) (models.Result, error) {
	if len(cmd.Args) > 0 && cmd.Args[0] == "system" && cmd.Args[1] == "status" {
		return models.Result{Stdout: s.stdout, Status: models.ResultSuccess}, nil
	}
	return s.result, nil
}

func TestAppModelWindowSizeAndView(t *testing.T) {
	app := NewAppModel(flowExecutor{}, "1.0.0")
	model, _ := app.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	updated := model.(AppModel)
	if updated.width != 80 || updated.height != 24 {
		t.Fatalf("unexpected size: %dx%d", updated.width, updated.height)
	}
	updated.containerList.containers = []models.Container{{Name: "web", Status: models.ContainerStatusRunning, Image: "nginx"}}
	view := updated.View()
	if !strings.Contains(view, "Containers") {
		t.Fatalf("unexpected view: %q", view)
	}
}

func TestAppModelScreenChangeAndBuildSelection(t *testing.T) {
	app := NewAppModel(flowExecutor{}, "1.0.0")
	model, _ := app.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	appModel := model.(AppModel)
	model, _ = appModel.Update(screenChangeMsg{target: ScreenImagePull})
	appModel = model.(AppModel)
	if appModel.active != ScreenImagePull {
		t.Fatalf("expected image pull screen")
	}
	model, _ = appModel.Update(buildFileSelectedMsg{path: "./Containerfile"})
	appModel = model.(AppModel)
	if appModel.active != ScreenBuild {
		t.Fatalf("expected build screen")
	}
	if appModel.buildScreen.filePath != "./Containerfile" {
		t.Fatalf("unexpected build path: %s", appModel.buildScreen.filePath)
	}
	if appModel.buildScreen.viewport.Width == 0 || appModel.buildScreen.viewport.Height == 0 {
		t.Fatalf("expected build viewport sized")
	}
}

func TestAppModelSpinnerActive(t *testing.T) {
	app := NewAppModel(flowExecutor{}, "1.0.0")
	app.active = ScreenImagePull
	app.imagePull.loading = true
	model, _ := app.Update(spinner.TickMsg{})
	updated := model.(AppModel)
	if updated.spinner.View() == "" {
		t.Fatalf("expected spinner output")
	}
}

func TestContainerListDeleteConfirmation(t *testing.T) {
	screen := NewContainerListScreen(flowExecutor{})
	screen.containers = []models.Container{{ID: "abc", Name: "web", Status: models.ContainerStatusRunning}}
	updated, _ := screen.buildAndConfirmDelete()
	if updated.errorMsg == "" {
		t.Fatalf("expected error for running container")
	}

	screen.containers = []models.Container{{ID: "abc", Name: "web", Status: models.ContainerStatusStopped}}
	updated, _ = screen.buildAndConfirmDelete()
	if updated.confirm == nil {
		t.Fatalf("expected confirm modal")
	}
}

func TestContainerListFilterEditingIgnoresQuitKey(t *testing.T) {
	app := NewAppModel(flowExecutor{result: models.Result{Status: models.ResultSuccess}}, "1.0.0")
	app.active = ScreenContainerList
	app.containerList.filterEditing = true
	app.containerList.filterInput.Focus()

	updated, cmd := app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	updatedApp, ok := updated.(AppModel)
	if !ok {
		t.Fatalf("unexpected model type")
	}
	if updatedApp.containerList.filterInput.Value() != "q" {
		t.Fatalf("expected q to be typed into filter input, got %q", updatedApp.containerList.filterInput.Value())
	}
	if cmd != nil {
		if _, isQuit := cmd().(tea.QuitMsg); isQuit {
			t.Fatalf("expected editing filter to suppress global quit")
		}
	}

	plain := NewAppModel(flowExecutor{result: models.Result{Status: models.ResultSuccess}}, "1.0.0")
	plain.active = ScreenContainerList
	_, quitCmd := plain.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if quitCmd == nil {
		t.Fatalf("expected unfocused container list to keep q quit")
	}
	if _, isQuit := quitCmd().(tea.QuitMsg); !isQuit {
		t.Fatalf("expected tea.QuitMsg from unfocused q")
	}
}

func TestContainerListExecuteCommandCmd(t *testing.T) {
	screen := NewContainerListScreen(flowExecutor{result: models.Result{Status: models.ResultSuccess}})
	cmd := screen.executeCommandCmd(models.Command{Executable: "container", Args: []string{"list"}})
	msg := cmd()
	if _, ok := msg.(commandExecutedMsg); !ok {
		t.Fatalf("unexpected message: %#v", msg)
	}
}

func TestDaemonControlCommands(t *testing.T) {
	screen := NewDaemonControlScreen(statusExecutor{stdout: `{"status":"running","apiServerVersion":"1.0"}`, result: models.Result{Status: models.ResultSuccess}})
	cmd := screen.fetchStatusCmd()
	msg := cmd()
	if _, ok := msg.(daemonStatusMsg); !ok {
		t.Fatalf("unexpected status msg: %#v", msg)
	}
	action := screen.executeCommandCmd(models.Command{Executable: "container", Args: []string{"system", "start"}})
	if _, ok := action().(daemonActionMsg); !ok {
		t.Fatalf("unexpected action msg")
	}
}

func TestBuildScreenCancelAndError(t *testing.T) {
	screen := NewBuildScreen(flowExecutor{}, "./Containerfile")
	screen.input.SetValue("app:latest")
	updated, _ := screen.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if updated.preview == nil {
		t.Fatalf("expected preview")
	}
	updated, _ = updated.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	if updated.preview != nil {
		t.Fatalf("expected preview cleared")
	}
	updated, _ = updated.Update(buildResultMsg{err: errors.New("boom"), result: models.Result{Status: models.ResultError, Stderr: "boom"}})
	if updated.errorMsg == "" {
		t.Fatalf("expected error message")
	}
}

func TestBuildScreenPullToggle(t *testing.T) {
	screen := NewBuildScreen(flowExecutor{}, "./Containerfile")
	if !screen.pullLatest {
		t.Fatalf("expected pull latest enabled by default")
	}
	updated, _ := screen.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
	if updated.pullLatest {
		t.Fatalf("expected pull latest toggled off")
	}
	updated.input.SetValue("app:latest")
	updated, _ = updated.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if updated.preview == nil || strings.Contains(updated.preview.Command.String(), "--pull") {
		t.Fatalf("expected preview without pull flag")
	}
}

func TestRegistriesScreenLoadAndView(t *testing.T) {
	screen := NewRegistriesScreen(flowExecutor{})
	updated, _ := screen.Update(registriesLoadedMsg{entries: []models.RegistryLogin{{Hostname: "registry.example.com", Username: "user"}}})
	view := updated.View()
	if !strings.Contains(view, "registry.example.com") {
		t.Fatalf("expected registry hostname in view")
	}
}

func TestContainerSubmenuStoppedShowsExport(t *testing.T) {
	screen := NewContainerSubmenuScreen(flowExecutor{}).SetContainer(models.Container{ID: "abc", Name: "web", Status: models.ContainerStatusStopped})
	found, commitFound := false, false
	for _, option := range screen.options {
		if option.action == "export" {
			found = true
		}
		if option.action == "commit" {
			commitFound = true
		}
	}
	if !found {
		t.Fatalf("expected export option for stopped container")
	}
	if !commitFound {
		t.Fatalf("expected commit option for stopped container")
	}
}

func TestContainerSubmenuCommitPreview(t *testing.T) {
	screen := NewContainerSubmenuScreen(flowExecutor{}).SetContainer(models.Container{ID: "abc", Name: "web", Status: models.ContainerStatusStopped})
	index := -1
	for i, option := range screen.options {
		if option.action == "commit" {
			index = i
		}
	}
	if index < 0 {
		t.Fatalf("expected commit option")
	}
	screen.cursor = index
	updated, _ := screen.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if updated.commitInput == nil {
		t.Fatalf("expected commit reference input")
	}
	updated.commitInput.SetValue("demo:actui-test")
	updated, _ = updated.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if updated.preview == nil || !strings.Contains(updated.preview.Command.String(), "commit abc demo:actui-test") {
		t.Fatalf("expected commit preview")
	}

	empty := NewContainerSubmenuScreen(flowExecutor{}).SetContainer(models.Container{ID: "abc", Name: "web", Status: models.ContainerStatusStopped})
	empty.cursor = index
	updatedEmpty, _ := empty.Update(tea.KeyMsg{Type: tea.KeyEnter})
	updatedEmpty, _ = updatedEmpty.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if updatedEmpty.errorMsg == "" {
		t.Fatalf("expected validation message for empty reference")
	}
}

func TestContainerExportScreenPreview(t *testing.T) {
	screen := NewContainerExportScreen(flowExecutor{}).SetContainer(models.Container{ID: "abc", Name: "web", Status: models.ContainerStatusStopped})
	screen.input.SetValue(t.TempDir())
	updated, _ := screen.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if updated.preview == nil || len(updated.preview.Commands) != 2 {
		t.Fatalf("expected 2-command export preview")
	}
	if updated.preview.Commands[0].Args[0] != "commit" || updated.preview.Commands[1].Args[1] != "save" {
		t.Fatalf("expected commit then image save commands, got %#v", updated.preview.Commands)
	}
	for _, command := range updated.preview.Commands {
		for _, arg := range command.Args {
			if arg == "export" || arg == "--image" {
				t.Fatalf("unsupported command in export preview: %#v", command)
			}
		}
	}
	if updated.plan == nil || updated.plan.CleanupCommand.Executable == "" {
		t.Fatalf("expected cleanup command in export plan")
	}
}

func TestContainerExportScreenOverwriteAndDirectoryErrors(t *testing.T) {
	fixed := time.Date(2026, 3, 31, 12, 0, 0, 0, time.UTC)
	container := models.Container{ID: "abc", Name: "web", Status: models.ContainerStatusStopped}

	dir := t.TempDir()
	archivePath := filepath.Join(dir, models.BuildExportArchiveName(container.Name, container.ID, fixed))
	if err := os.WriteFile(archivePath, []byte("old"), 0o600); err != nil {
		t.Fatalf("write archive: %v", err)
	}
	screen := NewContainerExportScreen(flowExecutor{}).SetContainer(container)
	screen.Now = func() time.Time { return fixed }
	screen.input.SetValue(dir)
	updated, _ := screen.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if updated.preview == nil || updated.plan == nil || !updated.plan.ArchiveExists {
		t.Fatalf("expected overwrite preview plan")
	}
	if !strings.Contains(updated.preview.Title, "Replace") || !strings.Contains(updated.preview.Warning, archivePath) {
		t.Fatalf("expected overwrite title/warning, got %#v", updated.preview)
	}
	if view := updated.View(); !strings.Contains(view, "replace") && !strings.Contains(view, "Replace") {
		t.Fatalf("expected overwrite warning in view, got %q", view)
	}
	canceled, _ := updated.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	if canceled.preview != nil || canceled.plan != nil {
		t.Fatalf("expected cancel to clear preview and plan")
	}

	dir2 := t.TempDir()
	archiveDir := filepath.Join(dir2, models.BuildExportArchiveName(container.Name, container.ID, fixed))
	if err := os.Mkdir(archiveDir, 0o700); err != nil {
		t.Fatalf("make archive directory: %v", err)
	}
	screen2 := NewContainerExportScreen(flowExecutor{}).SetContainer(container)
	screen2.Now = func() time.Time { return fixed }
	screen2.input.SetValue(dir2)
	failed, _ := screen2.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if failed.errorMsg == "" || failed.preview != nil {
		t.Fatalf("expected directory error before preview, got error=%q preview=%#v", failed.errorMsg, failed.preview)
	}
}

func TestContainerExportScreenPromptsForCleanupAfterSuccess(t *testing.T) {
	screen := NewContainerExportScreen(flowExecutor{}).SetContainer(models.Container{ID: "abc", Name: "web", Status: models.ContainerStatusStopped})
	screen.input.SetValue(t.TempDir())
	updated, _ := screen.Update(tea.KeyMsg{Type: tea.KeyEnter})
	resultMsg := containerExportResultMsg{
		result: services.ExportWorkflowResult{
			Result:      models.Result{Status: models.ResultSuccess, Stdout: "Exported OCI archive: /tmp/out.tar"},
			ArchivePath: "/tmp/out.tar",
		},
	}
	updated, _ = updated.Update(resultMsg)
	if updated.confirm == nil {
		t.Fatalf("expected cleanup confirmation")
	}
	updated, _ = updated.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	if updated.confirm != nil {
		t.Fatalf("expected cleanup confirmation cleared")
	}
	if updated.result == nil || !strings.Contains(updated.result.Stdout, "retained") {
		t.Fatalf("expected retained image note, got %#v", updated.result)
	}
}

func TestImagePullCancelAndError(t *testing.T) {
	screen := NewImagePullScreen(flowExecutor{})
	screen.input.SetValue("nginx:latest")
	updated, _ := screen.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if updated.preview == nil {
		t.Fatalf("expected preview")
	}
	updated, _ = updated.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	if updated.preview != nil {
		t.Fatalf("expected preview cleared")
	}
	updated, _ = updated.Update(imagePullResultMsg{err: errors.New("oops"), result: models.Result{Status: models.ResultError, Stderr: "oops"}})
	if updated.errorMsg == "" {
		t.Fatalf("expected error message")
	}
}

func TestFilePickerWindowSize(t *testing.T) {
	screen := NewFilePickerScreen(flowExecutor{})
	updated, _ := screen.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	if updated.width != 120 || updated.height != 40 {
		t.Fatalf("unexpected dimensions")
	}
	if updated.picker.Height <= 0 {
		t.Fatalf("expected picker height set")
	}
}

func TestHelpScreenUpdateQuestion(t *testing.T) {
	help := HelpScreen{}
	_, cmd := help.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	msg := cmd()
	if change, ok := msg.(screenChangeMsg); !ok || change.target != ScreenContainerList {
		t.Fatalf("unexpected message")
	}
}

func TestYesNoConfirmModalViewWarning(t *testing.T) {
	modal := YesNoConfirmModal{Title: "Stop", Body: "Stop services?", Command: models.Command{Executable: "container"}, Warning: true}
	view := modal.View()
	if !strings.Contains(view, "destructive") {
		t.Fatalf("expected warning in view")
	}
}

func TestTypeToConfirmCancel(t *testing.T) {
	modal := NewTypeToConfirmModal("Delete", "match", models.Command{Executable: "container"})
	_, confirmed, canceled := modal.Handle(tea.KeyMsg{Type: tea.KeyEscape})
	if confirmed || !canceled {
		t.Fatalf("expected cancel")
	}
}

func TestThemeResolveModes(t *testing.T) {
	ApplyTheme("light")
	_ = CurrentTheme()
	ApplyTheme("dark")
	_ = RenderSuccess("ok")
	ApplyTheme("auto")
	_ = RenderWarning("warn")
}
