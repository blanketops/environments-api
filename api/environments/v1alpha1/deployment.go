/*
Copyright 2026 The BlanketOps Authors.
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// +k8s:openapi-gen=true

// Package v1alpha1 contains the Kubernetes API types for the BlanketOps
// Environments Deployment resource (v1alpha1).
//
// The Deployment CRD is a Kubernetes-native envelope around a transport-agnostic
// Deployment contract. It owns the lifecycle of a deployment operation,
// including manifest generation, GitOps repository management, and cluster
// rollout via imperative or GitOps (Flux/Kustomize/Helm) reconciliation.
// The canonical contract is stored in the opaque `spec.contract` and
// `status.contract` fields, which Kubernetes stores but does not validate.
package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

//
// ─────────────────────────────────────────────────────────────
// Deployment Spec (Kubernetes-facing envelope)
// ─────────────────────────────────────────────────────────────
//

// DeploymentSpec is a Kubernetes-native envelope around the canonical
// BlanketOps Environments Deployment contract.
//
// IMPORTANT:
// - Kubernetes does NOT understand the contents of `Contract`
// - Kubernetes does NOT validate the contents of `Contract`
// - Kubernetes ONLY stores and round-trips this field
//
// Ownership boundaries:
// - API server: envelope + metadata
// - Controller: lifecycle orchestration
// - Contract layer: semantic meaning
type DeploymentSpec struct {

	// Contract is the canonical BlanketOps Environments Deployment specification.
	//
	// This field is intentionally opaque to Kubernetes and schema generation.
	// It is preserved verbatim by the API server.
	//
	// +kubebuilder:validation:Required
	// +kubebuilder:pruning:PreserveUnknownFields
	Contract runtime.RawExtension `json:"contract"`
}

//
// ─────────────────────────────────────────────────────────────
// Deployment Status (Kubernetes-facing envelope)
// ─────────────────────────────────────────────────────────────
//

// DeploymentStatus represents observed state owned by the controller.
//
// This mirrors the contract status but remains opaque to Kubernetes.
type DeploymentStatus struct {

	// Contract is the canonical BlanketOps Environments Deployment status.
	//
	// This field is opaque and preserved verbatim.
	//
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	Contract runtime.RawExtension `json:"contract,omitempty"`

	// Conditions follows standard Kubernetes condition conventions.
	// These are intended for kubectl, UIs, and ecosystem tooling.
	//
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

//
// ─────────────────────────────────────────────────────────────
// Deployment CRD
// ─────────────────────────────────────────────────────────────
//

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Phase",type="string",JSONPath=".status.contract.phase",description="The execution phase of the overall rollout"
// +kubebuilder:printcolumn:name="Runtime",type="string",JSONPath=".status.contract.runtime",description="The backend workload runtime being used"
// +kubebuilder:printcolumn:name="Strategy",type="string",JSONPath=".status.contract.strategy",description="Workload deployment strategy"
// +kubebuilder:printcolumn:name="GitOps-Path",type="string",JSONPath=".spec.contract.manifestsRepo.path",description="The target folder path inside the GitOps repo",priority=1
// +kubebuilder:printcolumn:name="Message",type="string",JSONPath=".status.contract.message",description="Human readable diagnostics details",priority=1
// +kubebuilder:printcolumn:name="Last-Updated",type="date",JSONPath=".status.contract.lastUpdated",description="The last time the deployment status was updated",priority=1

// Deployment owns the lifecycle of a deployment operation, including manifest generation, GitOps repo commit, and cluster rollout.
// Deployment represents a declarative request to Deployment an artifact.
// This resource is a Kubernetes-native envelope around a transport-agnostic BlanketOps Environments Deployment contract.
type Deployment struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              DeploymentSpec   `json:"spec,omitempty"`
	Status            DeploymentStatus `json:"status,omitempty"`
}

//
// ─────────────────────────────────────────────────────────────
// DeploymentList
// ─────────────────────────────────────────────────────────────
//

// +kubebuilder:object:root=true

// DeploymentList contains a list of Deployment resources.
type DeploymentList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Deployment `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Deployment{}, &DeploymentList{})
}
