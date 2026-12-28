/*
Copyright 2026 The kubeink Authors.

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

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// LabelProfile is the label that carries the name of the ReportProfile that
// created a ClusterReport.
const LabelProfile = "kubeink.org/profile"

// Condition types and reasons of a ClusterReport.
const (
	// ClusterReportConditionCompleted is True when the run has finished,
	// successfully or not. It is absent while the report is pending or running.
	ClusterReportConditionCompleted = "Completed"

	// ReasonSucceeded means the report was rendered and stored.
	ReasonSucceeded = "Succeeded"
	// ReasonFailed means the run gave up. The message says why.
	ReasonFailed = "Failed"
)

// TriggerType is what started a report.
// +kubebuilder:validation:Enum=Schedule
type TriggerType string

const (
	// TriggerSchedule means the report was started by the schedule of its profile.
	TriggerSchedule TriggerType = "Schedule"
)

// ReportPeriod is the time range that a report covers.
// +kubebuilder:validation:XValidation:rule="self.end > self.start",message="end must be after start"
type ReportPeriod struct {
	// start is the beginning of the period, inclusive.
	// +required
	Start metav1.Time `json:"start"`

	// end is the end of the period, exclusive.
	// +required
	End metav1.Time `json:"end"`
}

// ClusterReportSpec defines one run of a ReportProfile. The controller writes
// it when it creates the report, and it cannot change afterwards.
// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="spec is immutable"
type ClusterReportSpec struct {
	// profileName is the name of the ReportProfile, in the same namespace,
	// that created this report.
	// +required
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=52
	ProfileName string `json:"profileName"`

	// trigger is what started the run.
	// +required
	Trigger TriggerType `json:"trigger"`

	// period is the time range that the report covers.
	// +required
	Period ReportPeriod `json:"period"`
}

// ClusterReportStatus defines the observed state of ClusterReport. It is
// written by kubeink-agents.
type ClusterReportStatus struct {
	// startTime is when the agents started the run.
	// +optional
	StartTime *metav1.Time `json:"startTime,omitempty"`

	// completionTime is when the run finished, successfully or not.
	// +optional
	CompletionTime *metav1.Time `json:"completionTime,omitempty"`

	// conditions represent the current state of the report. The Completed
	// condition is True with reason Succeeded or Failed when the run has
	// finished. A report without conditions is pending.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:categories=kubeink
// +kubebuilder:printcolumn:name="Profile",type=string,JSONPath=`.spec.profileName`
// +kubebuilder:printcolumn:name="Trigger",type=string,JSONPath=`.spec.trigger`
// +kubebuilder:printcolumn:name="Period Start",type=date,JSONPath=`.spec.period.start`
// +kubebuilder:printcolumn:name="Period End",type=date,JSONPath=`.spec.period.end`
// +kubebuilder:printcolumn:name="Result",type=string,JSONPath=`.status.conditions[?(@.type=="Completed")].reason`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// ClusterReport is one run of a ReportProfile. It is the contract between the
// controller, which creates it, and kubeink-agents, which produce the report
// and record the result in its status.
type ClusterReport struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the run. It is immutable.
	// +required
	Spec ClusterReportSpec `json:"spec"`

	// status defines the observed state of ClusterReport.
	// +optional
	Status ClusterReportStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// ClusterReportList contains a list of ClusterReport
type ClusterReportList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []ClusterReport `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &ClusterReport{}, &ClusterReportList{})
		return nil
	})
}
