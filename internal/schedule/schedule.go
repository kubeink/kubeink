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

// Package schedule parses the schedule of a ReportProfile and computes its
// scheduled times. It uses the same cron parser as the Kubernetes CronJob
// controller, so a schedule means the same in both.
package schedule

import (
	"errors"
	"fmt"
	"strings"
	"time"

	// Embed the time zone database, so that time zones resolve the same way
	// whatever the image or the host the controller runs on.
	_ "time/tzdata"

	"github.com/robfig/cron/v3"
)

// maxLookBack is how far Prev searches, the same five years that the cron
// parser searches forward in Next.
const maxLookBack = 5 * 366 * 24 * time.Hour

// Schedule is a cron schedule evaluated in a time zone.
type Schedule struct {
	cronSchedule cron.Schedule
	location     *time.Location
}

// Parse parses expr, a five-field cron expression or a macro such as
// @monthly, to be evaluated in the IANA time zone timeZone.
func Parse(expr, timeZone string) (*Schedule, error) {
	if strings.HasPrefix(expr, "CRON_TZ=") || strings.HasPrefix(expr, "TZ=") {
		return nil, errors.New("invalid schedule: set the time zone in timeZone, not in schedule")
	}
	if timeZone == "" || strings.EqualFold(timeZone, "Local") {
		return nil, fmt.Errorf("invalid time zone %q: must be an IANA time zone name", timeZone)
	}

	location, err := time.LoadLocation(timeZone)
	if err != nil {
		return nil, fmt.Errorf("invalid time zone %q: %w", timeZone, err)
	}

	parsed, err := cron.ParseStandard(expr)
	if err != nil {
		return nil, fmt.Errorf("invalid schedule %q: %w", expr, err)
	}

	return &Schedule{cronSchedule: parsed, location: location}, nil
}

// Next returns the first scheduled time after t. It returns the zero time if
// the schedule has no time in the next five years, such as "0 0 30 2 *".
func (s *Schedule) Next(t time.Time) time.Time {
	return s.cronSchedule.Next(t.In(s.location))
}

// Prev returns the last scheduled time before t. It returns the zero time if
// the schedule has no time in the five years before t.
//
// The cron parser only searches forward, so Prev looks back over a window
// that doubles from one minute until it holds a scheduled time, and then
// walks forward to the last one before t.
func (s *Schedule) Prev(t time.Time) time.Time {
	t = t.In(s.location)
	for window := time.Minute; ; window *= 2 {
		if window > maxLookBack {
			window = maxLookBack
		}

		first := s.cronSchedule.Next(t.Add(-window))
		if !first.IsZero() && first.Before(t) {
			last := first
			for next := s.cronSchedule.Next(last); !next.IsZero() && next.Before(t); next = s.cronSchedule.Next(next) {
				last = next
			}
			return last
		}

		if window == maxLookBack {
			return time.Time{}
		}
	}
}
