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

package v1alpha1_test

import (
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/types"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	kubeinkv1alpha1 "github.com/kubeink/kubeink/api/v1alpha1"
)

const (
	testNamespace = "default"

	msgNameTooLong    = "name must be at most 52 characters"
	msgTimeZoneInCron = "set the time zone in timeZone, not in schedule"
	msgPeriodOrder    = "end must be after start"
	msgImmutableSpec  = "spec is immutable"
)

// validProfile returns a ReportProfile that the API server accepts.
func validProfile(name string) *kubeinkv1alpha1.ReportProfile {
	return &kubeinkv1alpha1.ReportProfile{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: testNamespace},
		Spec: kubeinkv1alpha1.ReportProfileSpec{
			Schedule: "0 6 1 * *",
		},
	}
}

// validReport returns a ClusterReport that the API server accepts.
func validReport(name string) *kubeinkv1alpha1.ClusterReport {
	start := time.Date(2025, time.December, 1, 5, 0, 0, 0, time.UTC)
	return &kubeinkv1alpha1.ClusterReport{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: testNamespace},
		Spec: kubeinkv1alpha1.ClusterReportSpec{
			ProfileName: "monthly",
			Trigger:     kubeinkv1alpha1.TriggerSchedule,
			Period: kubeinkv1alpha1.ReportPeriod{
				Start: metav1.NewTime(start),
				End:   metav1.NewTime(start.AddDate(0, 1, 0)),
			},
		},
	}
}

// create creates obj and, if it was created, deletes it when the spec ends.
func create(obj client.Object) error {
	err := k8sClient.Create(ctx, obj)
	if err == nil {
		DeferCleanup(func() {
			Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, obj))).To(Succeed())
		})
	}
	return err
}

// beInvalid matches an Invalid error from the API server whose message
// contains text.
func beInvalid(text string) types.GomegaMatcher {
	return SatisfyAll(
		Satisfy(apierrors.IsInvalid),
		MatchError(ContainSubstring(text)),
	)
}

var _ = Describe("ReportProfile validation", func() {
	It("fills in the defaults", func() {
		profile := validProfile("defaults")
		Expect(create(profile)).To(Succeed())

		got := &kubeinkv1alpha1.ReportProfile{}
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(profile), got)).To(Succeed())
		Expect(got.Spec.TimeZone).To(Equal("Etc/UTC"))
		Expect(got.Spec.Suspend).To(HaveValue(BeFalse()))
		Expect(got.Spec.ReportHistoryLimit).To(HaveValue(BeEquivalentTo(12)))
	})

	It("accepts a name of 52 characters", func() {
		Expect(create(validProfile(strings.Repeat("a", 52)))).To(Succeed())
	})

	It("accepts a schedule that does not parse, which the controller reports", func() {
		profile := validProfile("unparsable")
		profile.Spec.Schedule = "every month"
		Expect(create(profile)).To(Succeed())
	})

	DescribeTable("rejects an invalid profile",
		func(mutate func(*kubeinkv1alpha1.ReportProfile), text string) {
			profile := validProfile("invalid")
			mutate(profile)
			Expect(create(profile)).To(beInvalid(text))
		},
		Entry("a name longer than 52 characters",
			func(p *kubeinkv1alpha1.ReportProfile) { p.Name = strings.Repeat("a", 53) },
			msgNameTooLong),
		Entry("an empty schedule",
			func(p *kubeinkv1alpha1.ReportProfile) { p.Spec.Schedule = "" },
			"spec.schedule"),
		Entry("a schedule longer than 100 characters",
			func(p *kubeinkv1alpha1.ReportProfile) { p.Spec.Schedule = strings.Repeat("*", 101) },
			"spec.schedule"),
		Entry("a schedule with CRON_TZ",
			func(p *kubeinkv1alpha1.ReportProfile) { p.Spec.Schedule = "CRON_TZ=Europe/Madrid 0 6 1 * *" },
			msgTimeZoneInCron),
		Entry("a schedule with TZ",
			func(p *kubeinkv1alpha1.ReportProfile) { p.Spec.Schedule = "TZ=Europe/Madrid 0 6 1 * *" },
			msgTimeZoneInCron),
		Entry("a timeZone longer than 64 characters",
			func(p *kubeinkv1alpha1.ReportProfile) { p.Spec.TimeZone = strings.Repeat("a", 65) },
			"spec.timeZone"),
		Entry("a reportHistoryLimit below 1",
			func(p *kubeinkv1alpha1.ReportProfile) { p.Spec.ReportHistoryLimit = new(int32(0)) },
			"spec.reportHistoryLimit"),
		Entry("a reportHistoryLimit above 100",
			func(p *kubeinkv1alpha1.ReportProfile) { p.Spec.ReportHistoryLimit = new(int32(101)) },
			"spec.reportHistoryLimit"),
	)
})

var _ = Describe("ClusterReport validation", func() {
	It("accepts a valid report", func() {
		Expect(create(validReport("valid"))).To(Succeed())
	})

	DescribeTable("rejects an invalid report",
		func(mutate func(*kubeinkv1alpha1.ClusterReport), text string) {
			report := validReport("invalid")
			mutate(report)
			Expect(create(report)).To(beInvalid(text))
		},
		Entry("an empty profileName",
			func(r *kubeinkv1alpha1.ClusterReport) { r.Spec.ProfileName = "" },
			"spec.profileName"),
		Entry("a profileName longer than 52 characters",
			func(r *kubeinkv1alpha1.ClusterReport) { r.Spec.ProfileName = strings.Repeat("a", 53) },
			"spec.profileName"),
		Entry("a trigger other than Schedule",
			func(r *kubeinkv1alpha1.ClusterReport) { r.Spec.Trigger = "Manual" },
			"spec.trigger"),
		Entry("a period that ends when it starts",
			func(r *kubeinkv1alpha1.ClusterReport) { r.Spec.Period.End = r.Spec.Period.Start },
			msgPeriodOrder),
		Entry("a period that ends before it starts",
			func(r *kubeinkv1alpha1.ClusterReport) {
				r.Spec.Period.End = metav1.NewTime(r.Spec.Period.Start.Add(-time.Hour))
			},
			msgPeriodOrder),
	)

	Context("after creation", func() {
		var report *kubeinkv1alpha1.ClusterReport

		BeforeEach(func() {
			report = validReport("existing")
			Expect(create(report)).To(Succeed())
		})

		It("rejects a change to the profile name", func() {
			report.Spec.ProfileName = "weekly"
			Expect(k8sClient.Update(ctx, report)).To(beInvalid(msgImmutableSpec))
		})

		It("rejects a change to the period", func() {
			report.Spec.Period.End = metav1.NewTime(report.Spec.Period.End.Add(time.Hour))
			Expect(k8sClient.Update(ctx, report)).To(beInvalid(msgImmutableSpec))
		})

		It("accepts a change to the labels", func() {
			report.Labels = map[string]string{kubeinkv1alpha1.LabelProfile: "monthly"}
			Expect(k8sClient.Update(ctx, report)).To(Succeed())
		})

		It("accepts a status update", func() {
			now := metav1.NewTime(time.Now().Truncate(time.Second))
			report.Status.StartTime = &now
			report.Status.CompletionTime = &now
			report.Status.Conditions = []metav1.Condition{{
				Type:               kubeinkv1alpha1.ClusterReportConditionCompleted,
				Status:             metav1.ConditionTrue,
				Reason:             kubeinkv1alpha1.ReasonSucceeded,
				Message:            "The report was rendered and stored.",
				LastTransitionTime: now,
			}}
			Expect(k8sClient.Status().Update(ctx, report)).To(Succeed())
		})
	})
})
