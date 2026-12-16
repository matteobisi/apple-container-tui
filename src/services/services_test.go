package services

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"container-tui/src/models"
)

type stubExecutor struct {
	result models.Result
	err    error
}

func (s stubExecutor) Execute(cmd models.Command) (models.Result, error) {
	return s.result, s.err
}

type queueExecutor struct {
	results  []models.Result
	errs     []error
	commands []models.Command
}

func (q *queueExecutor) Execute(cmd models.Command) (models.Result, error) {
	q.commands = append(q.commands, cmd)
	index := len(q.commands) - 1
	if index < len(q.results) {
		return q.results[index], q.errs[index]
	}
	return models.Result{Status: models.ResultSuccess}, nil
}

func jsonMarshal(entry LogEntry) ([]byte, error) {
	data, err := json.Marshal(entry)
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

func TestNormalizeRequiredToken(t *testing.T) {
	if _, err := normalizeRequiredToken("", "name"); err == nil {
		t.Fatalf("expected error for empty value")
	}
	if _, err := normalizeRequiredToken("bad value", "name"); err == nil {
		t.Fatalf("expected error for whitespace")
	}
	if value, err := normalizeRequiredToken("ok", "name"); err != nil || value != "ok" {
		t.Fatalf("unexpected result: %v %q", err, value)
	}
}

func TestKubernetesBuilders(t *testing.T) {
	list, err := KubernetesListBuilder{}.Build()
	if err != nil || strings.Join(list.Args, " ") != "cluster list" {
		t.Fatalf("unexpected list command: %v %v", list, err)
	}
	nodeList, err := KubernetesListBuilder{Nodes: true}.Build()
	if err != nil || strings.Join(nodeList.Args, " ") != "cluster list --nodes" {
		t.Fatalf("unexpected per-node list command: %v %v", nodeList, err)
	}

	create, err := KubernetesCreateBuilder{Name: "dev", CPUs: "4", Memory: "8G", RemoveOnStop: true, NodeImage: "kindest/node:latest"}.Build()
	if err != nil || strings.Join(create.Args, " ") != "cluster create --name dev --cpus 4 --memory 8G --rm --node-image kindest/node:latest" {
		t.Fatalf("unexpected create command: %v %v", create, err)
	}
	deleteCmd, err := KubernetesDeleteBuilder{ClusterName: "dev"}.Build()
	if err != nil || strings.Join(deleteCmd.Args, " ") != "cluster delete --name dev" {
		t.Fatalf("unexpected delete command: %v %v", deleteCmd, err)
	}
	multiCreate, err := KubernetesCreateBuilder{Name: "dev", Workers: "2", CNI: "NONE"}.Build()
	if err != nil || strings.Join(multiCreate.Args, " ") != "cluster create --name dev --workers 2 --cni NONE" {
		t.Fatalf("unexpected multi-worker create command: %v %v", multiCreate, err)
	}
	zeroWorkers, err := KubernetesCreateBuilder{Name: "dev", Workers: "0"}.Build()
	if err != nil || strings.Contains(strings.Join(zeroWorkers.Args, " "), "--workers") {
		t.Fatalf("zero workers must be omitted: %v %v", zeroWorkers, err)
	}
	sizedWorkers, err := KubernetesCreateBuilder{Name: "dev", Workers: "count=2,cpus=2,memory=4G"}.Build()
	if err != nil || strings.Join(sizedWorkers.Args, " ") != "cluster create --name dev --workers count=2,cpus=2,memory=4G" {
		t.Fatalf("unexpected sized workers create command: %v %v", sizedWorkers, err)
	}
	multiGroup, err := KubernetesCreateBuilder{Name: "dev", Workers: "count=1,cpus=2,memory=4G count=2,cpus=4,memory=8G"}.Build()
	if err != nil || strings.Join(multiGroup.Args, " ") != "cluster create --name dev --workers count=1,cpus=2,memory=4G --workers count=2,cpus=4,memory=8G" {
		t.Fatalf("unexpected multi-group workers create command: %v %v", multiGroup, err)
	}
	sharedStore, err := KubernetesCreateBuilder{Name: "dev", SharedImageStore: true}.Build()
	if err != nil || strings.Join(sharedStore.Args, " ") != "cluster create --name dev --shared-image-store" {
		t.Fatalf("unexpected shared-image-store create command: %v %v", sharedStore, err)
	}
	plainCreate, err := KubernetesCreateBuilder{Name: "dev"}.Build()
	if err != nil || strings.Contains(strings.Join(plainCreate.Args, " "), "--shared-image-store") {
		t.Fatalf("shared-image-store must be omitted by default: %v %v", plainCreate, err)
	}
	if _, err := (KubernetesCreateBuilder{Workers: "bad"}).Build(); err == nil {
		t.Fatal("expected invalid workers error")
	}
	if _, err := (KubernetesCreateBuilder{Workers: "count=-1"}).Build(); err == nil {
		t.Fatal("expected negative workers count error")
	}
	if _, err := (KubernetesCreateBuilder{Workers: "count=2,cpus=0"}).Build(); err == nil {
		t.Fatal("expected invalid workers cpus error")
	}
	if _, err := (KubernetesCreateBuilder{Workers: "cpus=2"}).Build(); err == nil {
		t.Fatal("expected missing workers count error")
	}
	config, err := KubernetesWriteConfigBuilder{ClusterName: "dev", KubeconfigPath: "/tmp/config"}.Build()
	if err != nil || strings.Join(config.Args, " ") != "cluster write-config --name dev --kubeconfig /tmp/config" {
		t.Fatalf("unexpected write-config command: %v %v", config, err)
	}
	if _, err := (KubernetesDeleteBuilder{}).Build(); err == nil {
		t.Fatal("expected missing cluster name error")
	}
}

func TestCommitContainerBuilder(t *testing.T) {
	cmd, err := CommitContainerBuilder{ContainerID: "abc123", Reference: "demo:actui-test"}.Build()
	if err != nil || strings.Join(cmd.Args, " ") != "commit abc123 demo:actui-test" {
		t.Fatalf("unexpected commit command: %v %v", cmd, err)
	}
	if _, err := (CommitContainerBuilder{Reference: "demo:latest"}).Build(); err == nil {
		t.Fatal("expected missing container id error")
	}
	if _, err := (CommitContainerBuilder{ContainerID: "abc123"}).Build(); err == nil {
		t.Fatal("expected missing image reference error")
	}
}

func TestListContainersBuilder(t *testing.T) {
	cmd, err := (ListContainersBuilder{}).Build()
	if err != nil || strings.Join(cmd.Args, " ") != "list --all" {
		t.Fatalf("unexpected default list command: %v %v", cmd, err)
	}

	filtered, err := (ListContainersBuilder{Labels: []string{" env=prod ", "tier"}}).Build()
	if err != nil || strings.Join(filtered.Args, " ") != "list --all --label env=prod --label tier" {
		t.Fatalf("unexpected filtered list command: %v %v", filtered, err)
	}

	equalsValue, err := (ListContainersBuilder{Labels: []string{"com.example.key=a=b", "empty="}}).Build()
	if err != nil || strings.Join(equalsValue.Args, " ") != "list --all --label com.example.key=a=b --label empty=" {
		t.Fatalf("expected literal first-equals values and empty value to pass through: %v %v", equalsValue, err)
	}

	for _, labels := range [][]string{{""}, {"   "}, {"=value"}, {"  =value"}} {
		if _, err := (ListContainersBuilder{Labels: labels}).Build(); err == nil {
			t.Fatalf("expected validation error for labels %#v", labels)
		}
	}
}

func TestParseKubernetesList(t *testing.T) {
	output := "CLUSTER  NODE  ROLE  STATE  CPUS  MEMORY  ADDR  PORTS\n" +
		"dev      dev-control-plane  control-plane,worker  running  4  8192 MB  127.0.0.1  6443\n" +
		"         dev-worker  worker  running  4  8192 MB\n"
	clusters, err := ParseKubernetesList(output)
	if err != nil || len(clusters) != 1 {
		t.Fatalf("unexpected parsed clusters: %#v %v", clusters, err)
	}
	if clusters[0].Name != "dev" || len(clusters[0].Nodes) != 2 || clusters[0].State != models.KubernetesClusterStateRunning {
		t.Fatalf("unexpected cluster: %#v", clusters[0])
	}
	clusters, err = ParseKubernetesList("")
	if err != nil || len(clusters) != 0 {
		t.Fatalf("expected empty cluster list: %#v %v", clusters, err)
	}
	clusters, err = ParseKubernetesList("CLUSTER  NODE  ROLE  STATE  CPUS  MEMORY\nsolo  solo-node  worker  stopped  2  4096 MB\ninvalid\n")
	if err != nil || len(clusters) != 1 || clusters[0].Name != "solo" || clusters[0].State != models.KubernetesClusterStateStopped {
		t.Fatalf("expected one valid cluster while ignoring malformed row: %#v %v", clusters, err)
	}
	liveOutput := "CLUSTER  NODE          ROLE                  STATE    CPUS  MEMORY    ADDR  PORTS\n" +
		"         sighup-local  control-plane,worker  stopped  6     16384 MB        6445->6443\n"
	clusters, err = ParseKubernetesList(liveOutput)
	if err != nil || len(clusters) != 1 || clusters[0].Name != "sighup-local" || clusters[0].Memory != "16384 MB" || clusters[0].Ports != "6445->6443" {
		t.Fatalf("expected blank-cluster control-plane row to be recovered: %#v %v", clusters, err)
	}
	aggregateOutput := "NAME   NODES  K8S VERSION  STATE\n" +
		"dev    3      v1.35.5      running\n" +
		"solo   1      v1.35.5      stopped\n"
	clusters, err = ParseKubernetesList(aggregateOutput)
	if err != nil || len(clusters) != 2 {
		t.Fatalf("expected two aggregate clusters: %#v %v", clusters, err)
	}
	if clusters[0].Name != "dev" || clusters[0].State != models.KubernetesClusterStateRunning || len(clusters[0].Nodes) != 0 {
		t.Fatalf("unexpected aggregate cluster: %#v", clusters[0])
	}
	if clusters[1].Name != "solo" || clusters[1].State != models.KubernetesClusterStateStopped {
		t.Fatalf("unexpected aggregate cluster: %#v", clusters[1])
	}
}

func TestBuilders(t *testing.T) {
	start := StartContainerBuilder{ContainerID: "abc"}
	cmd, err := start.Build()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cmd.Args[0] != "start" {
		t.Fatalf("unexpected args: %v", cmd.Args)
	}
	if _, err := start.Build(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := (StartContainerBuilder{ContainerID: ""}).Build(); err == nil {
		t.Fatalf("expected error for missing container id")
	}

	pull := PullImageBuilder{Reference: "nginx:latest"}
	cmd, err = pull.Build()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cmd.Args[0] != "image" || cmd.Args[1] != "pull" {
		t.Fatalf("unexpected args: %v", cmd.Args)
	}

	stop := StopContainerBuilder{ContainerID: "abc"}
	cmd, err = stop.Build()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cmd.Args[0] != "stop" {
		t.Fatalf("unexpected args: %v", cmd.Args)
	}
	if _, err := (StopContainerBuilder{ContainerID: "  "}).Build(); err == nil {
		t.Fatalf("expected error for blank container id")
	}

	deleteCmd, err := DeleteContainerBuilder{ContainerID: "abc"}.Build()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if deleteCmd.Args[0] != "delete" {
		t.Fatalf("unexpected args: %v", deleteCmd.Args)
	}
	if _, err := (DeleteContainerBuilder{ContainerID: ""}).Build(); err == nil {
		t.Fatalf("expected error for missing container id")
	}

	listCmd, err := ListContainersBuilder{}.Build()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if listCmd.Args[0] != "list" {
		t.Fatalf("unexpected args: %v", listCmd.Args)
	}
	if err := (ListContainersBuilder{}).Validate(); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}

	startDaemonCmd, err := StartDaemonBuilder{}.Build()
	if err != nil || startDaemonCmd.Args[0] != "system" {
		t.Fatalf("unexpected daemon start: %v %v", startDaemonCmd, err)
	}
	stopDaemonCmd, err := StopDaemonBuilder{}.Build()
	if err != nil || stopDaemonCmd.Args[1] != "stop" {
		t.Fatalf("unexpected daemon stop: %v %v", stopDaemonCmd, err)
	}
	statusCmd, err := CheckDaemonStatusBuilder{}.Build()
	if err != nil || statusCmd.Args[1] != "status" {
		t.Fatalf("unexpected daemon status: %v %v", statusCmd, err)
	}
	if len(statusCmd.Args) < 4 || statusCmd.Args[2] != "--format" || statusCmd.Args[3] != "json" {
		t.Fatalf("expected daemon status json args, got %v", statusCmd.Args)
	}
	registryCmd, err := RegistryListBuilder{}.Build()
	if err != nil || registryCmd.Args[0] != "registry" || registryCmd.Args[3] != "json" {
		t.Fatalf("unexpected registry list command: %v %v", registryCmd, err)
	}

	machineListCmd, err := MachineListBuilder{}.Build()
	if err != nil || strings.Join(machineListCmd.Args, " ") != "machine list --format json" {
		t.Fatalf("unexpected machine list command: %v %v", machineListCmd, err)
	}
	machineStartCmd, err := MachineStartBuilder{MachineID: "dev"}.Build()
	if err != nil || strings.Join(machineStartCmd.Args, " ") != "machine run -n dev" {
		t.Fatalf("unexpected machine start command: %v %v", machineStartCmd, err)
	}
	machineStopCmd, err := MachineStopBuilder{MachineID: "dev"}.Build()
	if err != nil || strings.Join(machineStopCmd.Args, " ") != "machine stop dev" {
		t.Fatalf("unexpected machine stop command: %v %v", machineStopCmd, err)
	}
	machineDeleteCmd, err := MachineDeleteBuilder{MachineID: "dev"}.Build()
	if err != nil || strings.Join(machineDeleteCmd.Args, " ") != "machine delete dev" {
		t.Fatalf("unexpected machine delete command: %v %v", machineDeleteCmd, err)
	}
	machineDefaultCmd, err := MachineSetDefaultBuilder{MachineID: "dev"}.Build()
	if err != nil || strings.Join(machineDefaultCmd.Args, " ") != "machine set-default dev" {
		t.Fatalf("unexpected machine set-default command: %v %v", machineDefaultCmd, err)
	}
	machineInspectCmd, err := MachineInspectBuilder{MachineID: "dev"}.Build()
	if err != nil || strings.Join(machineInspectCmd.Args, " ") != "machine inspect dev" {
		t.Fatalf("unexpected machine inspect command: %v %v", machineInspectCmd, err)
	}
	machineLogsCmd, err := MachineLogsBuilder{MachineID: "dev"}.Build()
	if err != nil || strings.Join(machineLogsCmd.Args, " ") != "machine logs dev" {
		t.Fatalf("unexpected machine logs command: %v %v", machineLogsCmd, err)
	}
	machineSetCmd, err := MachineSetBuilder{MachineID: "dev", CPUs: "4", Memory: "8G", HomeMount: "rw"}.Build()
	if err != nil || strings.Join(machineSetCmd.Args, " ") != "machine set -n dev cpus=4 memory=8G home-mount=rw" {
		t.Fatalf("unexpected machine set command: %v %v", machineSetCmd, err)
	}
	machineCreateCmd, err := MachineCreateBuilder{Image: "alpine:latest", Name: "dev"}.Build()
	if err != nil || strings.Join(machineCreateCmd.Args, " ") != "machine create alpine:latest --name dev" {
		t.Fatalf("unexpected machine create command: %v %v", machineCreateCmd, err)
	}
	machineCreateFull, err := MachineCreateBuilder{Image: "alpine:latest", Name: "dev", CPUs: "4", Memory: "8G", HomeMount: "ro"}.Build()
	if err != nil || strings.Join(machineCreateFull.Args, " ") != "machine create alpine:latest --name dev --cpus 4 --memory 8G --home-mount ro" {
		t.Fatalf("unexpected full machine create command: %v %v", machineCreateFull, err)
	}
	if _, err := (MachineCreateBuilder{Image: ""}).Build(); err == nil {
		t.Fatalf("expected error for missing image")
	}
	if _, err := (MachineCreateBuilder{Image: "alpine:latest", CPUs: "0"}).Build(); err == nil {
		t.Fatalf("expected error for invalid machine cpus")
	}
	if _, err := (MachineCreateBuilder{Image: "alpine:latest", HomeMount: "bad"}).Build(); err == nil {
		t.Fatalf("expected error for invalid home-mount")
	}
	if _, err := (MachineSetBuilder{MachineID: "dev", CPUs: "0", Memory: "8G", HomeMount: "rw"}).Build(); err == nil {
		t.Fatalf("expected error for invalid cpus")
	}
	if _, err := (MachineDeleteBuilder{MachineID: ""}).Build(); err == nil {
		t.Fatalf("expected error for missing machine id")
	}
}

func TestBuildImageBuilderTrims(t *testing.T) {
	builder := BuildImageBuilder{Tag: " tag ", FilePath: " ./Containerfile ", ContextPath: " . ", PullLatest: true}
	cmd, err := builder.Build()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cmd.Args[1] != "--pull" || cmd.Args[3] != "tag" || cmd.Args[5] != "./Containerfile" {
		t.Fatalf("unexpected args: %v", cmd.Args)
	}
}

func TestBuildImageBuilderPullOptional(t *testing.T) {
	builder := BuildImageBuilder{Tag: "tag", FilePath: "Containerfile", ContextPath: "."}
	cmd, err := builder.Build()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, arg := range cmd.Args {
		if arg == "--pull" {
			t.Fatalf("did not expect --pull in args: %v", cmd.Args)
		}
	}
}

func TestBuildImageBuilderErrors(t *testing.T) {
	builder := BuildImageBuilder{Tag: "", FilePath: "file", ContextPath: "."}
	if err := builder.Validate(); err == nil {
		t.Fatalf("expected error for missing tag")
	}
	builder = BuildImageBuilder{Tag: "tag", FilePath: "", ContextPath: "."}
	if err := builder.Validate(); err == nil {
		t.Fatalf("expected error for missing file path")
	}
	builder = BuildImageBuilder{Tag: "tag", FilePath: "file", ContextPath: ""}
	if err := builder.Validate(); err == nil {
		t.Fatalf("expected error for missing context")
	}
}

func TestPullImageBuilderErrors(t *testing.T) {
	builder := PullImageBuilder{Reference: ""}
	if err := builder.Validate(); err == nil {
		t.Fatalf("expected error for missing reference")
	}
}

func TestParseContainerList(t *testing.T) {
	output := "CONTAINER ID  IMAGE  COMMAND  CREATED  STATUS  PORTS\n" +
		"abc123        nginx  web     1m      running  0.0.0.0:8080->80/tcp\n"
	containers, err := ParseContainerList(output)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(containers) != 1 {
		t.Fatalf("expected one container")
	}
	if containers[0].ID != "abc123" {
		t.Fatalf("unexpected id: %s", containers[0].ID)
	}

	altOutput := "ID  IMAGE  OS  ARCH  STATE  ADDR  CPUS  MEMORY  STARTED\n" +
		"def456  docker.io/library/ubuntu:latest  linux  arm64  running  192.168.64.2/24  4  1024MB  2026-02-11T12:05:33Z\n"
	containers, err = ParseContainerList(altOutput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(containers) != 1 {
		t.Fatalf("expected one container")
	}
	if containers[0].ID != "def456" {
		t.Fatalf("unexpected id: %s", containers[0].ID)
	}

	containers, err = ParseContainerList("")
	if err != nil || len(containers) != 0 {
		t.Fatalf("expected empty result")
	}
}

func TestParserHelpers(t *testing.T) {
	_, err := headerIndices("MISSING", []string{"CONTAINER ID"})
	if err == nil {
		t.Fatalf("expected error for missing header")
	}

	columns := sliceColumns("abc   def", []int{0, 6})
	if len(columns) != 2 || columns[0] != "abc" {
		t.Fatalf("unexpected columns: %v", columns)
	}

	ports := parsePortMappings("0.0.0.0:8080->80/tcp")
	if len(ports) != 1 || ports[0].HostPort != 8080 {
		t.Fatalf("unexpected ports: %v", ports)
	}
}

func TestParseDaemonStatus(t *testing.T) {
	status := ParseDaemonStatus(`{"status":"running","apiServerVersion":"1.0"}`)
	if !status.Running || status.State != models.DaemonStateRunning {
		t.Fatalf("expected running status, got %#v", status)
	}
	status = ParseDaemonStatus(`{"status":"not running"}`)
	if status.Running || status.State != models.DaemonStateStopped {
		t.Fatalf("expected stopped status, got %#v", status)
	}
	status = ParseDaemonStatus(`{"apiServerVersion":"1.0"}`)
	if status.State != models.DaemonStateUnknown {
		t.Fatalf("expected unknown status, got %#v", status)
	}
}

func TestParseRegistryList(t *testing.T) {
	entries, err := ParseRegistryList(`[{"creationDate":"2025-11-04T01:17:34Z","id":"registry.example.com","labels":{},"modificationDate":"2025-11-04T01:17:34Z","name":"registry.example.com","username":"user"},{"creationDate":"2025-11-04T01:17:34Z","id":"","labels":{},"modificationDate":"2025-11-04T01:17:34Z","name":"","username":"ignored"}]`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 1 || entries[0].Hostname != "registry.example.com" {
		t.Fatalf("unexpected registry entries: %#v", entries)
	}
	if entries[0].CreatedDate.IsZero() || entries[0].ModifiedDate.IsZero() {
		t.Fatalf("expected registry dates to parse: %#v", entries[0])
	}
}

func TestParseMachineList(t *testing.T) {
	machines, err := ParseMachineList(`[{"id":"dev","image":"alpine:latest","state":"running","default":true,"cpus":4,"memory":"8G","homeMount":"rw"},{"id":"ubuntu-systemd","diskSize":250363904,"status":"stopped","default":false,"createdDate":"2026-06-11T14:32:19Z","cpus":2,"memory":4294967296},{"id":"","state":"running"},{"id":"unknown","state":"paused","homeMount":"bad"}]`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(machines) != 3 {
		t.Fatalf("expected two valid machines, got %#v", machines)
	}
	if machines[0].ID != "dev" || machines[0].State != models.MachineStateRunning || !machines[0].IsDefault || machines[0].HomeMount != "rw" {
		t.Fatalf("unexpected first machine: %#v", machines[0])
	}
	if machines[1].ID != "ubuntu-systemd" || machines[1].State != models.MachineStateStopped || machines[1].Memory != "4G" {
		t.Fatalf("expected live machine output normalization: %#v", machines[1])
	}
	if machines[2].State != models.MachineStateUnknown || machines[2].HomeMount != "rw" {
		t.Fatalf("expected normalized fallback values: %#v", machines[2])
	}

	empty, err := ParseMachineList("")
	if err != nil || len(empty) != 0 {
		t.Fatalf("expected empty machine list, got %#v err=%v", empty, err)
	}
}

func TestExportWorkflowPlanAndExecute(t *testing.T) {
	dir := t.TempDir()
	workflow := NewExportWorkflowService(nil)
	workflow.Now = func() time.Time {
		return time.Date(2026, 3, 31, 12, 0, 0, 0, time.UTC)
	}
	plan, err := workflow.Plan(models.Container{ID: "abc123", Name: "web", Status: models.ContainerStatusStopped}, dir)
	if err != nil {
		t.Fatalf("unexpected plan error: %v", err)
	}
	if len(plan.Commands) != 2 {
		t.Fatalf("expected 2 commands, got %d", len(plan.Commands))
	}
	if strings.Join(plan.Commands[0].Args, " ") != "commit abc123 "+plan.GeneratedImageRef {
		t.Fatalf("unexpected commit command: %#v", plan.Commands[0])
	}
	if strings.Join(plan.Commands[1].Args, " ") != "image save --output "+plan.ArchivePath+" "+plan.GeneratedImageRef {
		t.Fatalf("unexpected save command: %#v", plan.Commands[1])
	}
	if plan.CleanupCommand.Args[2] != plan.GeneratedImageRef {
		t.Fatalf("unexpected cleanup command: %#v", plan.CleanupCommand)
	}
	for _, command := range append(append([]models.Command{}, plan.Commands...), plan.CleanupCommand) {
		if len(command.Args) > 0 && command.Args[0] == "export" {
			t.Fatalf("unsupported export command leaked into plan: %#v", command)
		}
		for _, arg := range command.Args {
			if arg == "--image" {
				t.Fatalf("unsupported --image flag leaked into plan: %#v", command)
			}
		}
	}
	if plan.ArchiveExists {
		t.Fatalf("expected no existing archive")
	}

	exec := &queueExecutor{
		results: []models.Result{
			{Status: models.ResultSuccess, Stdout: "committed"},
			{Status: models.ResultSuccess, Stdout: "saved"},
		},
		errs: []error{nil, nil},
	}
	workflow.Executor = exec
	result, err := workflow.Execute(plan)
	if err != nil {
		t.Fatalf("unexpected execute error: %v", err)
	}
	if result.Result.Status != models.ResultSuccess {
		t.Fatalf("expected success, got %#v", result.Result)
	}
	if len(exec.commands) != 2 {
		t.Fatalf("expected commit and save only, got %#v", exec.commands)
	}
	if strings.Contains(result.Result.Stdout, "cleanup") {
		t.Fatalf("did not expect cleanup output, got %#v", result.Result)
	}
}

func TestExportWorkflowOverwriteAndDirectoryGuards(t *testing.T) {
	dir := t.TempDir()
	workflow := NewExportWorkflowService(nil)
	workflow.Now = func() time.Time {
		return time.Date(2026, 3, 31, 12, 0, 0, 0, time.UTC)
	}
	container := models.Container{ID: "abc123", Name: "web", Status: models.ContainerStatusStopped}
	plan, err := workflow.Plan(container, dir)
	if err != nil {
		t.Fatalf("unexpected initial plan error: %v", err)
	}
	if err := os.WriteFile(plan.ArchivePath, []byte("existing"), 0o600); err != nil {
		t.Fatalf("write existing archive: %v", err)
	}
	overwritePlan, err := workflow.Plan(container, dir)
	if err != nil {
		t.Fatalf("expected existing archive plan to succeed: %v", err)
	}
	if !overwritePlan.ArchiveExists {
		t.Fatalf("expected ArchiveExists true")
	}
	if err := os.Remove(plan.ArchivePath); err != nil {
		t.Fatalf("remove archive file: %v", err)
	}
	if err := os.Mkdir(plan.ArchivePath, 0o700); err != nil {
		t.Fatalf("create directory at archive path: %v", err)
	}
	if _, err := workflow.Plan(container, dir); err == nil || !strings.Contains(strings.ToLower(err.Error()), "directory") {
		t.Fatalf("expected readable directory error, got %v", err)
	}
}

func TestExportWorkflowPartialFailure(t *testing.T) {
	dir := t.TempDir()
	workflow := NewExportWorkflowService(nil)
	workflow.Now = func() time.Time {
		return time.Date(2026, 3, 31, 12, 0, 0, 0, time.UTC)
	}
	plan, err := workflow.Plan(models.Container{ID: "abc123", Name: "web", Status: models.ContainerStatusStopped}, dir)
	if err != nil {
		t.Fatalf("unexpected plan error: %v", err)
	}
	exec := &queueExecutor{
		results: []models.Result{
			{Status: models.ResultSuccess, Stdout: "committed"},
			{Status: models.ResultError, Stderr: "save failed"},
		},
		errs: []error{nil, errors.New("save failed")},
	}
	workflow.Executor = exec
	result, err := workflow.Execute(plan)
	if err == nil {
		t.Fatalf("expected execution error")
	}
	if result.Result.Status != models.ResultError {
		t.Fatalf("expected error result, got %#v", result.Result)
	}
	if len(exec.commands) != 2 {
		t.Fatalf("expected commit and save attempts only, got %#v", exec.commands)
	}
	if strings.Contains(result.Result.Stdout, "Exported OCI archive") {
		t.Fatalf("failed export must not claim archive success: %#v", result.Result)
	}
}

func TestExportWorkflowRejectsRunningContainer(t *testing.T) {
	workflow := NewExportWorkflowService(nil)
	_, err := workflow.Plan(models.Container{ID: "abc123", Name: "web", Status: models.ContainerStatusRunning}, t.TempDir())
	if err == nil {
		t.Fatalf("expected running container plan rejection")
	}
}

func TestDetectBuildFile(t *testing.T) {
	dir := t.TempDir()
	containerfile := filepath.Join(dir, "Containerfile")
	if err := os.WriteFile(containerfile, []byte("FROM scratch"), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}
	source, err := DetectBuildFile(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if source.FileType != models.BuildFileTypeContainerfile {
		t.Fatalf("unexpected file type: %s", source.FileType)
	}
}

func TestDetectBuildFileMissing(t *testing.T) {
	_, err := DetectBuildFile(t.TempDir())
	if err == nil {
		t.Fatalf("expected error for missing build file")
	}
}

func TestFormatError(t *testing.T) {
	message := FormatError(nil, "unauthorized")
	if !strings.Contains(message, "authentication") {
		t.Fatalf("unexpected message: %s", message)
	}
	message = FormatError(nil, "daemon connection failed")
	if !strings.Contains(message, "daemon") {
		t.Fatalf("unexpected message: %s", message)
	}
	message = FormatError(nil, "")
	if !strings.Contains(message, "unknown") {
		t.Fatalf("unexpected message: %s", message)
	}
}

func TestDestructiveActionMetadata(t *testing.T) {
	metadata := DestructiveActionMetadata()
	if metadata[ActionDeleteContainer].Label == "" {
		t.Fatalf("expected metadata")
	}
}

func TestIsExactMatch(t *testing.T) {
	if !IsExactMatch("a", "a") {
		t.Fatalf("expected exact match")
	}
}

func TestConfigManagerLoad(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	configPath := filepath.Join(home, ".config", "actui", "config")
	if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	content := []byte("theme_mode = \"dark\"\n")
	if err := os.WriteFile(configPath, content, 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	manager, err := NewConfigManager()
	if err != nil {
		t.Fatalf("manager: %v", err)
	}
	config, used, err := manager.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if used == "" || config.ThemeMode != "dark" {
		t.Fatalf("unexpected config: %s", used)
	}

	os.Remove(configPath)
	config, used, err = manager.Load()
	if err != nil {
		t.Fatalf("load defaults: %v", err)
	}
	if used != "" || config.DefaultBuildFile == "" {
		t.Fatalf("expected defaults")
	}
}

func TestLogWriterWrite(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	writer, err := NewLogWriter(0)
	if err != nil {
		t.Fatalf("log writer: %v", err)
	}
	entry := BuildLogEntry(models.Command{Executable: "container"}, models.Result{ExitCode: 0, Status: models.ResultSuccess, Duration: time.Second}, false)
	if err := writer.Write(entry); err != nil {
		t.Fatalf("write: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, "Library", "Application Support", "actui", "command.log")); err != nil {
		t.Fatalf("expected log file: %v", err)
	}
}

func TestLogWriterRotate(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	writer, err := NewLogWriter(1)
	if err != nil {
		t.Fatalf("log writer: %v", err)
	}
	logPath := filepath.Join(home, "Library", "Application Support", "actui", "command.log")
	if err := os.MkdirAll(filepath.Dir(logPath), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	oldEntry := LogEntry{Command: "container list", StartTime: time.Now().AddDate(0, 0, -10)}
	data, err := jsonMarshal(oldEntry)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if err := os.WriteFile(logPath, data, 0o600); err != nil {
		t.Fatalf("write log: %v", err)
	}
	if err := writer.rotateIfNeeded(); err != nil {
		t.Fatalf("rotate: %v", err)
	}
}

func TestDryRunExecutor(t *testing.T) {
	exec := DryRunExecutor{}
	result, err := exec.Execute(models.Command{Executable: "container"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != models.ResultSuccess {
		t.Fatalf("unexpected status: %s", result.Status)
	}
}

func TestRealExecutor(t *testing.T) {
	exec := RealExecutor{}
	result, err := exec.Execute(models.Command{Executable: "/bin/echo", Args: []string{"ok"}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ExitCode != 0 {
		t.Fatalf("expected exit code 0")
	}

	result, err = exec.Execute(models.Command{Executable: "/usr/bin/false"})
	if err == nil {
		t.Fatalf("expected error for false")
	}
	if result.Status != models.ResultError {
		t.Fatalf("expected error status")
	}
}

func TestLoggingExecutor(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	writer, err := NewLogWriter(0)
	if err != nil {
		t.Fatalf("log writer: %v", err)
	}
	delegate := stubExecutor{result: models.Result{ExitCode: 0, Status: models.ResultSuccess}}
	executor := NewLoggingExecutor(delegate, writer, false)
	if _, err := executor.Execute(models.Command{Executable: "container"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	noWriter := NewLoggingExecutor(delegate, nil, false)
	if _, err := noWriter.Execute(models.Command{Executable: "container"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCheckCLIWithStub(t *testing.T) {
	dir := t.TempDir()
	binPath := filepath.Join(dir, "container")
	content := "#!/bin/sh\nif [ \"$1\" = \"system\" ] && [ \"$2\" = \"version\" ]; then\n  exit 0\nfi\nexit 1\n"
	if err := os.WriteFile(binPath, []byte(content), 0o700); err != nil {
		t.Fatalf("write stub: %v", err)
	}
	oldPath := os.Getenv("PATH")
	t.Setenv("PATH", dir+string(os.PathListSeparator)+oldPath)
	if err := CheckCLI(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCheckCLIFailure(t *testing.T) {
	oldPath := os.Getenv("PATH")
	t.Setenv("PATH", "")
	if err := CheckCLI(context.Background()); err == nil {
		t.Fatalf("expected error")
	}
	t.Setenv("PATH", oldPath)
}
