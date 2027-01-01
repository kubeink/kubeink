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
	"fmt"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/prometheus/client_golang/prometheus/testutil"
	dto "github.com/prometheus/client_model/go"

	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/events"
	clocktesting "k8s.io/utils/clock/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	kubeinkv1alpha1 "github.com/kubeink/kubeink/api/v1alpha1"
)

var _ = Describe("ReportProfile Controller", func() {
	const (
		namespace      = "default"
		eventScheduled = "Normal Scheduled The profile is scheduled."
	)

	var (
		reconciler *ReportProfileReconciler
		fakeClock  *clocktesting.FakeClock
		recorder   *events.FakeRecorder
		madrid     *time.Location
	)

	BeforeEach(func() {
		var err error
		madrid, err = time.LoadLocation("Europe/Madrid")
		Expect(err).NotTo(HaveOccurred())

		fakeClock = clocktesting.NewFakeClock(time.Now())
		recorder = events.NewFakeRecorder(100)
		reconciler = &ReportProfileReconciler{
			Client:   k8sClient,
			Scheme:   k8sClient.Scheme(),
			Clock:    fakeClock,
			Recorder: recorder,
		}
	})

	// monthStart returns 06:00 in Madrid on the first day of the month that is
	// months after the month of t, the scheduled times of the test profiles.
	monthStart := func(t time.Time, months int) time.Time {
		t = t.In(madrid)
		return time.Date(t.Year(), t.Month()+time.Month(months), 1, 6, 0, 0, 0, madrid)
	}

	// firstRun returns the first scheduled time after profile was created.
	firstRun := func(profile *kubeinkv1alpha1.ReportProfile) time.Time {
		created := profile.CreationTimestamp.Time
		if run := monthStart(created, 0); run.After(created) {
			return run
		}
		return monthStart(created, 1)
	}

	// createProfile creates a profile that runs at 06:00 on the first of each
	// month in Madrid, after mutate changes it. It deletes the profile and its
	// reports when the spec ends, because envtest has no garbage collector.
	createProfile := func(name string, mutate func(*kubeinkv1alpha1.ReportProfile)) *kubeinkv1alpha1.ReportProfile {
		profile := &kubeinkv1alpha1.ReportProfile{
			Name:      name,
			Namespace: namespace,
			Spec: kubeinkv1alpha1.ReportProfileSpec{
				Schedule: "0 6 1 * *",
				TimeZone: "Europe/Madrid",
			},
		}
		if mutate != nil {
			mutate(profile)
		}
		Expect(k8sClient.Create(ctx, profile)).To(Succeed())
		DeferCleanup(func() {
			Expect(k8sClient.DeleteAllOf(ctx, &kubeinkv1alpha1.ClusterReport{}, client.InNamespace(namespace),
				client.MatchingLabels{kubeinkv1alpha1.LabelProfile: name})).To(Succeed())
			Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, profile))).To(Succeed())
		})
		return profile
	}

	// newReport returns a report labelled with the name of profile, for the
	// period from start to end, that the profile does not own.
	newReport := func(profile *kubeinkv1alpha1.ReportProfile, name string, start, end time.Time) *kubeinkv1alpha1.ClusterReport {
		return &kubeinkv1alpha1.ClusterReport{
			Name:      name,
			Namespace: namespace,
			Labels:    map[string]string{kubeinkv1alpha1.LabelProfile: profile.Name},
			Spec: kubeinkv1alpha1.ClusterReportSpec{
				ProfileName: profile.Name,
				Trigger:     kubeinkv1alpha1.TriggerSchedule,
				Period: kubeinkv1alpha1.ReportPeriod{
					Start: metav1.NewTime(start),
					End:   metav1.NewTime(end),
				},
			},
		}
	}

	// reconcileAt reconciles profile at the time now and returns the result
	// and the profile as stored afterwards.
	reconcileAt := func(profile *kubeinkv1alpha1.ReportProfile, now time.Time) (reconcile.Result, *kubeinkv1alpha1.ReportProfile) {
		fakeClock.SetTime(now)
		key := client.ObjectKeyFromObject(profile)
		result, err := reconciler.Reconcile(ctx, reconcile.Request{NamespacedName: key})
		Expect(err).NotTo(HaveOccurred())

		stored := &kubeinkv1alpha1.ReportProfile{}
		Expect(k8sClient.Get(ctx, key, stored)).To(Succeed())
		return result, stored
	}

	// recordedEvents returns the events recorded since it was last called.
	recordedEvents := func() []string {
		var recorded []string
		for {
			select {
			case event := <-recorder.Events:
				recorded = append(recorded, event)
			default:
				return recorded
			}
		}
	}

	// reportNames returns the names of the reports labelled with the name of
	// profile.
	reportNames := func(profile *kubeinkv1alpha1.ReportProfile) []string {
		reports := &kubeinkv1alpha1.ClusterReportList{}
		Expect(k8sClient.List(ctx, reports, client.InNamespace(namespace),
			client.MatchingLabels{kubeinkv1alpha1.LabelProfile: profile.Name})).To(Succeed())
		names := make([]string, 0, len(reports.Items))
		for _, report := range reports.Items {
			names = append(names, report.Name)
		}
		return names
	}

	// getReport returns the report of profile for the scheduled time at.
	getReport := func(profile *kubeinkv1alpha1.ReportProfile, at time.Time) *kubeinkv1alpha1.ClusterReport {
		report := &kubeinkv1alpha1.ClusterReport{}
		key := client.ObjectKey{Namespace: namespace, Name: reportName(profile.Name, at)}
		Expect(k8sClient.Get(ctx, key, report)).To(Succeed())
		return report
	}

	// creationDelays returns the number and the sum of the observations of the
	// report creation delay histogram.
	creationDelays := func() (uint64, float64) {
		metric := &dto.Metric{}
		Expect(reportCreationDelay.Write(metric)).To(Succeed())
		return metric.GetHistogram().GetSampleCount(), metric.GetHistogram().GetSampleSum()
	}

	// expectReady checks the Ready condition of profile.
	expectReady := func(profile *kubeinkv1alpha1.ReportProfile, status metav1.ConditionStatus, reason string) *metav1.Condition {
		ready := meta.FindStatusCondition(profile.Status.Conditions, kubeinkv1alpha1.ReportProfileConditionReady)
		Expect(ready).NotTo(BeNil())
		Expect(ready.Status).To(Equal(status))
		Expect(ready.Reason).To(Equal(reason))
		Expect(ready.ObservedGeneration).To(Equal(profile.Generation))
		Expect(profile.Status.ObservedGeneration).To(Equal(profile.Generation))
		return ready
	}

	It("schedules a profile and creates no report before its first run", func() {
		profile := createProfile("before-first-run", nil)
		run := firstRun(profile)

		result, stored := reconcileAt(profile, run.Add(-time.Hour))

		expectReady(stored, metav1.ConditionTrue, kubeinkv1alpha1.ReasonScheduled)
		Expect(stored.Status.NextScheduleTime).NotTo(BeNil())
		Expect(stored.Status.NextScheduleTime.Time).To(BeTemporally("==", run))
		Expect(stored.Status.LastScheduleTime).To(BeNil())
		Expect(result.RequeueAfter).To(Equal(time.Hour))
		Expect(reportNames(profile)).To(BeEmpty())
		Expect(recordedEvents()).To(ConsistOf(eventScheduled))
	})

	It("creates the report of a scheduled time", func() {
		profile := createProfile("first-run", nil)
		run := firstRun(profile)
		now := run.Add(time.Minute)
		createdBefore := testutil.ToFloat64(reportsCreated)
		delaysBefore, delaySumBefore := creationDelays()

		result, stored := reconcileAt(profile, now)

		Expect(reportNames(profile)).To(ConsistOf(reportName(profile.Name, run)))
		report := getReport(profile, run)
		Expect(report.Labels).To(HaveKeyWithValue(kubeinkv1alpha1.LabelProfile, profile.Name))
		Expect(metav1.IsControlledBy(report, stored)).To(BeTrue())
		Expect(report.Spec.ProfileName).To(Equal(profile.Name))
		Expect(report.Spec.Trigger).To(Equal(kubeinkv1alpha1.TriggerSchedule))
		Expect(report.Spec.Period.Start.Time).To(BeTemporally("==", monthStart(run, -1)))
		Expect(report.Spec.Period.End.Time).To(BeTemporally("==", run))

		expectReady(stored, metav1.ConditionTrue, kubeinkv1alpha1.ReasonScheduled)
		Expect(stored.Status.LastScheduleTime).NotTo(BeNil())
		Expect(stored.Status.LastScheduleTime.Time).To(BeTemporally("==", run))
		Expect(stored.Status.LastReportName).To(Equal(report.Name))
		Expect(stored.Status.NextScheduleTime.Time).To(BeTemporally("==", monthStart(run, 1)))
		Expect(result.RequeueAfter).To(Equal(monthStart(run, 1).Sub(now)))

		Expect(recordedEvents()).To(ConsistOf(
			eventScheduled,
			fmt.Sprintf("Normal ReportCreated Created report %s for the period from %s to %s", report.Name,
				monthStart(run, -1).UTC().Format(time.RFC3339), run.UTC().Format(time.RFC3339)),
		))

		Expect(testutil.ToFloat64(reportsCreated) - createdBefore).To(Equal(1.0))
		delays, delaySum := creationDelays()
		Expect(delays - delaysBefore).To(Equal(uint64(1)))
		Expect(delaySum - delaySumBefore).To(BeNumerically("~", time.Minute.Seconds()))
	})

	It("creates one report per scheduled time and records no repeated events", func() {
		profile := createProfile("each-run", nil)
		run := firstRun(profile)
		second := monthStart(run, 1)

		reconcileAt(profile, run.Add(time.Minute))
		Expect(recordedEvents()).To(HaveLen(2))

		reconcileAt(profile, run.Add(2*time.Minute))
		Expect(reportNames(profile)).To(HaveLen(1))
		Expect(recordedEvents()).To(BeEmpty())

		_, stored := reconcileAt(profile, second.Add(time.Minute))

		Expect(reportNames(profile)).To(HaveLen(2))
		report := getReport(profile, second)
		Expect(report.Spec.Period.Start.Time).To(BeTemporally("==", run))
		Expect(report.Spec.Period.End.Time).To(BeTemporally("==", second))
		Expect(stored.Status.LastReportName).To(Equal(report.Name))
		Expect(recordedEvents()).To(ConsistOf(HavePrefix("Normal ReportCreated Created report " + report.Name)))
	})

	It("creates a report only for the most recent missed time", func() {
		profile := createProfile("missed-runs", nil)
		run := firstRun(profile)
		latest := monthStart(run, 2)

		_, stored := reconcileAt(profile, latest.Add(24*time.Hour))

		Expect(reportNames(profile)).To(ConsistOf(reportName(profile.Name, latest)))
		report := getReport(profile, latest)
		Expect(report.Spec.Period.Start.Time).To(BeTemporally("==", monthStart(run, 1)))
		Expect(report.Spec.Period.End.Time).To(BeTemporally("==", latest))
		Expect(stored.Status.LastScheduleTime.Time).To(BeTemporally("==", latest))
	})

	It("records a report that already exists", func() {
		profile := createProfile("existing-report", nil)
		run := firstRun(profile)
		existing := newReport(profile, reportName(profile.Name, run), monthStart(run, -1), run)
		Expect(k8sClient.Create(ctx, existing)).To(Succeed())
		createdBefore := testutil.ToFloat64(reportsCreated)

		_, stored := reconcileAt(profile, run.Add(time.Minute))

		Expect(reportNames(profile)).To(ConsistOf(existing.Name))
		Expect(stored.Status.LastReportName).To(Equal(existing.Name))
		Expect(stored.Status.LastScheduleTime.Time).To(BeTemporally("==", run))
		Expect(recordedEvents()).To(ConsistOf(eventScheduled))
		Expect(testutil.ToFloat64(reportsCreated)).To(Equal(createdBefore), "an existing report is not counted")
	})

	It("deletes the oldest reports beyond the history limit", func() {
		profile := createProfile("history", func(p *kubeinkv1alpha1.ReportProfile) {
			p.Spec.ReportHistoryLimit = new(int32(2))
		})
		run := firstRun(profile)
		deletedBefore := testutil.ToFloat64(reportsDeleted)

		for months := range 3 {
			reconcileAt(profile, monthStart(run, months).Add(time.Minute))
		}

		Expect(reportNames(profile)).To(ConsistOf(
			reportName(profile.Name, monthStart(run, 1)),
			reportName(profile.Name, monthStart(run, 2)),
		))
		Expect(recordedEvents()).To(ContainElement(fmt.Sprintf(
			"Normal ReportDeleted Deleted report %s, beyond the history limit of 2", reportName(profile.Name, run))))
		Expect(testutil.ToFloat64(reportsDeleted) - deletedBefore).To(Equal(1.0))
	})

	It("keeps reports that the profile does not own", func() {
		profile := createProfile("foreign-report", func(p *kubeinkv1alpha1.ReportProfile) {
			p.Spec.ReportHistoryLimit = new(int32(1))
		})
		run := firstRun(profile)
		foreign := newReport(profile, "foreign-report-manual", monthStart(run, -2), monthStart(run, -1))
		Expect(k8sClient.Create(ctx, foreign)).To(Succeed())

		reconcileAt(profile, run.Add(time.Minute))

		Expect(reportNames(profile)).To(ConsistOf(foreign.Name, reportName(profile.Name, run)))
	})

	It("creates no reports while the profile is suspended", func() {
		profile := createProfile("suspended", func(p *kubeinkv1alpha1.ReportProfile) {
			p.Spec.Suspend = new(true)
		})

		result, stored := reconcileAt(profile, firstRun(profile).Add(time.Minute))

		expectReady(stored, metav1.ConditionFalse, kubeinkv1alpha1.ReasonSuspended)
		Expect(stored.Status.NextScheduleTime).To(BeNil())
		Expect(result.RequeueAfter).To(BeZero())
		Expect(reportNames(profile)).To(BeEmpty())
		Expect(recordedEvents()).To(ConsistOf("Normal Suspended The profile is suspended and creates no reports."))
	})

	DescribeTable("reports an invalid spec",
		func(mutate func(*kubeinkv1alpha1.ReportProfile), text string) {
			profile := createProfile("invalid", mutate)

			result, stored := reconcileAt(profile, profile.CreationTimestamp.Add(time.Hour))

			ready := expectReady(stored, metav1.ConditionFalse, kubeinkv1alpha1.ReasonInvalidSpec)
			Expect(ready.Message).To(ContainSubstring(text))
			Expect(stored.Status.NextScheduleTime).To(BeNil())
			Expect(result.RequeueAfter).To(BeZero())
			Expect(reportNames(profile)).To(BeEmpty())
			Expect(recordedEvents()).To(ConsistOf("Warning InvalidSpec " + ready.Message))
		},
		Entry("a schedule that does not parse",
			func(p *kubeinkv1alpha1.ReportProfile) { p.Spec.Schedule = "every month" },
			"invalid schedule"),
		Entry("a schedule that never runs",
			func(p *kubeinkv1alpha1.ReportProfile) { p.Spec.Schedule = "0 0 30 2 *" },
			"no time in the next five years"),
		Entry("an unknown time zone",
			func(p *kubeinkv1alpha1.ReportProfile) { p.Spec.TimeZone = "Mars/Olympus" },
			"invalid time zone"),
		Entry("the Local time zone",
			func(p *kubeinkv1alpha1.ReportProfile) { p.Spec.TimeZone = "Local" },
			"invalid time zone"),
	)

	It("schedules the profile once its spec is fixed", func() {
		profile := createProfile("fixed", func(p *kubeinkv1alpha1.ReportProfile) {
			p.Spec.Schedule = "every month"
		})
		now := firstRun(profile).Add(-time.Hour)

		_, stored := reconcileAt(profile, now)
		expectReady(stored, metav1.ConditionFalse, kubeinkv1alpha1.ReasonInvalidSpec)
		Expect(recordedEvents()).To(ConsistOf(HavePrefix("Warning InvalidSpec ")))

		stored.Spec.Schedule = "0 6 1 * *"
		Expect(k8sClient.Update(ctx, stored)).To(Succeed())

		result, stored := reconcileAt(stored, now)
		expectReady(stored, metav1.ConditionTrue, kubeinkv1alpha1.ReasonScheduled)
		Expect(result.RequeueAfter).To(Equal(time.Hour))
		Expect(recordedEvents()).To(ConsistOf(eventScheduled))
	})

	It("ignores a profile that no longer exists", func() {
		_, err := reconciler.Reconcile(ctx, reconcile.Request{Namespace: namespace, Name: "missing"})
		Expect(err).NotTo(HaveOccurred())
	})
})
