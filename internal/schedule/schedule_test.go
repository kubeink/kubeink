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

package schedule_test

import (
	"strings"
	"testing"
	"time"

	"github.com/kubeink/kubeink/internal/schedule"
)

const (
	monthly  = "0 6 1 * *"
	leapDay  = "0 0 29 2 *"
	neverRun = "0 0 30 2 *"
	utcZone  = "Etc/UTC"
	madrid   = "Europe/Madrid"

	invalidSchedule = "invalid schedule"
	invalidTimeZone = "invalid time zone"
)

// in2026 returns the given hour of a day of 2026, in UTC.
func in2026(month time.Month, day, hour int) time.Time {
	return time.Date(2026, month, day, hour, 0, 0, 0, time.UTC)
}

type timeCase struct {
	name     string
	expr     string
	timeZone string
	at       time.Time
	want     time.Time
}

func parse(t *testing.T, tc timeCase) *schedule.Schedule {
	t.Helper()
	s, err := schedule.Parse(tc.expr, tc.timeZone)
	if err != nil {
		t.Fatalf("Parse(%q, %q) returned error: %v", tc.expr, tc.timeZone, err)
	}
	return s
}

func TestNext(t *testing.T) {
	tests := []timeCase{
		{
			name:     "monthly in Madrid in winter",
			expr:     monthly,
			timeZone: madrid,
			at:       in2026(time.January, 15, 10),
			want:     in2026(time.February, 1, 5),
		},
		{
			name:     "monthly in Madrid in summer",
			expr:     monthly,
			timeZone: madrid,
			at:       in2026(time.June, 15, 10),
			want:     in2026(time.July, 1, 4),
		},
		{
			name:     "macro in UTC",
			expr:     "@monthly",
			timeZone: utcZone,
			at:       in2026(time.January, 15, 10),
			want:     in2026(time.February, 1, 0),
		},
		{
			name:     "exactly on a scheduled time",
			expr:     monthly,
			timeZone: utcZone,
			at:       in2026(time.February, 1, 6),
			want:     in2026(time.March, 1, 6),
		},
		{
			name:     "a schedule that never runs",
			expr:     neverRun,
			timeZone: utcZone,
			at:       in2026(time.January, 1, 0),
			want:     time.Time{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := parse(t, tc).Next(tc.at); !got.Equal(tc.want) {
				t.Errorf("Next(%v) = %v, want %v", tc.at, got, tc.want)
			}
		})
	}
}

func TestPrev(t *testing.T) {
	tests := []timeCase{
		{
			name:     "monthly in Madrid in the middle of a month",
			expr:     monthly,
			timeZone: madrid,
			at:       in2026(time.January, 15, 10),
			want:     in2026(time.January, 1, 5),
		},
		{
			name:     "exactly on a scheduled time",
			expr:     monthly,
			timeZone: madrid,
			at:       in2026(time.February, 1, 5),
			want:     in2026(time.January, 1, 5),
		},
		{
			name:     "across the change to summer time",
			expr:     monthly,
			timeZone: madrid,
			at:       in2026(time.April, 1, 4),
			want:     in2026(time.March, 1, 5),
		},
		{
			name:     "every minute",
			expr:     "* * * * *",
			timeZone: utcZone,
			at:       in2026(time.March, 1, 10).Add(30 * time.Second),
			want:     in2026(time.March, 1, 10),
		},
		{
			name:     "a leap day two years back",
			expr:     leapDay,
			timeZone: utcZone,
			at:       in2026(time.March, 1, 0),
			want:     time.Date(2024, time.February, 29, 0, 0, 0, 0, time.UTC),
		},
		{
			name:     "a schedule that never runs",
			expr:     neverRun,
			timeZone: utcZone,
			at:       in2026(time.March, 1, 0),
			want:     time.Time{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := parse(t, tc).Prev(tc.at); !got.Equal(tc.want) {
				t.Errorf("Prev(%v) = %v, want %v", tc.at, got, tc.want)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name     string
		expr     string
		timeZone string
		want     string
	}{
		{name: "words", expr: "every month", timeZone: utcZone, want: invalidSchedule},
		{name: "six fields", expr: "0 0 6 1 * *", timeZone: utcZone, want: invalidSchedule},
		{name: "time zone in the schedule", expr: "CRON_TZ=Etc/UTC " + monthly, timeZone: utcZone, want: "set the time zone in timeZone"},
		{name: "unknown time zone", expr: monthly, timeZone: "Mars/Olympus", want: invalidTimeZone},
		{name: "Local time zone", expr: monthly, timeZone: "Local", want: invalidTimeZone},
		{name: "empty time zone", expr: monthly, timeZone: "", want: invalidTimeZone},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := schedule.Parse(tt.expr, tt.timeZone)
			if err == nil {
				t.Fatalf("Parse(%q, %q) returned no error", tt.expr, tt.timeZone)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Parse(%q, %q) error = %q, want it to contain %q", tt.expr, tt.timeZone, err, tt.want)
			}
		})
	}
}
