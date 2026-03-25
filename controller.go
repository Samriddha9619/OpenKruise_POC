package main

import (
	"context"
	"fmt"
	"log"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// Condition type injected by the webhook
const (
	BatchReadyConditionType = "kruise.io/rollout-batch-ready"
)

// PatchPodBatchReady patches the pod status to mark the readiness gate condition to True
func PatchPodBatchReady(client kubernetes.Interface, namespace, podName string) error {
	patchData := []byte(fmt.Sprintf(`{
		"status": {
			"conditions": [
				{
					"type": "%s",
					"status": "True",
					"reason": "BatchReady",
					"message": "Pod has been released for the current rollout batch"
				}
			]
		}
	}`, BatchReadyConditionType))

	_, err := client.CoreV1().Pods(namespace).Patch(
		context.TODO(),
		podName,
		// Using Strategic Merge Patch for pod status conditions
		// In actual production, typical JSON patch might be safer or apply patch
		"application/strategic-merge-patch+json", 
		patchData,
		metav1.PatchOptions{},
		"status",
	)

	if err != nil {
		log.Printf("Failed to patch pod %s/%s readiness gate: %v\n", namespace, podName, err)
		return err
	}

	log.Printf("Successfully patched pod %s/%s readiness gate to True\n", namespace, podName)
	return nil
}

// In real Kruise, this would be part of the Reconcile loop for Rollouts
