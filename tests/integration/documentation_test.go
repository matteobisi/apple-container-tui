package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestKubernetesAndVersionDocumentation(t *testing.T) {
	readme := readDocumentation(t, "README.md")
	menuMap := readDocumentation(t, "docs", "ai-menu-map.md")
	userGuide := readDocumentation(t, "docs", "user-guide.md")
	binaryGuide := readDocumentation(t, "docs", "binary-build-automation.md")

	for _, required := range []string{"`k`", "Kubernetes", "actui version dev", "release-version artifact", "1.8.0", "--label", "container commit", "container image save", "unreadable"} {
		if !strings.Contains(readme, required) {
			t.Errorf("README missing %q", required)
		}
	}
	for _, forbidden := range []string{"1.7.1", "container export --image", "container k8s"} {
		if strings.Contains(readme, forbidden) {
			t.Errorf("README must not reference stale or unsupported text %q", forbidden)
		}
	}
	for _, required := range []string{"KubernetesClusterList", "KubernetesClusterSubmenu", "kubernetes_builders.go", "type-to-confirm", "list_containers_builder.go", "commit_container_builder.go", "--label", "1.8.0"} {
		if !strings.Contains(menuMap, required) {
			t.Errorf("AI menu map missing %q", required)
		}
	}
	for _, forbidden := range []string{"export_container_builder.go", "container export --image", "container k8s", "1.7.1"} {
		if strings.Contains(menuMap, forbidden) {
			t.Errorf("AI menu map must not reference stale or unsupported text %q", forbidden)
		}
	}
	for _, required := range []string{"container cluster list", "container cluster list --nodes", "container cluster create", "container cluster delete", "container cluster write-config", "--shared-image-store", "container commit", "container image save", "--dry-run", "exact cluster name", "1.8.0", "--label", "overwrite", "unreadable", "k8s"} {
		if !strings.Contains(userGuide, required) {
			t.Errorf("user guide missing %q", required)
		}
	}
	for _, forbidden := range []string{"container k8s list", "container k8s create", "container k8s start", "container k8s delete", "container k8s load-image", "container k8s write-config", "container cluster load-image", "container export --image", "container k8s", "1.7.1"} {
		if strings.Contains(userGuide, forbidden) {
			t.Errorf("user guide must not reference removed command %q", forbidden)
		}
	}
	if strings.Contains(userGuide, "start action") && !strings.Contains(userGuide, "no cluster start action") {
		t.Errorf("user guide must document the removed cluster start action")
	}
	for _, required := range []string{"release-version", "before compilation", "main.version=<tag without v>", "without recomputing a tag", "1.8.0"} {
		if !strings.Contains(binaryGuide, required) {
			t.Errorf("binary automation guide missing %q", required)
		}
	}
}

func readDocumentation(t *testing.T, pathElements ...string) string {
	t.Helper()
	path := filepath.Join(append([]string{"..", ".."}, pathElements...)...)
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(contents)
}
