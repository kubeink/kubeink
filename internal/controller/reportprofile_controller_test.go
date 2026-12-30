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
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clocktesting "k8s.io/utils/clock/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	kubeinkv1alpha1 "github.com/kubeink/kubeink/api/v1alpha1"
)

var _ = Describe("ReportProfile Controller", func() {
	const namespace = "default"

	// now is 15 January 2026 at 10:00 UTC. A profile that runs at 06:00 on the
	// first of each month in Madrid next runs on 1 February at 05:00 UTC.
	now := time.Date(2026, time.January, 15, 10, 0, 0, 0, time.UTC)
	nextRun := time.Date(2026, time.February, 1, 5, 0, 0, 0, time.UTC)

	var reconciler *ReportProfileReconciler

	BeforeEach(func() {
		reconciler = &ReportProfileReconciler{
			Client: k8sClient,
			Scheme: k8sClient.Scheme(),
			Clock:  clocktesting.NewFakePassiveClock(now),
		}
	})

	// createProfile creates a profile that runs monthly in Madrid, after mutate
	// changes it, and deletes it when the spec ends.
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
			Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, profile))).To(Succeed())
		})
		return profile
	}

	// reconcileProfile reconciles profile and returns the result and the
	// profile as stored afterwards.
	reconcileProfile := func(profile *kubeinkv1alpha1.ReportProfile) (reconcile.Result, *kubeinkv1alpha1.ReportProfile) {
		key := client.ObjectKeyFromObject(profile)
		result, err := reconciler.Reconcile(ctx, reconcile.Request{NamespacedName: key})
		Expect(err).NotTo(HaveOccurred())

		stored := &kubeinkv1alpha1.ReportProfile{}
		Expect(k8sClient.Get(ctx, key, stored)).To(Succeed())
		return result, stored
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

	It("schedules a valid profile", func() {
		result, stored := reconcileProfile(createProfile("scheduled", nil))

		expectReady(stored, metav1.ConditionTrue, kubeinkv1alpha1.ReasonScheduled)
		Expect(stored.Status.NextScheduleTime).NotTo(BeNil())
		Expect(stored.Status.NextScheduleTime.Time).To(BeTemporally("==", nextRun))
		Expect(result.RequeueAfter).To(Equal(nextRun.Sub(now)))
	})

	It("reports a suspended profile", func() {
		result, stored := reconcileProfile(createProfile("suspended", func(p *kubeinkv1alpha1.ReportProfile) {
			p.Spec.Suspend = new(true)
		}))

		expectReady(stored, metav1.ConditionFalse, kubeinkv1alpha1.ReasonSuspended)
		Expect(stored.Status.NextScheduleTime).To(BeNil())
		Expect(result.RequeueAfter).To(BeZero())
	})

	DescribeTable("reports an invalid spec",
		func(mutate func(*kubeinkv1alpha1.ReportProfile), text string) {
			result, stored := reconcileProfile(createProfile("invalid", mutate))

			ready := expectReady(stored, metav1.ConditionFalse, kubeinkv1alpha1.ReasonInvalidSpec)
			Expect(ready.Message).To(ContainSubstring(text))
			Expect(stored.Status.NextScheduleTime).To(BeNil())
			Expect(result.RequeueAfter).To(BeZero())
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
		_, stored := reconcileProfile(createProfile("fixed", func(p *kubeinkv1alpha1.ReportProfile) {
			p.Spec.Schedule = "every month"
		}))
		expectReady(stored, metav1.ConditionFalse, kubeinkv1alpha1.ReasonInvalidSpec)

		stored.Spec.Schedule = "0 6 1 * *"
		Expect(k8sClient.Update(ctx, stored)).To(Succeed())

		result, stored := reconcileProfile(stored)
		expectReady(stored, metav1.ConditionTrue, kubeinkv1alpha1.ReasonScheduled)
		Expect(result.RequeueAfter).To(Equal(nextRun.Sub(now)))
	})

	It("ignores a profile that no longer exists", func() {
		_, err := reconciler.Reconcile(ctx, reconcile.Request{Namespace: namespace, Name: "missing"})
		Expect(err).NotTo(HaveOccurred())
	})
})
