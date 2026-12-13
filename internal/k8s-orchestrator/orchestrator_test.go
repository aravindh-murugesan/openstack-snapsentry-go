package k8sorchestrator

import (
	"context"
	"slices"
	"strings"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func testConfig() *DeploymentConfig {
	return &DeploymentConfig{
		Namespace: "snapsentry",
		ProjectInfo: ProjectInfo{
			ProjectID:   "abc123",
			ProjectName: "demo",
			DomainID:    "default",
		},
		Image:    "snapsentry:v1",
		LogLevel: "info",
	}
}

func TestUpdateSnapsentryController(t *testing.T) {
	ctx := context.Background()
	s := &SnapsentryOrchestrator{client: fake.NewClientset()}

	if err := s.CreateSnapsentryController(ctx, testConfig()); err != nil {
		t.Fatalf("create: %v", err)
	}

	// Simulate changes made by an admin that the update must keep.
	deployments := s.client.AppsV1().Deployments("snapsentry")
	existing, err := deployments.Get(ctx, "snapsentry-abc123", metav1.GetOptions{})
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	existing.Spec.Replicas = new(int32(0))
	existing.Spec.Template.Annotations = map[string]string{
		"kubectl.kubernetes.io/restartedAt": "2026-12-13T00:00:00Z",
	}
	existing.Labels["team"] = "storage"
	if _, err := deployments.Update(ctx, existing, metav1.UpdateOptions{}); err != nil {
		t.Fatalf("seed update: %v", err)
	}

	config := testConfig()
	config.Image = "snapsentry:v2"
	config.LogLevel = "debug"
	config.LimitMemory = "256Mi"
	if _, err := s.UpdateSnapsentryController(ctx, config); err != nil {
		t.Fatalf("update: %v", err)
	}

	got, err := deployments.Get(ctx, "snapsentry-abc123", metav1.GetOptions{})
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	container := got.Spec.Template.Spec.Containers[0]
	if container.Image != "snapsentry:v2" {
		t.Errorf("image = %q, want snapsentry:v2", container.Image)
	}
	if i := slices.Index(container.Args, "--log-level"); i < 0 || container.Args[i+1] != "debug" {
		t.Errorf("args = %v, want --log-level debug", container.Args)
	}
	if mem := container.Resources.Limits.Memory().String(); mem != "256Mi" {
		t.Errorf("memory limit = %s, want 256Mi", mem)
	}
	if *got.Spec.Replicas != 0 {
		t.Errorf("replicas = %d, want 0 kept", *got.Spec.Replicas)
	}
	if got.Spec.Template.Annotations["kubectl.kubernetes.io/restartedAt"] == "" {
		t.Errorf("pod template annotations were dropped: %v", got.Spec.Template.Annotations)
	}
	if got.Labels["team"] != "storage" || got.Labels["app"] != "snapsentry-go" {
		t.Errorf("labels = %v, want extra labels kept and app label set", got.Labels)
	}
}

func TestUpdateSnapsentryControllerRenamedProject(t *testing.T) {
	ctx := context.Background()
	s := &SnapsentryOrchestrator{client: fake.NewClientset()}

	if err := s.CreateSnapsentryController(ctx, testConfig()); err != nil {
		t.Fatalf("create: %v", err)
	}

	config := testConfig()
	config.ProjectInfo.ProjectName = "renamed"
	_, err := s.UpdateSnapsentryController(ctx, config)
	if err == nil || !strings.Contains(err.Error(), "selector") {
		t.Fatalf("err = %v, want selector error", err)
	}
}

func TestUpdateSnapsentryControllerMissing(t *testing.T) {
	s := &SnapsentryOrchestrator{client: fake.NewClientset()}
	if _, err := s.UpdateSnapsentryController(context.Background(), testConfig()); err == nil {
		t.Fatal("expected an error for a missing deployment")
	}
}
