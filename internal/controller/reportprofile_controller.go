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
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/events"
	"k8s.io/utils/clock"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	kubeinkv1alpha1 "github.com/kubeink/kubeink/api/v1alpha1"
	"github.com/kubeink/kubeink/internal/schedule"
)

// Event reasons and actions of the controller. The reasons of the Ready
// condition are event reasons too.
const (
	reasonReportCreated = "ReportCreated"
	reasonReportDeleted = "ReportDeleted"

	actionSchedule     = "Schedule"
	actionCreateReport = "CreateReport"
	actionDeleteReport = "DeleteReport"
)

// defaultReportHistoryLimit is the default of reportHistoryLimit in the API,
// used if the field is unset.
const defaultReportHistoryLimit = 12

// ReportProfileReconciler reconciles a ReportProfile object
type ReportProfileReconciler struct {
	client.Client
	Scheme *runtime.Scheme

	// Clock tells the time. SetupWithManager sets a real clock if it is nil,
	// and tests set a fake one.
	Clock clock.PassiveClock

	// Recorder records events on profiles. SetupWithManager sets the
	// manager's recorder if it is nil, and tests set a fake one.
	Recorder events.EventRecorder
}

// runPlan holds the scheduled times of a profile around the current time.
type runPlan struct {
	// due is the most recent scheduled time at or before now.
	due time.Time
	// start is the scheduled time before due, where the period of its report
	// starts.
	start time.Time
	// next is the first scheduled time after now.
	next time.Time
}

// +kubebuilder:rbac:groups=kubeink.org,resources=reportprofiles,verbs=get;list;watch
// +kubebuilder:rbac:groups=kubeink.org,resources=reportprofiles/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=kubeink.org,resources=reportprofiles/finalizers,verbs=update
// +kubebuilder:rbac:groups=kubeink.org,resources=clusterreports,verbs=list;watch;create;delete
// +kubebuilder:rbac:groups=events.k8s.io,resources=events,verbs=create;patch

// Reconcile checks the schedule of a ReportProfile, creates the report of its
// most recent scheduled time if it has not been created yet, records the
// result in its status and deletes the reports beyond its history limit. It
// requeues itself for the next scheduled time.
func (r *ReportProfileReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	profile := &kubeinkv1alpha1.ReportProfile{}
	if err := r.Get(ctx, req.NamespacedName, profile); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	original := profile.DeepCopy()
	now := r.Clock.Now()

	plan, scheduled := planRuns(profile, now)
	if scheduled {
		if err := r.createDueReport(ctx, profile, plan, now); err != nil {
			return ctrl.Result{}, err
		}
	}

	if !equality.Semantic.DeepEqual(original.Status, profile.Status) {
		if err := r.Status().Patch(ctx, profile, client.MergeFrom(original)); err != nil {
			return ctrl.Result{}, fmt.Errorf("updating the status of the profile: %w", err)
		}
		before := meta.FindStatusCondition(original.Status.Conditions, kubeinkv1alpha1.ReportProfileConditionReady)
		ready := meta.FindStatusCondition(profile.Status.Conditions, kubeinkv1alpha1.ReportProfileConditionReady)
		log.Info("Updated the profile status", "reason", ready.Reason)
		r.recordReadyChange(profile, before, ready)
	}

	if err := r.pruneReports(ctx, profile); err != nil {
		return ctrl.Result{}, err
	}

	if !scheduled {
		return ctrl.Result{}, nil
	}
	return ctrl.Result{RequeueAfter: plan.next.Sub(now)}, nil
}

// planRuns sets the Ready condition and the next scheduled time of profile
// for the time now. It returns the scheduled times around now, and false if
// the profile is not scheduled.
func planRuns(profile *kubeinkv1alpha1.ReportProfile, now time.Time) (runPlan, bool) {
	profile.Status.ObservedGeneration = profile.Generation

	sched, err := schedule.Parse(profile.Spec.Schedule, profile.Spec.TimeZone)
	if err != nil {
		notScheduled(profile, now, kubeinkv1alpha1.ReasonInvalidSpec, err.Error())
		return runPlan{}, false
	}

	if ptr.Deref(profile.Spec.Suspend, false) {
		notScheduled(profile, now, kubeinkv1alpha1.ReasonSuspended,
			"The profile is suspended and creates no reports.")
		return runPlan{}, false
	}

	plan := runPlan{next: sched.Next(now)}
	if plan.next.IsZero() {
		notScheduled(profile, now, kubeinkv1alpha1.ReasonInvalidSpec,
			fmt.Sprintf("schedule %q has no time in the next five years", profile.Spec.Schedule))
		return runPlan{}, false
	}

	plan.due = sched.Prev(plan.next)
	if !plan.due.IsZero() {
		plan.start = sched.Prev(plan.due)
	}
	if plan.start.IsZero() {
		notScheduled(profile, now, kubeinkv1alpha1.ReasonInvalidSpec,
			fmt.Sprintf("schedule %q has more than five years between two of its times", profile.Spec.Schedule))
		return runPlan{}, false
	}

	profile.Status.NextScheduleTime = new(metav1.NewTime(plan.next))
	setReady(profile, now, metav1.ConditionTrue, kubeinkv1alpha1.ReasonScheduled, "The profile is scheduled.")
	return plan, true
}

// createDueReport creates the report of the due time of plan, unless the
// profile already recorded a report for that time or was created after it.
// A report that already exists counts as created, so a retry after a failed
// status update never produces two reports for the same time. now is the
// current time, used to measure how late the report was created.
func (r *ReportProfileReconciler) createDueReport(ctx context.Context,
	profile *kubeinkv1alpha1.ReportProfile, plan runPlan, now time.Time) error {
	since := profile.CreationTimestamp.Time
	if last := profile.Status.LastScheduleTime; last != nil {
		since = last.Time
	}
	if !plan.due.After(since) {
		return nil
	}

	report := &kubeinkv1alpha1.ClusterReport{
		Name:      reportName(profile.Name, plan.due),
		Namespace: profile.Namespace,
		Labels:    map[string]string{kubeinkv1alpha1.LabelProfile: profile.Name},
		Spec: kubeinkv1alpha1.ClusterReportSpec{
			ProfileName: profile.Name,
			Trigger:     kubeinkv1alpha1.TriggerSchedule,
			Period: kubeinkv1alpha1.ReportPeriod{
				Start: metav1.NewTime(plan.start),
				End:   metav1.NewTime(plan.due),
			},
		},
	}
	if err := controllerutil.SetControllerReference(profile, report, r.Scheme); err != nil {
		return fmt.Errorf("setting the owner of report %s: %w", report.Name, err)
	}

	log := logf.FromContext(ctx)
	switch err := r.Create(ctx, report); {
	case err == nil:
		log.Info("Created the report", "report", report.Name)
		reportsCreated.Inc()
		reportCreationDelay.Observe(now.Sub(plan.due).Seconds())
		r.Recorder.Eventf(profile, report, corev1.EventTypeNormal, reasonReportCreated, actionCreateReport,
			"Created report %s for the period from %s to %s", report.Name,
			plan.start.UTC().Format(time.RFC3339), plan.due.UTC().Format(time.RFC3339))
	case apierrors.IsAlreadyExists(err):
		log.Info("The report already exists", "report", report.Name)
	default:
		return fmt.Errorf("creating report %s: %w", report.Name, err)
	}

	profile.Status.LastScheduleTime = new(metav1.NewTime(plan.due))
	profile.Status.LastReportName = report.Name
	return nil
}

// pruneReports deletes the reports of profile beyond its reportHistoryLimit,
// those with the oldest period first. Only reports controlled by the profile
// count, so a report created by hand with the same label is never deleted.
func (r *ReportProfileReconciler) pruneReports(ctx context.Context, profile *kubeinkv1alpha1.ReportProfile) error {
	limit := int(ptr.Deref(profile.Spec.ReportHistoryLimit, defaultReportHistoryLimit))

	list := &kubeinkv1alpha1.ClusterReportList{}
	if err := r.List(ctx, list, client.InNamespace(profile.Namespace),
		client.MatchingLabels{kubeinkv1alpha1.LabelProfile: profile.Name}); err != nil {
		return fmt.Errorf("listing the reports of the profile: %w", err)
	}

	reports := slices.DeleteFunc(list.Items, func(report kubeinkv1alpha1.ClusterReport) bool {
		return !metav1.IsControlledBy(&report, profile)
	})
	if len(reports) <= limit {
		return nil
	}

	slices.SortFunc(reports, func(a, b kubeinkv1alpha1.ClusterReport) int {
		return cmp.Or(
			b.Spec.Period.End.Compare(a.Spec.Period.End.Time),
			strings.Compare(b.Name, a.Name),
		)
	})

	log := logf.FromContext(ctx)
	for _, report := range reports[limit:] {
		switch err := r.Delete(ctx, &report); {
		case err == nil:
			log.Info("Deleted the report", "report", report.Name)
			reportsDeleted.Inc()
			r.Recorder.Eventf(profile, &report, corev1.EventTypeNormal, reasonReportDeleted, actionDeleteReport,
				"Deleted report %s, beyond the history limit of %d", report.Name, limit)
		case apierrors.IsNotFound(err):
		default:
			return fmt.Errorf("deleting report %s: %w", report.Name, err)
		}
	}
	return nil
}

// recordReadyChange records an event when the reason or the message of the
// Ready condition of profile changes. A problem with the spec is a warning.
func (r *ReportProfileReconciler) recordReadyChange(profile *kubeinkv1alpha1.ReportProfile,
	before, after *metav1.Condition) {
	if before != nil && before.Reason == after.Reason && before.Message == after.Message {
		return
	}
	eventType := corev1.EventTypeNormal
	if after.Reason == kubeinkv1alpha1.ReasonInvalidSpec {
		eventType = corev1.EventTypeWarning
	}
	r.Recorder.Eventf(profile, nil, eventType, after.Reason, actionSchedule, "%s", after.Message)
}

// reportName returns the name of the report of profile for the scheduled
// time at. A profile name of up to 52 characters keeps it within 63.
func reportName(profile string, at time.Time) string {
	return fmt.Sprintf("%s-%d", profile, at.Unix())
}

// notScheduled records in the status of profile that it is not scheduled.
func notScheduled(profile *kubeinkv1alpha1.ReportProfile, now time.Time, reason, message string) {
	profile.Status.NextScheduleTime = nil
	setReady(profile, now, metav1.ConditionFalse, reason, message)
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

// SetupWithManager sets up the controller with the Manager. It watches the
// reports that profiles own, so that a new or deleted report triggers a
// reconcile of its profile.
func (r *ReportProfileReconciler) SetupWithManager(mgr ctrl.Manager) error {
	if r.Clock == nil {
		r.Clock = clock.RealClock{}
	}
	if r.Recorder == nil {
		r.Recorder = mgr.GetEventRecorder("kubeink-reportprofile-controller")
	}
	return ctrl.NewControllerManagedBy(mgr).
		For(&kubeinkv1alpha1.ReportProfile{}, builder.WithPredicates(predicate.GenerationChangedPredicate{})).
		Owns(&kubeinkv1alpha1.ClusterReport{}).
		Named("reportprofile").
		Complete(r)
}
