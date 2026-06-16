package age_test

import (
	"testing"
	"time"

	"github.com/Bhanudheeravath15/user-api-go-fiber/pkg/age"
)

func TestCalculate(t *testing.T) {
	now := time.Now()

	// Helper: leap-year safe expected age for a Feb 29 DOB.
	leapDOB := time.Date(1996, 2, 29, 0, 0, 0, 0, time.UTC)
	leapExpected := now.Year() - 1996
	// In non-leap years, Go normalises Feb 29 to Mar 1, so before Mar 1
	// the birthday is considered "not yet passed".
	if now.Year()%4 != 0 || (now.Year()%100 == 0 && now.Year()%400 != 0) {
		leapCutoff := time.Date(now.Year(), 3, 1, 0, 0, 0, 0, time.UTC)
		if now.Before(leapCutoff) {
			leapExpected--
		}
	}
	if leapExpected < 0 {
		leapExpected = 0
	}

	// Subtract a couple of months in a safe way for the test fixtures.
	prevMonth := now.Month() - 1
	prevMonthYear := now.Year()
	if prevMonth < 1 {
		prevMonth = 12
		prevMonthYear--
	}
	nextMonth := now.Month() + 1
	nextMonthYear := now.Year()
	if nextMonth > 12 {
		nextMonth = 1
		nextMonthYear++
	}

	tests := []struct {
		name     string
		dob      time.Time
		expected int
	}{
		{
			name:     "birthday already passed this year",
			dob:      time.Date(now.Year()-30, prevMonth, now.Day(), 0, 0, 0, 0, time.UTC),
			expected: 30,
		},
		{
			name:     "birthday not yet reached this year",
			dob:      time.Date(now.Year()-30, nextMonth, now.Day(), 0, 0, 0, 0, time.UTC),
			expected: 29,
		},
		{
			name:     "birthday is exactly today",
			dob:      time.Date(now.Year()-25, now.Month(), now.Day(), 0, 0, 0, 0, time.UTC),
			expected: 25,
		},
		{
			name:     "newborn (0 years old)",
			dob:      now,
			expected: 0,
		},
		{
			name:     "born on leap day Feb 29",
			dob:      leapDOB,
			expected: leapExpected,
		},
		{
			name:     "future DOB clamps to 0",
			dob:      now.AddDate(1, 0, 0),
			expected: 0,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got := age.Calculate(tc.dob)
			if got != tc.expected {
				t.Errorf("Calculate(%v) = %d; want %d", tc.dob, got, tc.expected)
			}
		})
	}
}
