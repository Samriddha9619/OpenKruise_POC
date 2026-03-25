package main

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func TestPatchPodBatchReady(t *testing.T) {
	fakeClient := fake.NewSimpleClientset(&corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-pod",
			Namespace: "default",
		},
	})

	err := PatchPodBatchReady(fakeClient, "default", "test-pod")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	actions := fakeClient.Actions()
	if len(actions) == 0 {
		t.Fatalf("Expected patch action, got none")
	}

	patchAction := actions[0]
	if patchAction.GetVerb() != "patch" {
		t.Errorf("Expected patch action, got %s", patchAction.GetVerb())
	}

	if patchAction.GetResource().Resource != "pods" {
		t.Errorf("Expected to patch resource 'pods', got %s", patchAction.GetResource().Resource)
	}
	
	// Double-check the patched subresource (status) if needed by casting to PatchAction
}
