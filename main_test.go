package main

import (
"bytes"
"encoding/json"
"net/http"
"net/http/httptest"
"strings"
"testing"

admissionv1 "k8s.io/api/admission/v1"
corev1 "k8s.io/api/core/v1"
metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
"k8s.io/apimachinery/pkg/runtime"
)

func TestHandleMutate(t *testing.T) {
pod := corev1.Pod{
TypeMeta: metav1.TypeMeta{
APIVersion: "v1",
Kind:       "Pod",
},
ObjectMeta: metav1.ObjectMeta{
Name:      "test-pod",
Namespace: "default",
},
Spec: corev1.PodSpec{},
}
podBytes, _ := json.Marshal(pod)

reqBody := admissionv1.AdmissionReview{
TypeMeta: metav1.TypeMeta{
APIVersion: "admission.k8s.io/v1",
Kind:       "AdmissionReview",
},
Request: &admissionv1.AdmissionRequest{
UID: "test-uid",
Object: runtime.RawExtension{
Raw: podBytes,
},
},
}
reqBytes, _ := json.Marshal(reqBody)

req := httptest.NewRequest(http.MethodPost, "/mutate-pods", bytes.NewBuffer(reqBytes))
req.Header.Set("Content-Type", "application/json")
recorder := httptest.NewRecorder()

handleMutate(recorder, req)

res := recorder.Result()
if res.StatusCode != http.StatusOK {
t.Errorf("Expected status OK, got %v", res.StatusCode)
}

var admRes admissionv1.AdmissionReview
if err := json.NewDecoder(res.Body).Decode(&admRes); err != nil {
t.Fatalf("Failed to decode response: %v", err)
}

if !admRes.Response.Allowed {
t.Errorf("Expected admission to be allowed")
}

patchStr := string(admRes.Response.Patch)
if !strings.Contains(patchStr, ReadinessGateConditionType) {
t.Errorf("Expected patch to contain ReadinessGateConditionType, got: %v", patchStr)
}
}
