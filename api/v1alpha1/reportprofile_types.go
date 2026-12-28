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

// Condition types and reasons of a ReportProfile.
const (
	// ReportProfileConditionReady is True when the profile is valid and scheduled.
	ReportProfileConditionReady = "Ready"

	// ReasonScheduled means the profile is valid and has a next scheduled time.
	ReasonScheduled = "Scheduled"
	// ReasonSuspended means the profile is suspended and creates no reports.
	ReasonSuspended = "Suspended"
	// ReasonInvalidSpec means the spec cannot be scheduled. The message says why.
	ReasonInvalidSpec = "InvalidSpec"
)

// ReportProfileSpec defines when reports are produced.
type ReportProfileSpec struct {
	// schedule is a five-field cron expression, as in a CronJob, or a macro
	// such as @monthly. Each scheduled time triggers one report. An expression
	// that does not parse is reported in the Ready condition.
	// +required
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=100
	// +kubebuilder:validation:XValidation:rule="!self.startsWith('CRON_TZ=') && !self.startsWith('TZ=')",message="set the time zone in timeZone, not in schedule"
	Schedule string `json:"schedule"`

	// timeZone is the IANA time zone in which schedule is evaluated. A name
	// that is not in the time zone database is reported in the Ready condition.
	// +optional
	// +kubebuilder:default="Etc/UTC"
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=64
	TimeZone string `json:"timeZone,omitempty"`

	// suspend stops the creation of new reports when true. Existing reports
	// are not affected.
	// +optional
	// +kubebuilder:default=false
	Suspend *bool `json:"suspend,omitempty"`

	// reportHistoryLimit is the number of ClusterReports of this profile to
	// keep. Older ones are deleted.
	// +optional
	// +kubebuilder:default=12
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=100
	ReportHistoryLimit *int32 `json:"reportHistoryLimit,omitempty"`
}

// ReportProfileStatus defines the observed state of ReportProfile.
type ReportProfileStatus struct {
	// observedGeneration is the generation of the spec that the controller
	// last acted on.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// lastScheduleTime is the scheduled time of the most recent report created.
	// +optional
	LastScheduleTime *metav1.Time `json:"lastScheduleTime,omitempty"`

	// nextScheduleTime is the next scheduled time. It is empty while the
	// profile is suspended or its spec is invalid.
	// +optional
	NextScheduleTime *metav1.Time `json:"nextScheduleTime,omitempty"`

	// lastReportName is the name of the most recent ClusterReport.
	// +optional
	// +kubebuilder:validation:MaxLength=63
	LastReportName string `json:"lastReportName,omitempty"`

	// conditions represent the current state of the profile. The Ready
	// condition is True with reason Scheduled when the profile is scheduled,
	// and False with reason Suspended or InvalidSpec otherwise.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:categories=kubeink
// +kubebuilder:printcolumn:name="Schedule",type=string,JSONPath=`.spec.schedule`
// +kubebuilder:printcolumn:name="Time Zone",type=string,JSONPath=`.spec.timeZone`
// +kubebuilder:printcolumn:name="Suspend",type=boolean,JSONPath=`.spec.suspend`
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Last Schedule",type=date,JSONPath=`.status.lastScheduleTime`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`
// +kubebuilder:validation:XValidation:rule="size(self.metadata.name) <= 52",message="name must be at most 52 characters, so that report names fit in 63"

// ReportProfile declares when cluster reports are produced. The controller
// creates a ClusterReport, owned by the profile, at each scheduled time.
type ReportProfile struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines when reports are produced.
	// +required
	Spec ReportProfileSpec `json:"spec"`

	// status defines the observed state of ReportProfile.
	// +optional
	Status ReportProfileStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// ReportProfileList contains a list of ReportProfile
type ReportProfileList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []ReportProfile `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &ReportProfile{}, &ReportProfileList{})
		return nil
	})
}
