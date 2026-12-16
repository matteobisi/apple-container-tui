package ui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"container-tui/src/models"
)

type flowExecutor struct {
	listOutput    string
	clusterOutput string
	result        models.Result
}

func (f flowExecutor) Execute(cmd models.Command) (models.Result, error) {
	if len(cmd.Args) > 1 && cmd.Args[0] == "cluster" && cmd.Args[1] == "list" {
		output := f.clusterOutput
		if output == "" {
			output = "CLUSTER NODE ROLE STATE CPUS MEMORY ADDR PORTS\n" +
				"dev-cluster dev-cluster-control-plane control-plane running 4 8G 127.0.0.1:6443 6443\n"
		}
		return models.Result{Stdout: output, Status: models.ResultSuccess}, nil
	}
	if len(cmd.Args) > 0 && cmd.Args[0] == "list" {
		return models.Result{Stdout: f.listOutput, Status: models.ResultSuccess}, nil
	}
	if len(cmd.Args) > 1 && cmd.Args[0] == "machine" && cmd.Args[1] == "list" {
		return models.Result{Stdout: `[{"id":"dev","image":"alpine:latest","state":"running","default":true,"cpus":4,"memory":"8G","homeMount":"rw"}]`, Status: models.ResultSuccess}, nil
	}
	if len(cmd.Args) > 0 && cmd.Args[0] == "registry" {
		return models.Result{Stdout: `[{"creationDate":"2025-11-04T01:17:34Z","id":"registry.example.com","labels":{},"modificationDate":"2025-11-04T01:17:34Z","name":"registry.example.com","username":"user"}]`, Status: models.ResultSuccess}, nil
	}
	if len(cmd.Args) > 1 && cmd.Args[0] == "system" && cmd.Args[1] == "status" {
		return models.Result{Stdout: `{"status":"running"}`, Status: models.ResultSuccess}, nil
	}
	return f.result, nil
}

func TestContainerListUpdateFlows(t *testing.T) {
	output := "CONTAINER ID  IMAGE  COMMAND  CREATED  STATUS  PORTS\n" +
		"abc123        nginx  web     1m      running  \n"
	exec := flowExecutor{listOutput: output, result: models.Result{Status: models.ResultSuccess}}
	screen := NewContainerListScreen(exec)

	msg := containerListLoadedMsg{containers: []models.Container{{ID: "abc", Name: "web", Status: models.ContainerStatusRunning, Image: "nginx"}}}
	updated, _ := screen.Update(msg)
	if !updated.hasLoaded {
		t.Fatalf("expected hasLoaded true")
	}

	updated.preview = &CommandPreviewModal{Command: models.Command{Executable: "container"}}
	updated, cmd := updated.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	if cmd == nil || updated.pendingCmd == nil {
		t.Fatalf("expected command execution")
	}

	updated.confirm = nil
	updated, cmd = updated.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	if cmd == nil {
		t.Fatalf("expected refresh cmd")
	}
}

type recordingListExecutor struct {
	commands []models.Command
	stdout   string
}

func (r *recordingListExecutor) Execute(cmd models.Command) (models.Result, error) {
	r.commands = append(r.commands, cmd)
	return models.Result{Stdout: r.stdout, Status: models.ResultSuccess}, nil
}

func TestContainerListFilterFlow(t *testing.T) {
	exec := &recordingListExecutor{stdout: "CONTAINER ID  IMAGE  COMMAND  CREATED  STATUS  PORTS\n"}
	screen := NewContainerListScreen(exec)

	opened, _ := screen.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}})
	if !opened.filterEditing {
		t.Fatalf("expected filter editing to open on f")
	}
	opened.filterInput.SetValue("env=prod tier")

	applied, cmd := opened.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil || applied.filterEditing {
		t.Fatalf("expected filter apply to leave editing and fetch")
	}
	if strings.Join(applied.labels, " ") != "env=prod tier" {
		t.Fatalf("unexpected applied labels: %#v", applied.labels)
	}
	loaded, ok := cmd().(containerListLoadedMsg)
	if !ok || loaded.err != nil {
		t.Fatalf("unexpected filter fetch result: %#v", cmd())
	}
	if len(exec.commands) == 0 || strings.Join(exec.commands[len(exec.commands)-1].Args, " ") != "list --all --label env=prod --label tier" {
		t.Fatalf("unexpected filter command: %#v", exec.commands)
	}

	refreshed, refreshCmd := applied.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	if refreshCmd == nil {
		t.Fatalf("expected refresh command")
	}
	if loaded, ok := refreshCmd().(containerListLoadedMsg); !ok || loaded.err != nil {
		t.Fatalf("unexpected refresh result: %#v", loaded)
	}
	if strings.Join(exec.commands[len(exec.commands)-2].Args, " ") != "list --all --label env=prod --label tier" {
		t.Fatalf("expected refresh to preserve filters: %#v", exec.commands)
	}
	if strings.Join(refreshed.labels, " ") != "env=prod tier" {
		t.Fatalf("expected labels preserved across refresh: %#v", refreshed.labels)
	}

	clearing, _ := refreshed.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}})
	clearing.filterInput.SetValue("")
	cleared, clearCmd := clearing.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if clearCmd == nil || len(cleared.labels) != 0 {
		t.Fatalf("expected empty filter to clear labels")
	}
	if _, ok := clearCmd().(containerListLoadedMsg); !ok {
		t.Fatalf("unexpected clear fetch result")
	}
	if strings.Join(exec.commands[len(exec.commands)-1].Args, " ") != "list --all" {
		t.Fatalf("expected cleared list command, got %#v", exec.commands[len(exec.commands)-1])
	}

	invalid, _ := screen.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}})
	invalid.filterInput.SetValue("=value")
	invalidUpdated, invalidCmd := invalid.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if invalidCmd != nil || invalidUpdated.errorMsg == "" || !invalidUpdated.filterEditing {
		t.Fatalf("expected invalid filter to stay editing with error and no command")
	}

	empty := NewContainerListScreen(exec)
	empty.hasLoaded = true
	empty.labels = []string{"env=prod"}
	empty.containers = nil
	if view := empty.View(); !strings.Contains(view, "No containers match the current label filter") {
		t.Fatalf("expected filtered empty state, got %q", view)
	}

	cancel := applied.Update
	openedCancel, _ := cancel(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}})
	openedCancel.filterInput.SetValue("wrong")
	canceled, _ := openedCancel.Update(tea.KeyMsg{Type: tea.KeyEscape})
	if canceled.filterEditing || strings.Join(canceled.labels, " ") != "env=prod tier" || canceled.filterInput.Value() != "env=prod tier" {
		t.Fatalf("expected esc to cancel edits and restore applied filter: %#v %q", canceled.labels, canceled.filterInput.Value())
	}
}

func TestContainerListView(t *testing.T) {
	screen := NewContainerListScreen(flowExecutor{})
	screen.errorMsg = "oops"
	screen.loading = true
	screen.preview = &CommandPreviewModal{Command: models.Command{Executable: "container"}}
	screen.result = &models.Result{Status: models.ResultSuccess}
	screen.containers = []models.Container{{Name: "web", Status: models.ContainerStatusStopped, Image: "nginx"}}
	view := screen.View()
	if !strings.Contains(view, "Containers") {
		t.Fatalf("unexpected view")
	}
}

func TestImagePullConfirmFlow(t *testing.T) {
	exec := flowExecutor{result: models.Result{Status: models.ResultSuccess}}
	screen := NewImagePullScreen(exec)
	screen.input.SetValue("nginx:latest")
	updated, _ := screen.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if updated.preview == nil {
		t.Fatalf("expected preview")
	}
	updated, cmd := updated.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	if cmd == nil {
		t.Fatalf("expected execute cmd")
	}
	updated, _ = updated.Update(imagePullResultMsg{result: models.Result{Status: models.ResultSuccess}})
	if updated.result == nil {
		t.Fatalf("expected result")
	}
}

func TestImagePullEscHelp(t *testing.T) {
	screen := NewImagePullScreen(flowExecutor{})
	_, cmd := screen.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	msg := cmd()
	if change, ok := msg.(screenChangeMsg); !ok || change.target != ScreenHelp {
		t.Fatalf("unexpected message")
	}
	_, cmd = screen.Update(tea.KeyMsg{Type: tea.KeyEscape})
	msg = cmd()
	if _, ok := msg.(BackToListMsg); !ok {
		t.Fatalf("unexpected message")
	}
}

func TestBuildScreenConfirmFlow(t *testing.T) {
	exec := flowExecutor{result: models.Result{Status: models.ResultSuccess}}
	screen := NewBuildScreen(exec, "./Containerfile")
	screen.input.SetValue("my-app:latest")
	updated, _ := screen.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if updated.preview == nil {
		t.Fatalf("expected preview")
	}
	updated, cmd := updated.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	if cmd == nil {
		t.Fatalf("expected execute cmd")
	}
	updated, _ = updated.Update(buildResultMsg{result: models.Result{Status: models.ResultSuccess}})
	if updated.result == nil {
		t.Fatalf("expected result")
	}
}

func TestBuildScreenMissingFile(t *testing.T) {
	screen := NewBuildScreen(flowExecutor{}, "")
	updated, _ := screen.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if updated.errorMsg == "" {
		t.Fatalf("expected error")
	}
	_, cmd := updated.Update(tea.KeyMsg{Type: tea.KeyEscape})
	if cmd == nil {
		t.Fatalf("expected back cmd")
	}
}

func TestDaemonControlStatusFlow(t *testing.T) {
	exec := flowExecutor{result: models.Result{Stdout: "running", Status: models.ResultSuccess}}
	screen := NewDaemonControlScreen(exec)
	msg := daemonStatusMsg{status: models.DaemonStatus{State: models.DaemonStateRunning, Running: true}}
	updated, _ := screen.Update(msg)
	view := updated.View()
	if !strings.Contains(view, "running") {
		t.Fatalf("expected running in view")
	}
	updated, _ = updated.Update(daemonActionMsg{result: models.Result{Status: models.ResultSuccess}})
	if updated.result == nil {
		t.Fatalf("expected result")
	}
}

func TestRegistriesScreenFlow(t *testing.T) {
	screen := NewRegistriesScreen(flowExecutor{})
	updated, _ := screen.Update(registriesLoadedMsg{entries: []models.RegistryLogin{{Hostname: "registry.example.com", Username: "user"}}})
	if len(updated.entries) != 1 {
		t.Fatalf("expected one registry entry")
	}
	_, cmd := updated.Update(tea.KeyMsg{Type: tea.KeyEscape})
	if cmd == nil {
		t.Fatalf("expected back cmd")
	}
}

func TestMachineListAndSubmenuFlow(t *testing.T) {
	machine := models.ContainerMachine{ID: "dev", Image: "alpine:latest", State: models.MachineStateRunning, IsDefault: true, CPUs: 4, Memory: "8G", HomeMount: "rw"}
	screen := NewMachineListScreen(flowExecutor{})
	updated, _ := screen.Update(machineListLoadedMsg{machines: []models.ContainerMachine{machine}})
	if len(updated.machines) != 1 || !updated.hasLoaded {
		t.Fatalf("expected one loaded machine")
	}
	_, cmd := updated.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatalf("expected submenu navigation cmd")
	}
	msg := cmd()
	change, ok := msg.(screenChangeMsg)
	if !ok || change.target != ScreenMachineSubmenu || change.machine == nil || change.machine.ID != "dev" {
		t.Fatalf("unexpected navigation message: %#v", msg)
	}

	submenu := NewMachineSubmenuScreen(flowExecutor{}).SetMachine(machine)
	view := submenu.View()
	if !strings.Contains(view, "Stop machine") || strings.Contains(view, "Start machine") {
		t.Fatalf("unexpected running machine options: %s", view)
	}
	submenu.cursor = 2
	updatedSubmenu, _ := submenu.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if updatedSubmenu.preview == nil || !strings.Contains(updatedSubmenu.preview.Command.String(), "machine stop dev") {
		t.Fatalf("expected stop preview")
	}

	stopped := machine
	stopped.State = models.MachineStateStopped
	stoppedSubmenu := NewMachineSubmenuScreen(flowExecutor{}).SetMachine(stopped)
	if !strings.Contains(stoppedSubmenu.View(), "Start machine") {
		t.Fatalf("expected start action for stopped machine")
	}
	_, cmd = updated.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	if cmd == nil {
		t.Fatalf("expected create navigation cmd")
	}
	if change, ok := cmd().(screenChangeMsg); !ok || change.target != ScreenMachineCreate {
		t.Fatalf("unexpected create navigation message")
	}
}

func TestMachineDetailAndEditBackFlows(t *testing.T) {
	machine := models.ContainerMachine{ID: "dev", Image: "alpine:latest", State: models.MachineStateRunning, CPUs: 4, Memory: "8G", HomeMount: "rw"}

	inspect := NewMachineInspectScreen(flowExecutor{}).SetMachine(machine)
	_, cmd := inspect.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Fatalf("expected inspect back cmd")
	}
	if change, ok := cmd().(screenChangeMsg); !ok || change.target != ScreenMachineSubmenu {
		t.Fatalf("unexpected inspect back message")
	}

	logs := NewMachineLogsScreen(flowExecutor{}).SetMachine(machine)
	_, cmd = logs.Update(tea.KeyMsg{Type: tea.KeyEscape})
	if cmd == nil {
		t.Fatalf("expected logs back cmd")
	}

	edit := NewMachineEditResourcesScreen(flowExecutor{}).SetMachine(machine)
	updated, _ := edit.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if updated.preview == nil || !strings.Contains(updated.preview.Command.String(), "machine set -n dev cpus=4 memory=8G home-mount=rw") {
		t.Fatalf("expected resource edit preview")
	}
}

func TestMachineCreateFlow(t *testing.T) {
	screen := NewMachineCreateScreen(flowExecutor{})
	screen.inputs[0].SetValue("alpine:latest")
	screen.inputs[1].SetValue("dev")
	screen.inputs[2].SetValue("4")
	screen.inputs[3].SetValue("8G")
	screen.inputs[4].SetValue("ro")
	updated, _ := screen.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if updated.preview == nil || !strings.Contains(updated.preview.Command.String(), "machine create alpine:latest --name dev --cpus 4 --memory 8G --home-mount ro") {
		t.Fatalf("expected create preview with resources")
	}
	updated, cmd := updated.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	if cmd == nil || updated.loading != true {
		t.Fatalf("expected create execution")
	}
	updated, cmd = updated.Update(machineCreateResultMsg{result: models.Result{Status: models.ResultSuccess}})
	if cmd == nil || updated.result == nil {
		t.Fatalf("expected create result and return command")
	}

	invalid := NewMachineCreateScreen(flowExecutor{})
	invalid.inputs[0].SetValue("alpine:latest")
	invalid.inputs[2].SetValue("0")
	updatedInvalid, _ := invalid.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if updatedInvalid.preview != nil || updatedInvalid.errorMsg == "" {
		t.Fatalf("expected validation message for invalid cpus")
	}
}

func TestKubernetesFlow(t *testing.T) {
	cluster := models.KubernetesCluster{
		Name:  "dev-cluster",
		State: models.KubernetesClusterStateStopped,
		Nodes: []models.KubernetesNode{{Name: "dev-cluster-control-plane", Role: "control-plane", State: models.KubernetesClusterStateStopped}},
	}

	list := NewKubernetesClusterListScreen(flowExecutor{})
	updatedList, _ := list.Update(kubernetesListLoadedMsg{clusters: []models.KubernetesCluster{cluster}})
	_, cmd := updatedList.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatalf("expected cluster submenu navigation")
	}
	change, ok := cmd().(screenChangeMsg)
	if !ok || change.target != ScreenKubernetesClusterSubmenu || change.cluster == nil || change.cluster.Name != cluster.Name {
		t.Fatalf("unexpected cluster navigation: %#v", change)
	}

	submenu := NewKubernetesClusterSubmenuScreen(flowExecutor{}).SetCluster(cluster)
	if strings.Contains(submenu.View(), "Start cluster") {
		t.Fatalf("start action must not be offered on container 1.8.0")
	}
	if strings.Contains(submenu.View(), "Load image") {
		t.Fatalf("load-image action must not be offered on container 1.8.0")
	}
	submenu.cursor = 1
	updatedSubmenu, _ := submenu.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if updatedSubmenu.preview != nil && strings.Contains(updatedSubmenu.preview.Command.String(), "start") {
		t.Fatalf("unexpected start preview")
	}

	deleteOption := len(submenu.options) - 3
	submenu.cursor = deleteOption
	updatedSubmenu, _ = submenu.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if updatedSubmenu.confirm == nil {
		t.Fatalf("expected type-to-confirm delete")
	}
	_, cmd = list.Update(tea.KeyMsg{Type: tea.KeyEscape})
	if change, ok := cmd().(screenChangeMsg); !ok || change.target != ScreenContainerList {
		t.Fatalf("unexpected list back navigation")
	}
}

func TestKubernetesUnavailableMessage(t *testing.T) {
	screen := NewKubernetesClusterListScreen(flowExecutor{})
	updated, _ := screen.Update(kubernetesListLoadedMsg{err: errors.New("unknown command cluster")})
	if !strings.Contains(updated.View(), "Kubernetes support is unavailable") {
		t.Fatalf("expected unavailable Kubernetes message: %s", updated.View())
	}
}

func TestKubernetesFormPreviews(t *testing.T) {
	cluster := models.KubernetesCluster{Name: "dev-cluster"}

	create := NewKubernetesCreateScreen(flowExecutor{})
	create.inputs[0].SetValue("demo")
	create.inputs[5].SetValue("count=2,cpus=2,memory=4G")
	create.inputs[6].SetValue("NONE")
	create.inputs[7].SetValue("y")
	updatedCreate, _ := create.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if updatedCreate.preview == nil || !strings.Contains(updatedCreate.preview.Command.String(), "cluster create --name demo --workers count=2,cpus=2,memory=4G --cni NONE --shared-image-store") {
		t.Fatalf("expected sized-worker shared-store create preview: %v", updatedCreate.preview)
	}

	writeConfig := NewKubernetesWriteConfigScreen(flowExecutor{}).SetCluster(cluster)
	writeConfig.input.SetValue("/tmp/kubeconfig")
	updatedWriteConfig, _ := writeConfig.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if updatedWriteConfig.preview == nil || !strings.Contains(updatedWriteConfig.preview.Command.String(), "cluster write-config --name dev-cluster --kubeconfig /tmp/kubeconfig") {
		t.Fatalf("expected write-config preview")
	}
}

func TestDaemonControlStopConfirm(t *testing.T) {
	screen := NewDaemonControlScreen(flowExecutor{})
	updated, _ := screen.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'t'}})
	if updated.confirm == nil {
		t.Fatalf("expected confirm modal")
	}
	refreshed, _ := screen.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	if !refreshed.loading {
		t.Fatalf("expected loading")
	}
}

func TestAppModelUpdate(t *testing.T) {
	exec := flowExecutor{}
	app := NewAppModel(exec, "1.0.0")
	app.active = ScreenHelp
	model, cmd := app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Fatalf("expected quit cmd")
	}
	appModel := model.(AppModel)
	left, right := appModel.statusBarInfo()
	if left == "" || right != "" {
		t.Fatalf("unexpected status info")
	}
	appModel.active = ScreenImagePull
	appModel.imagePull.preview = &CommandPreviewModal{Command: models.Command{Executable: "container"}}
	_, right = appModel.statusBarInfo()
	if !strings.Contains(right, "Preview") {
		t.Fatalf("expected preview")
	}
}

func TestHelpScreenUpdate(t *testing.T) {
	help := HelpScreen{}
	_, cmd := help.Update(tea.KeyMsg{Type: tea.KeyEscape})
	msg := cmd()
	if change, ok := msg.(screenChangeMsg); !ok || change.target != ScreenContainerList {
		t.Fatalf("unexpected message")
	}
}
