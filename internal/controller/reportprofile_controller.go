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

package controller

import (
	"context"
	"fmt"
	"time"

	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/clock"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	kubeinkv1alpha1 "github.com/kubeink/kubeink/api/v1alpha1"
	"github.com/kubeink/kubeink/internal/schedule"
)

// ReportProfileReconciler reconciles a ReportProfile object
type ReportProfileReconciler struct {
	client.Client
	Scheme *runtime.Scheme

	// Clock tells the time. SetupWithManager sets a real clock if it is nil,
	// and tests set a fake one.
	Clock clock.PassiveClock
}

// +kubebuilder:rbac:groups=kubeink.org,resources=reportprofiles,verbs=get;list;watch
// +kubebuilder:rbac:groups=kubeink.org,resources=reportprofiles/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=kubeink.org,resources=reportprofiles/finalizers,verbs=update

// Reconcile checks the schedule of a ReportProfile and records in its status
// whether it is scheduled and when it next runs. It requeues itself for the
// next scheduled time.
func (r *ReportProfileReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	profile := &kubeinkv1alpha1.ReportProfile{}
	if err := r.Get(ctx, req.NamespacedName, profile); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	original := profile.DeepCopy()
	now := r.Clock.Now()
	requeueAfter := updateSchedule(profile, now)

	if !equality.Semantic.DeepEqual(original.Status, profile.Status) {
		if err := r.Status().Patch(ctx, profile, client.MergeFrom(original)); err != nil {
			return ctrl.Result{}, fmt.Errorf("updating the status of the profile: %w", err)
		}
		ready := meta.FindStatusCondition(profile.Status.Conditions, kubeinkv1alpha1.ReportProfileConditionReady)
		log.Info("Updated the profile status", "reason", ready.Reason)
	}

	return ctrl.Result{RequeueAfter: requeueAfter}, nil
}

// updateSchedule sets the status of profile for the time now. It returns how
// long to wait until the next scheduled time, or zero if there is none.
func updateSchedule(profile *kubeinkv1alpha1.ReportProfile, now time.Time) time.Duration {
	profile.Status.ObservedGeneration = profile.Generation

	sched, err := schedule.Parse(profile.Spec.Schedule, profile.Spec.TimeZone)
	if err != nil {
		profile.Status.NextScheduleTime = nil
		setReady(profile, now, metav1.ConditionFalse, kubeinkv1alpha1.ReasonInvalidSpec, err.Error())
		return 0
	}

	if ptr.Deref(profile.Spec.Suspend, false) {
		profile.Status.NextScheduleTime = nil
		setReady(profile, now, metav1.ConditionFalse, kubeinkv1alpha1.ReasonSuspended,
			"The profile is suspended and creates no reports.")
		return 0
	}

	next := sched.Next(now)
	if next.IsZero() {
		profile.Status.NextScheduleTime = nil
		setReady(profile, now, metav1.ConditionFalse, kubeinkv1alpha1.ReasonInvalidSpec,
			fmt.Sprintf("schedule %q has no time in the next five years", profile.Spec.Schedule))
		return 0
	}

	profile.Status.NextScheduleTime = new(metav1.NewTime(next))
	setReady(profile, now, metav1.ConditionTrue, kubeinkv1alpha1.ReasonScheduled, "The profile is scheduled.")
	return next.Sub(now)
}

// setReady sets the Ready condition of profile. Its transition time changes
// only when its status does.
func setReady(profile *kubeinkv1alpha1.ReportProfile, now time.Time,
	status metav1.ConditionStatus, reason, message string) {
	meta.SetStatusCondition(&profile.Status.Conditions, metav1.Condition{
		Type:               kubeinkv1alpha1.ReportProfileConditionReady,
		Status:             status,
		ObservedGeneration: profile.Generation,
		LastTransitionTime: metav1.NewTime(now),
		Reason:             reason,
		Message:            message,
	})
}

// SetupWithManager sets up the controller with the Manager.
func (r *ReportProfileReconciler) SetupWithManager(mgr ctrl.Manager) error {
	if r.Clock == nil {
		r.Clock = clock.RealClock{}
	}
	return ctrl.NewControllerManagedBy(mgr).
		For(&kubeinkv1alpha1.ReportProfile{}, builder.WithPredicates(predicate.GenerationChangedPredicate{})).
		Named("reportprofile").
		Complete(r)
}
