package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	admissionv1 "k8s.io/api/admission/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/klog/v2"
)

const (
	ReadinessGateConditionType = "kruise.io/rollout-batch-ready"
)

func handleMutate(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}

	admReview := admissionv1.AdmissionReview{}
	if err := json.Unmarshal(body, &admReview); err != nil {
		http.Error(w, "Failed to unmarshal request", http.StatusBadRequest)
		return
	}

	pod := corev1.Pod{}
	if err := json.Unmarshal(admReview.Request.Object.Raw, &pod); err != nil {
		http.Error(w, "Failed to unmarshal pod", http.StatusBadRequest)
		return
	}

	hasGate := false
	for _, gate := range pod.Spec.ReadinessGates {
		if gate.ConditionType == ReadinessGateConditionType {
			hasGate = true
			break
		}
	}

	var patch []map[string]interface{}
	if !hasGate {
		if len(pod.Spec.ReadinessGates) == 0 {
			patch = append(patch, map[string]interface{}{
				"op":    "add",
				"path":  "/spec/readinessGates",
				"value": []corev1.PodReadinessGate{{ConditionType: ReadinessGateConditionType}},
			})
		} else {
			patch = append(patch, map[string]interface{}{
				"op":    "add",
				"path":  "/spec/readinessGates/-",
				"value": corev1.PodReadinessGate{ConditionType: ReadinessGateConditionType},
			})
		}
	}

	patchBytes, err := json.Marshal(patch)
	if err != nil {
		http.Error(w, "Failed to marshal patch", http.StatusInternalServerError)
		return
	}

	admReview.Response = &admissionv1.AdmissionResponse{
		UID:     admReview.Request.UID,
		Allowed: true,
		Patch:   patchBytes,
		PatchType: func() *admissionv1.PatchType {
			pt := admissionv1.PatchTypeJSONPatch
			return &pt
		}(),
	}

	respBytes, err := json.Marshal(admReview)
	if err != nil {
		http.Error(w, "Failed to marshal response", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(respBytes)
}

func main() {
	http.HandleFunc("/mutate-pods", handleMutate)

	fmt.Println("Starting mock Mutating Webhook on :8443")
	if err := http.ListenAndServe(":8443", nil); err != nil {
		klog.Fatalf("Failed to start server: %v", err)
	}
}
